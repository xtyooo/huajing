package seedance

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relay/helper"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setResolutionBillingOption(t *testing.T, name, value string) {
	t.Helper()
	key := model.ResolutionPriceKey(name)
	common.OptionMapRWMutex.Lock()
	if common.OptionMap == nil {
		common.OptionMap = map[string]string{}
	}
	old, existed := common.OptionMap[key]
	common.OptionMap[key] = value
	common.OptionMapRWMutex.Unlock()
	t.Cleanup(func() {
		common.OptionMapRWMutex.Lock()
		defer common.OptionMapRWMutex.Unlock()
		if existed {
			common.OptionMap[key] = old
		} else {
			delete(common.OptionMap, key)
		}
	})
}

func TestProviderVideosURLNormalization(t *testing.T) {
	assert.Equal(t, "https://api.example.test/v1/videos", providerVideosURL("https://api.example.test"))
	assert.Equal(t, "https://api.example.test/v1/videos", providerVideosURL("https://api.example.test/"))
	assert.Equal(t, "https://api.example.test/v1/videos", providerVideosURL("https://api.example.test/v1"))
	assert.Equal(t, "https://api.example.test/v1/videos", providerVideosURL("https://api.example.test/v1/"))
}

func TestResolutionBillingWritesAbsoluteQuota(t *testing.T) {
	setResolutionBillingOption(t, "public-video", `{"enabled":true,"setting":{"480p":0.23,"720p":0.28,"1080p":0.33}}`)
	previous := ratio_setting.GroupRatio2JSONString()
	t.Cleanup(func() { require.NoError(t, ratio_setting.UpdateGroupRatioByJSONString(previous)) })
	require.NoError(t, ratio_setting.UpdateGroupRatioByJSONString(`{"default":1}`))

	c, info := testContext(t, `{"model":"public-video","prompt":"scene","seconds":10,"resolution":"720p"}`)
	info.UserGroup, info.UsingGroup = "default", "default"
	adaptor := &TaskAdaptor{}
	adaptor.Init(info)
	require.Nil(t, adaptor.ValidateRequestAndSetAction(c, info))
	price, err := helper.ModelPriceHelperPerCall(c, info)
	require.NoError(t, err)
	require.Zero(t, price.Quota, "common helper leaves enabled resolution pricing to the adaptor")
	info.PriceData = price
	assert.Empty(t, adaptor.EstimateBilling(c, info), "absolute quota must not get another duration ratio")
	assert.Equal(t, 1400000, info.PriceData.Quota)
	assert.Equal(t, 0.28, info.PriceData.ModelPrice)
	assert.True(t, info.PriceData.UsePrice)
	assert.Empty(t, info.PriceData.OtherRatios())
	props, exists := c.Get(string(constant.ContextKeyTaskPropsExtra))
	require.True(t, exists)
	assert.Equal(t, map[string]interface{}{"resolution": "720p", "duration": 10}, props)
}

func TestResolutionBillingRequiresExplicitResolution(t *testing.T) {
	setResolutionBillingOption(t, "public-video", `{"enabled":true,"setting":{"720p":0.28}}`)
	c, info := testContext(t, `{"model":"public-video","prompt":"scene","seconds":10}`)
	taskErr := (&TaskAdaptor{}).ValidateRequestAndSetAction(c, info)
	require.NotNil(t, taskErr)
	assert.Equal(t, "resolution_price_invalid", taskErr.Code)
}

func TestDoResponseUsesUpstreamTaskIDAndPublicResponse(t *testing.T) {
	c, info := testContext(t, `{}`)
	adaptor := &TaskAdaptor{}
	body := `{"id":"task_upstream","task_id":"task_upstream","object":"video","status":"queued","progress":0}`
	resp := &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}
	upstreamID, data, taskErr := adaptor.DoResponse(c, resp, info)
	require.Nil(t, taskErr)
	assert.Equal(t, "task_upstream", upstreamID)
	assert.JSONEq(t, body, string(data))
}

func TestDoResponseFallsBackToIDAndRejectsEmpty(t *testing.T) {
	c, info := testContext(t, `{}`)
	resp := &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"id":"task_only"}`))}
	upstreamID, _, taskErr := (&TaskAdaptor{}).DoResponse(c, resp, info)
	require.Nil(t, taskErr)
	assert.Equal(t, "task_only", upstreamID)

	c, info = testContext(t, `{}`)
	resp = &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"status":"failed","error":{"message":"bad key sk-secret"}}`))}
	_, _, taskErr = (&TaskAdaptor{}).DoResponse(c, resp, info)
	require.NotNil(t, taskErr)
	assert.Equal(t, "submit_failed", taskErr.Code)
}

func TestParseTaskResultStates(t *testing.T) {
	adaptor := &TaskAdaptor{}
	for _, tc := range []struct {
		name     string
		body     string
		status   string
		progress string
		url      string
	}{
		{"queued", `{"status":"queued","progress":0}`, model.TaskStatusQueued, "20%", ""},
		{"in progress", `{"status":"in_progress","progress":45}`, model.TaskStatusInProgress, "45%", ""},
		{"completed with url", `{"status":"completed","progress":100,"metadata":{"url":"https://cdn.example.test/out.mp4"}}`, model.TaskStatusSuccess, "100%", "https://cdn.example.test/out.mp4"},
		{"completed without url", `{"status":"completed","progress":100}`, model.TaskStatusSuccess, "100%", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := adaptor.ParseTaskResult([]byte(tc.body))
			require.NoError(t, err)
			assert.Equal(t, tc.status, result.Status)
			assert.Equal(t, tc.progress, result.Progress)
			assert.Equal(t, tc.url, result.Url)
		})
	}
}

func TestParseTaskResultFailureAndUsageIsNotBillingInput(t *testing.T) {
	adaptor := &TaskAdaptor{}
	result, err := adaptor.ParseTaskResult([]byte(`{"status":"failed","error":{"message":"bad prompt"}}`))
	require.NoError(t, err)
	assert.Equal(t, model.TaskStatusFailure, result.Status)
	assert.Equal(t, "bad prompt", result.Reason)

	result, err = adaptor.ParseTaskResult([]byte(`{"status":"completed","metadata":{"url":"https://cdn.example.test/out.mp4"},"usage":{"total_tokens":144512}}`))
	require.NoError(t, err)
	// TotalTokens is a billing input in the polling loop. This channel bills by
	// seconds/price, so usage must stay out of TaskInfo to avoid a token recalc.
	assert.Zero(t, result.TotalTokens)

	_, err = adaptor.ParseTaskResult([]byte(`{"status":"mystery"}`))
	require.Error(t, err)
}

func TestParseTaskResultUnknownNonTerminalStatusKeepsInProgress(t *testing.T) {
	result, err := (&TaskAdaptor{}).ParseTaskResult([]byte(`{"status":"unknown","progress":10}`))
	require.NoError(t, err)
	assert.Equal(t, model.TaskStatusInProgress, result.Status)
	assert.Equal(t, "10%", result.Progress)
}

func TestFetchTaskUsesUpstreamIDAndBearer(t *testing.T) {
	var gotPath, gotAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"in_progress"}`))
	}))
	defer server.Close()

	resp, err := (&TaskAdaptor{}).FetchTask(server.URL+"/v1", "key-1", map[string]any{"task_id": "task_abc"}, "")
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, "/v1/videos/task_abc", gotPath)
	assert.Equal(t, "Bearer key-1", gotAuth)
}
