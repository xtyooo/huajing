package constant

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCustomChannelTypeIDsRemainStable 锁定线上已持久化的二开渠道编号，防止上游合并静默改变其适配器语义。
func TestCustomChannelTypeIDsRemainStable(t *testing.T) {
	expected := map[string]int{
		"MuseAI":          58,
		"MeAI":            59,
		"Xs":              60,
		"HJ":              61,
		"Mimo":            62,
		"Lingjing":        63,
		"Advanced Custom": 64,
		"kuai":            65,
		"sd0717":          66,
		"wufan":           67,
		"Sub2API":         68,
		"New API":         69,
		"安和":              70,
		"zhou_sd":         71,
		"AutoDL H3":       72,
		"diaomao":         73,
		"shafu":           74,
		"满聚":              75,
		"naonao":          76,
		"manying":         77,
		"wanchen":         78,
		"yaochen":         79,
		"longxia6":        80,
		"snumom":          81,
		"seedance":        87,
	}

	actual := map[string]int{
		"MuseAI":          ChannelTypeMuse,
		"MeAI":            ChannelTypeMeAI,
		"Xs":              ChannelTypeXs,
		"HJ":              ChannelTypeHJ,
		"Mimo":            ChannelTypeMimo,
		"Lingjing":        ChannelTypeLingjing,
		"Advanced Custom": ChannelTypeAdvancedCustom,
		"kuai":            ChannelTypeKuai,
		"sd0717":          ChannelTypeSD0717,
		"wufan":           ChannelTypeWufan,
		"Sub2API":         ChannelTypeSub2API,
		"New API":         ChannelTypeNewAPI,
		"安和":              ChannelTypeAnhe,
		"zhou_sd":         ChannelTypeZhouSD,
		"AutoDL H3":       ChannelTypeAutoDLH3,
		"diaomao":         ChannelTypeDiaomao,
		"shafu":           ChannelTypeShafu,
		"满聚":              ChannelTypeManju,
		"naonao":          ChannelTypeNaonao,
		"manying":         ChannelTypeManying,
		"wanchen":         ChannelTypeWanchen,
		"yaochen":         ChannelTypeYaochen,
		"longxia6":        ChannelTypeLongxia6,
		"snumom":          ChannelTypeSnumom,
		"seedance":        ChannelTypeSeedance,
	}

	assert.Equal(t, expected, actual)
	assert.Equal(t, 88, ChannelTypeDummy)
	assert.Equal(t, 85, ChannelTypeXxuan)
	assert.Equal(t, 86, ChannelTypeXxuanUpscale)
	assert.Equal(t, 87, ChannelTypeSeedance)
	assert.Equal(t, "https://api.xxuanaigc.cn/open/v1", ChannelBaseURLs[ChannelTypeXxuan])
	assert.Equal(t, ChannelBaseURLs[ChannelTypeXxuan], ChannelBaseURLs[ChannelTypeXxuanUpscale])
	assert.Equal(t, "", ChannelBaseURLs[ChannelTypeSeedance])
	require.Len(t, ChannelBaseURLs, ChannelTypeDummy)
	for name, channelType := range actual {
		assert.Equal(t, name, ChannelTypeNames[channelType])
	}
}
