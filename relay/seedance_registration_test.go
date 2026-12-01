package relay

import (
	"strconv"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/relay/channel/task/seedance"
	"github.com/stretchr/testify/require"
)

func TestSeedanceRegistration(t *testing.T) {
	apiType, ok := common.ChannelType2APIType(constant.ChannelTypeSeedance)
	require.True(t, ok)
	require.Equal(t, constant.APITypeOpenAI, apiType)
	require.Equal(t, []constant.EndpointType{constant.EndpointTypeOpenAIVideo}, common.GetEndpointTypesByChannelType(constant.ChannelTypeSeedance, "any-model"))

	adaptor := GetTaskAdaptor(constant.TaskPlatform(strconv.Itoa(constant.ChannelTypeSeedance)))
	require.IsType(t, &seedance.TaskAdaptor{}, adaptor)
	require.Equal(t, "seedance", adaptor.GetChannelName())
	require.Equal(t, seedance.ModelList, adaptor.GetModelList())
}
