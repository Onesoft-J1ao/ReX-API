package service

import (
	"strconv"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/setting/config"
	"github.com/QuantumNous/new-api/setting/model_rewrite_setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func setModelRewriteForTest(t *testing.T, enabled, returnRequested bool, rules string) {
	t.Helper()
	cfg := config.GlobalConfig.Get("model_rewrite_setting")
	require.NotNil(t, cfg)
	previous := model_rewrite_setting.GetSetting()
	require.NoError(t, config.UpdateConfigFromMap(cfg, map[string]string{
		"enabled":                strconv.FormatBool(enabled),
		"return_requested_model": strconv.FormatBool(returnRequested),
		"rules":                  rules,
	}))
	t.Cleanup(func() {
		require.NoError(t, config.UpdateConfigFromMap(cfg, map[string]string{
			"enabled":                strconv.FormatBool(previous.Enabled),
			"return_requested_model": strconv.FormatBool(previous.ReturnRequestedModel),
			"rules":                  previous.Rules,
		}))
	})
}

func TestRewriteResponseModelReplacesTopLevelAndNestedFields(t *testing.T) {
	setModelRewriteForTest(t, true, false, `[{"request_model":"alias","upstream_model":"real","response_model":"display"}]`)
	c, _ := gin.CreateTestContext(nil)
	common.SetContextKey(c, constant.ContextKeyOriginalModel, "alias")
	body := []byte(`{"model":"real","response":{"model":"upstream","modelVersion":"v1"},"content":"kept"}`)

	got := RewriteResponseModelOrOriginal(c, body)

	require.JSONEq(t, `{"model":"display","response":{"model":"display","modelVersion":"display"},"content":"kept"}`, string(got))
}

func TestRewriteResponseModelReturnsRequestedModelWhenEnabled(t *testing.T) {
	setModelRewriteForTest(t, true, true, `[{"request_model":"alias","upstream_model":"real","response_model":""}]`)
	c, _ := gin.CreateTestContext(nil)
	common.SetContextKey(c, constant.ContextKeyOriginalModel, "alias")
	body := []byte(`{"model":"real"}`)

	got := RewriteResponseModelOrOriginal(c, body)

	require.JSONEq(t, `{"model":"alias"}`, string(got))
}

func TestRewriteResponseModelLeavesInvalidJSONUnchanged(t *testing.T) {
	setModelRewriteForTest(t, true, false, `[{"request_model":"alias","response_model":"display"}]`)
	c, _ := gin.CreateTestContext(nil)
	common.SetContextKey(c, constant.ContextKeyOriginalModel, "alias")
	body := []byte("not-json")

	require.Equal(t, body, RewriteResponseModelOrOriginal(c, body))
}

func TestAppendResponseModelLogInfoRecordsRewrittenResponseModel(t *testing.T) {
	setModelRewriteForTest(t, true, false, `[{"request_model":"alias","upstream_model":"real","response_model":"display"}]`)
	info := &relaycommon.RelayInfo{
		OriginModelName: "alias",
		ChannelMeta:     &relaycommon.ChannelMeta{UpstreamModelName: "real", IsModelMapped: true},
	}
	info.ObserveResponseModel("real")
	other := model.NewLogOther()

	AppendResponseModelLogInfo(info, other)

	require.Equal(t, relaycommon.ResponseModel{
		RequestedModel: "alias",
		UpstreamModel:  "real",
		ReturnedModel:  "display",
		Rewritten:      true,
	}, other.Snapshot()["response_model"])
	require.False(t, info.ResponseModel.Rewritten)
	require.Equal(t, "real", info.ResponseModel.ReturnedModel)
}
