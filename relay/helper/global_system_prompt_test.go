package helper

import (
	"strconv"
	"testing"

	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/setting/config"
	"github.com/QuantumNous/new-api/setting/prompt_setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func setPromptInjectionForTest(t *testing.T, enabled bool, prompt, groups string) {
	t.Helper()
	cfg := config.GlobalConfig.Get("prompt_setting")
	require.NotNil(t, cfg)
	previous := prompt_setting.GetSetting()
	require.NoError(t, config.UpdateConfigFromMap(cfg, map[string]string{
		"enabled":       strconv.FormatBool(enabled),
		"prompt":        prompt,
		"groups":        groups,
		"group_prompts": previous.GroupPrompts,
	}))
	t.Cleanup(func() {
		require.NoError(t, config.UpdateConfigFromMap(cfg, map[string]string{
			"enabled":       strconv.FormatBool(previous.Enabled),
			"prompt":        previous.Prompt,
			"groups":        previous.Groups,
			"group_prompts": previous.GroupPrompts,
		}))
	})
}

func TestPromptInjectionPrependsOpenAIChatSystemMessage(t *testing.T) {
	setPromptInjectionForTest(t, true, "operator prompt", "Deepseek测试")
	c, _ := gin.CreateTestContext(nil)
	info := &relaycommon.RelayInfo{UsingGroup: "Deepseek测试"}
	request := &dto.GeneralOpenAIRequest{Messages: []dto.Message{
		{Role: "system", Content: "user system"},
		{Role: "user", Content: "hello"},
	}}

	PrependSystemPromptForOpenAI(c, info, request)

	require.Len(t, request.Messages, 2)
	require.Equal(t, "system", request.Messages[0].Role)
	require.Equal(t, "operator prompt\nuser system", request.Messages[0].StringContent())
}

func TestPromptInjectionAddsMissingSystemMessageAtTop(t *testing.T) {
	setPromptInjectionForTest(t, true, "operator prompt", "")
	c, _ := gin.CreateTestContext(nil)
	info := &relaycommon.RelayInfo{UsingGroup: "any"}
	request := &dto.GeneralOpenAIRequest{Messages: []dto.Message{{Role: "user", Content: "hello"}}}

	PrependSystemPromptForOpenAI(c, info, request)

	require.Len(t, request.Messages, 2)
	require.Equal(t, "system", request.Messages[0].Role)
	require.Equal(t, "operator prompt", request.Messages[0].StringContent())
	require.Equal(t, "hello", request.Messages[1].StringContent())
}

func TestPromptInjectionPrependsResponsesInstructions(t *testing.T) {
	setPromptInjectionForTest(t, true, "operator prompt", "Deepseek测试")
	c, _ := gin.CreateTestContext(nil)
	info := &relaycommon.RelayInfo{UsingGroup: "Deepseek测试"}
	request := &dto.OpenAIResponsesRequest{Instructions: []byte(`"existing"`)}

	PrependSystemPromptForResponses(c, info, request)

	require.JSONEq(t, `"operator prompt\nexisting"`, string(request.Instructions))
}

func TestPromptInjectionSkipsUnmatchedGroup(t *testing.T) {
	setPromptInjectionForTest(t, true, "operator prompt", "Deepseek测试")
	c, _ := gin.CreateTestContext(nil)
	info := &relaycommon.RelayInfo{UsingGroup: "Deepseek稳定"}
	request := &dto.GeneralOpenAIRequest{Messages: []dto.Message{{Role: "user", Content: "hello"}}}

	PrependSystemPromptForOpenAI(c, info, request)

	require.Len(t, request.Messages, 1)
	require.Equal(t, "user", request.Messages[0].Role)
}

func TestPromptInjectionPerGroupOverrideWins(t *testing.T) {
	setPromptInjectionForTest(t, true, "default prompt", "Deepseek测试")
	cfg := config.GlobalConfig.Get("prompt_setting")
	require.NotNil(t, cfg)
	require.NoError(t, config.UpdateConfigFromMap(cfg, map[string]string{
		"group_prompts": `[{"group":"Deepseek测试","prompt":"single group prompt"}]`,
	}))
	c, _ := gin.CreateTestContext(nil)
	info := &relaycommon.RelayInfo{UsingGroup: "Deepseek测试"}
	request := &dto.GeneralOpenAIRequest{Messages: []dto.Message{{Role: "user", Content: "hello"}}}

	PrependSystemPromptForOpenAI(c, info, request)

	require.Len(t, request.Messages, 2)
	require.Equal(t, "single group prompt", request.Messages[0].StringContent())
}
