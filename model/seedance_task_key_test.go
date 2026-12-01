package model

import (
	"strconv"
	"testing"

	"github.com/QuantumNous/new-api/constant"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/stretchr/testify/require"
)

func TestSeedanceTaskPreservesSelectedUpstreamKey(t *testing.T) {
	info := &relaycommon.RelayInfo{
		OriginModelName: "public-alias",
		UserId:          99,
		ChannelMeta:     &relaycommon.ChannelMeta{ChannelType: constant.ChannelTypeSeedance, ApiKey: "selected-key", UpstreamModelName: "seedance2.5-P"},
		TaskRelayInfo:   &relaycommon.TaskRelayInfo{PublicTaskID: "public-task"},
	}
	task := InitTask(constant.TaskPlatform(strconv.Itoa(constant.ChannelTypeSeedance)), info)
	require.Equal(t, "selected-key", task.PrivateData.Key)
	require.Equal(t, "public-task", task.TaskID)
	require.Equal(t, "public-alias", task.Properties.OriginModelName)
	require.Equal(t, "seedance2.5-P", task.Properties.UpstreamModelName)
}
