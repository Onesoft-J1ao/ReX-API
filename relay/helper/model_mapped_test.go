package helper

import (
	"strconv"
	"testing"

	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/setting/config"
	"github.com/QuantumNous/new-api/setting/model_rewrite_setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestModelMappedHelperKeepsAutoSelectedModelWhenChannelMappingIsEmpty(t *testing.T) {
	c, _ := gin.CreateTestContext(nil)
	request := &dto.GeneralOpenAIRequest{}
	info := &relaycommon.RelayInfo{
		OriginModelName: "auto/terra",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "openai/gpt-5.6-terra",
		},
	}

	require.NoError(t, ModelMappedHelper(c, info, request))
	require.Equal(t, "openai/gpt-5.6-terra", info.UpstreamModelName)
	require.Equal(t, "openai/gpt-5.6-terra", request.Model)
}

func TestModelMappedHelperUsesCommonJSONDecoder(t *testing.T) {
	c, _ := gin.CreateTestContext(nil)
	c.Set("model_mapping", `{"auto/terra":"openai/gpt-5.6-terra"}`)
	info := &relaycommon.RelayInfo{OriginModelName: "auto/terra"}
	request := &dto.GeneralOpenAIRequest{}

	require.NoError(t, ModelMappedHelper(c, info, request))
	require.Equal(t, "openai/gpt-5.6-terra", request.Model)
}

func TestModelMappedHelperAppliesVirtualMappingAfterAutoSelection(t *testing.T) {
	c, _ := gin.CreateTestContext(nil)
	c.Set("model_mapping", `{"auto/terra":"openai/gpt-5.6-terra"}`)
	info := &relaycommon.RelayInfo{
		OriginModelName: "auto/terra",
		ChannelMeta: &relaycommon.ChannelMeta{
			UpstreamModelName: "gpt-5.6-terra",
		},
	}
	request := &dto.GeneralOpenAIRequest{}

	require.NoError(t, ModelMappedHelper(c, info, request))
	require.Equal(t, "openai/gpt-5.6-terra", info.UpstreamModelName)
	require.Equal(t, "openai/gpt-5.6-terra", request.Model)
}

func TestModelMappedHelperAppliesConfiguredUpstreamRewrite(t *testing.T) {
	cfg := config.GlobalConfig.Get("model_rewrite_setting")
	require.NotNil(t, cfg)
	previous := model_rewrite_setting.GetSetting()
	require.NoError(t, config.UpdateConfigFromMap(cfg, map[string]string{
		"enabled": "true",
		"rules":   `[{"request_model":"alias","upstream_model":"real-model"}]`,
	}))
	t.Cleanup(func() {
		require.NoError(t, config.UpdateConfigFromMap(cfg, map[string]string{
			"enabled":                strconv.FormatBool(previous.Enabled),
			"return_requested_model": strconv.FormatBool(previous.ReturnRequestedModel),
			"rules":                  previous.Rules,
		}))
	})
	c, _ := gin.CreateTestContext(nil)
	info := &relaycommon.RelayInfo{
		OriginModelName: "alias",
		ChannelMeta:     &relaycommon.ChannelMeta{UpstreamModelName: "alias"},
	}
	request := &dto.GeneralOpenAIRequest{}

	require.NoError(t, ModelMappedHelper(c, info, request))
	require.Equal(t, "real-model", info.UpstreamModelName)
	require.Equal(t, "real-model", request.Model)
	require.True(t, info.IsModelMapped)
}
