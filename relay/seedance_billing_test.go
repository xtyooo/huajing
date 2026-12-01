package relay

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	relaydto "github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/setting/billing_setting"
	"github.com/QuantumNous/new-api/setting/config"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestSeedanceSubmissionWireBillingAndIsolation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const publicModel = "seedance-public-billing"
	const upstreamModel = "seedance2.5-P"
	const balance = 10000000

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	oldDB, oldLogDB := model.DB, model.LOG_DB
	oldMainType, oldLogType := common.MainDatabaseType(), common.LogDatabaseType()
	oldRedis, oldBatch, oldLog, oldExport := common.RedisEnabled, common.BatchUpdateEnabled, common.LogConsumeEnabled, common.DataExportEnabled
	model.DB, model.LOG_DB = db, db
	common.SetDatabaseTypes(common.DatabaseTypeSQLite, common.DatabaseTypeSQLite)
	common.RedisEnabled, common.BatchUpdateEnabled, common.LogConsumeEnabled, common.DataExportEnabled = false, false, false, false
	t.Cleanup(func() {
		model.DB, model.LOG_DB = oldDB, oldLogDB
		common.SetDatabaseTypes(oldMainType, oldLogType)
		common.RedisEnabled, common.BatchUpdateEnabled, common.LogConsumeEnabled, common.DataExportEnabled = oldRedis, oldBatch, oldLog, oldExport
		require.NoError(t, sqlDB.Close())
	})
	require.NoError(t, db.AutoMigrate(&model.User{}, &model.Token{}, &model.Channel{}))
	user := model.User{Id: 98201, Username: "seedance-billing-test", Quota: balance, Status: common.UserStatusEnabled}
	token := model.Token{Id: 98201, UserId: user.Id, Key: "seedance-test-token", RemainQuota: balance, Status: common.TokenStatusEnabled}
	channel := model.Channel{Id: 98201, Type: constant.ChannelTypeSeedance, Name: "seedance-billing-test"}
	require.NoError(t, db.Create(&user).Error)
	require.NoError(t, db.Create(&token).Error)
	require.NoError(t, db.Create(&channel).Error)

	priceKey := model.ResolutionPriceKey(publicModel)
	common.OptionMapRWMutex.Lock()
	if common.OptionMap == nil {
		common.OptionMap = map[string]string{}
	}
	oldOption, exists := common.OptionMap[priceKey]
	common.OptionMap[priceKey] = `{"enabled":false}`
	common.OptionMapRWMutex.Unlock()
	t.Cleanup(func() {
		common.OptionMapRWMutex.Lock()
		defer common.OptionMapRWMutex.Unlock()
		if exists {
			common.OptionMap[priceKey] = oldOption
		} else {
			delete(common.OptionMap, priceKey)
		}
	})

	oldGroups, oldPrices := ratio_setting.GroupRatio2JSONString(), ratio_setting.ModelPrice2JSONString()
	settings, ok := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	require.True(t, ok)
	oldSkip := settings.SkipSeconds
	t.Cleanup(func() {
		require.NoError(t, ratio_setting.UpdateGroupRatioByJSONString(oldGroups))
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(oldPrices))
		settings.SkipSeconds = oldSkip
	})
	require.NoError(t, ratio_setting.UpdateGroupRatioByJSONString(`{"default":1}`))
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{"`+publicModel+`":0.07}`))
	settings.SkipSeconds = map[string]bool{publicModel: true}

	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/v1/videos", r.URL.Path)
		assert.Equal(t, "Bearer selected-provider-key", r.Header.Get("Authorization"))
		assert.Equal(t, "task_public_seedance", r.Header.Get("Idempotency-Key"))
		var body map[string]any
		require.NoError(t, common.DecodeJson(r.Body, &body))
		assert.Equal(t, upstreamModel, body["model"])
		assert.Equal(t, float64(10), body["seconds"])
		assert.Equal(t, "720p", body["resolution"])
		assert.Equal(t, false, body["draft"])
		assert.Equal(t, []any{
			map[string]any{"type": "image", "role": "reference_image", "source": "https://media.example.test/ref.png"},
		}, body["references"])
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"id":"private-provider-task","task_id":"private-provider-task","object":"video","status":"queued","progress":0}`))
	}))
	t.Cleanup(server.Close)

	newContext := func(payload string) (*gin.Context, *httptest.ResponseRecorder, *relaycommon.RelayInfo) {
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/videos", strings.NewReader(payload))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("platform", strconv.Itoa(constant.ChannelTypeSeedance))
		c.Set("model_mapping", `{"`+publicModel+`":"`+upstreamModel+`"}`)
		common.SetContextKey(c, constant.ContextKeyChannelType, constant.ChannelTypeSeedance)
		common.SetContextKey(c, constant.ContextKeyChannelId, channel.Id)
		common.SetContextKey(c, constant.ContextKeyChannelBaseUrl, server.URL)
		common.SetContextKey(c, constant.ContextKeyChannelKey, "selected-provider-key")
		t.Cleanup(func() { common.CleanupBodyStorage(c) })
		info := &relaycommon.RelayInfo{
			OriginModelName: publicModel, UserGroup: "default", UsingGroup: "default", UserId: user.Id,
			TokenId: token.Id, TokenKey: token.Key, IsPlayground: true,
			UserSetting:   relaydto.UserSetting{BillingPreference: "wallet_only"},
			TaskRelayInfo: &relaycommon.TaskRelayInfo{PublicTaskID: "task_public_seedance"},
		}
		return c, recorder, info
	}

	payload := `{"model":"` + publicModel + `","prompt":"scene","seconds":"10","resolution":"720p","image_url":"https://media.example.test/ref.png","draft":false}`
	c, recorder, info := newContext(payload)
	result, taskErr := RelayTaskSubmit(c, info)
	require.Nil(t, taskErr)
	require.NotNil(t, result)
	assert.Equal(t, 1, calls)
	assert.Equal(t, 35000, result.Quota, "fixed per-call price with skip_seconds must not multiply by duration")
	assert.Equal(t, 35000, info.Billing.GetPreConsumedQuota())
	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.Contains(t, recorder.Body.String(), "task_public_seedance")
	assert.NotContains(t, recorder.Body.String(), "private-provider-task")
	assert.Equal(t, "private-provider-task", result.UpstreamTaskID)
	assert.Equal(t, upstreamModel, info.UpstreamModelName)
	require.NoError(t, info.Billing.Settle(result.Quota))

	common.OptionMapRWMutex.Lock()
	common.OptionMap[priceKey] = `{"enabled":true,"setting":{"720p":0.28}}`
	common.OptionMapRWMutex.Unlock()
	c, recorder, info = newContext(payload)
	result, taskErr = RelayTaskSubmit(c, info)
	require.Nil(t, taskErr)
	require.NotNil(t, result)
	assert.Equal(t, 2, calls)
	assert.Equal(t, 1400000, result.Quota, "0.28/second * 10 seconds * 500000 quota per unit")
	assert.Empty(t, info.PriceData.OtherRatios())
	assert.Equal(t, http.StatusOK, recorder.Code)
}
