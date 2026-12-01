package service

import (
	"strconv"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relay/channel/task/taskcommon"
	"github.com/stretchr/testify/require"
)

func TestSeedanceContentDownloadAndAuth(t *testing.T) {
	previous := common.MemoryCacheEnabled
	common.MemoryCacheEnabled = false
	t.Cleanup(func() { common.MemoryCacheEnabled = previous })

	base := "https://provider.example.test/v1/"
	channel := &model.Channel{Id: 990087, Type: constant.ChannelTypeSeedance, BaseURL: &base, Key: "fallback"}
	require.NoError(t, model.DB.Create(channel).Error)
	t.Cleanup(func() { model.DB.Delete(channel) })

	platform := constant.TaskPlatform(strconv.Itoa(constant.ChannelTypeSeedance))
	require.True(t, usesOpenAIVideoContentEndpoint(platform))
	require.True(t, requiresValidatedVideoResultURL(platform))

	task := &model.Task{
		ChannelId: channel.Id,
		Platform:  platform,
		TaskID:    "public-id",
		PrivateData: model.TaskPrivateData{
			UpstreamTaskID: "private-id",
			Key:            "selected",
			ResultURL:      taskcommon.BuildProxyURL("public-id"),
		},
	}
	task.Data = []byte(`{"metadata":{"url":"https://127.0.0.1/rejected.mp4"}}`)
	target, err := resolveMediaDownloadTarget(task)
	require.NoError(t, err)
	require.Equal(t, "https://provider.example.test/v1/videos/private-id/content", target.URL)
	require.Equal(t, "Bearer selected", target.Headers[0]["Authorization"])
	require.Equal(t, ".mp4", resolveMediaFileExtension(platform, target.URL, "application/octet-stream"))
}
