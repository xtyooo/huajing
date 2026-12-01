package service

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strconv"
	"testing"

	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/stretchr/testify/require"
)

type seedancePollingAdaptor struct {
	body      []byte
	called    bool
	fetchBody map[string]any
	fetchKey  string
}

func (*seedancePollingAdaptor) Init(*relaycommon.RelayInfo) {}
func (a *seedancePollingAdaptor) FetchTask(_ string, key string, body map[string]any, _ string) (*http.Response, error) {
	a.fetchBody = body
	a.fetchKey = key
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(a.body))}, nil
}
func (a *seedancePollingAdaptor) ParseTaskResult([]byte) (*relaycommon.TaskInfo, error) {
	a.called = true
	return &relaycommon.TaskInfo{
		Status:   model.TaskStatusSuccess,
		Progress: "100%",
		Url:      "https://cdn.example.test/out.mp4?sig=a%2Fb",
	}, nil
}
func (*seedancePollingAdaptor) AdjustBillingOnComplete(*model.Task, *relaycommon.TaskInfo) int {
	return 0
}

func TestSeedancePollingUsesUpstreamIDAndHidesSignedURL(t *testing.T) {
	truncate(t)
	const channelID = 97887
	seedTaskPollingChannelWithType(t, channelID, constant.ChannelTypeSeedance, true)
	ch, err := model.CacheGetChannel(channelID)
	require.NoError(t, err)

	task := seedPollingTask(t, channelID, "public-seedance", "private-seedance")
	task.Platform = constant.TaskPlatform(strconv.Itoa(constant.ChannelTypeSeedance))
	task.PrivateData.Key = "selected-key"
	require.NoError(t, model.DB.Save(task).Error)

	adaptor := &seedancePollingAdaptor{body: []byte(`{"status":"completed","metadata":{"url":"https://cdn.example.test/out.mp4?sig=a%2Fb"},"usage":{"total_tokens":100}}`)}
	require.NoError(t, updateVideoSingleTask(
		context.Background(),
		adaptor,
		ch,
		task.GetUpstreamTaskID(),
		map[string]*model.Task{task.GetUpstreamTaskID(): task},
	))

	var saved model.Task
	require.NoError(t, model.DB.First(&saved, task.ID).Error)
	require.True(t, adaptor.called)
	require.Equal(t, "private-seedance", adaptor.fetchBody["task_id"])
	require.Equal(t, "selected-key", adaptor.fetchKey)
	require.Equal(t, model.TaskStatusSuccess, string(saved.Status))
	require.Equal(t, model.MediaStatusPending, saved.MediaStatus)
	require.Empty(t, saved.MediaURL)
	require.Equal(t, "https://cdn.example.test/out.mp4?sig=a%2Fb", saved.PrivateData.ResultURL)
	require.NotContains(t, string(saved.Data), "sig=")
	require.NotContains(t, string(saved.Data), "cdn.example.test")
}
