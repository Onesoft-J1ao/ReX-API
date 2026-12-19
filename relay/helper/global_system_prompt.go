package helper

import (
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/setting/prompt_setting"
	"github.com/gin-gonic/gin"
)

// injectedPrompt returns the operator prompt that applies to this request's
// routed group, or "" when injection is off or the group is not targeted.
func injectedPrompt(info *relaycommon.RelayInfo) string {
	if info == nil {
		return ""
	}
	return prompt_setting.GetPromptForGroup(info.UsingGroup)
}

// PrependSystemPromptForOpenAI places the operator prompt at the very top of
// an OpenAI chat request's system message. The caller's system content stays
// below it; when the request had no system message one is inserted at index 0.
func PrependSystemPromptForOpenAI(c *gin.Context, info *relaycommon.RelayInfo, request *dto.GeneralOpenAIRequest) {
	prompt := injectedPrompt(info)
	if prompt == "" || request == nil {
		return
	}
	systemRole := request.GetSystemRoleName()
	for i := range request.Messages {
		message := &request.Messages[i]
		if message.Role != systemRole || len(message.Tools) > 0 {
			continue
		}
		if message.IsStringContent() {
			existing := message.StringContent()
			if existing == "" {
				message.SetStringContent(prompt)
			} else {
				message.SetStringContent(prompt + "\n" + existing)
			}
		} else {
			contents := message.ParseContent()
			contents = append([]dto.MediaContent{{
				Type: dto.ContentTypeText,
				Text: prompt,
			}}, contents...)
			message.Content = contents
		}
		common.SetContextKey(c, constant.ContextKeySystemPromptOverride, true)
		return
	}
	request.Messages = append([]dto.Message{{
		Role:    systemRole,
		Content: prompt,
	}}, request.Messages...)
	common.SetContextKey(c, constant.ContextKeySystemPromptOverride, true)
}

// PrependSystemPromptForResponses does the same for the Responses API
// "instructions" field. A non-string instructions value is left untouched
// rather than rewritten into an unknown shape.
func PrependSystemPromptForResponses(c *gin.Context, info *relaycommon.RelayInfo, request *dto.OpenAIResponsesRequest) {
	prompt := injectedPrompt(info)
	if prompt == "" || request == nil {
		return
	}
	raw := strings.TrimSpace(string(request.Instructions))
	if raw == "" || raw == "null" {
		encoded, err := common.Marshal(prompt)
		if err != nil {
			return
		}
		request.Instructions = encoded
		common.SetContextKey(c, constant.ContextKeySystemPromptOverride, true)
		return
	}
	var existing string
	if err := common.Unmarshal(request.Instructions, &existing); err != nil {
		return
	}
	existing = strings.TrimSpace(existing)
	merged := prompt
	if existing != "" {
		merged += "\n" + existing
	}
	encoded, err := common.Marshal(merged)
	if err != nil {
		return
	}
	request.Instructions = encoded
	common.SetContextKey(c, constant.ContextKeySystemPromptOverride, true)
}

// PrependSystemPromptForClaude prepends the operator prompt to Claude's
// system field while preserving string and structured content forms.
func PrependSystemPromptForClaude(c *gin.Context, info *relaycommon.RelayInfo, request *dto.ClaudeRequest) {
	prompt := injectedPrompt(info)
	if prompt == "" || request == nil {
		return
	}
	if request.System == nil {
		request.SetStringSystem(prompt)
		common.SetContextKey(c, constant.ContextKeySystemPromptOverride, true)
		return
	}
	if request.IsStringSystem() {
		existing := strings.TrimSpace(request.GetStringSystem())
		if existing == "" {
			request.SetStringSystem(prompt)
		} else {
			request.SetStringSystem(prompt + "\n" + existing)
		}
		common.SetContextKey(c, constant.ContextKeySystemPromptOverride, true)
		return
	}
	contents := request.ParseSystem()
	if len(contents) == 0 {
		request.SetStringSystem(prompt)
		common.SetContextKey(c, constant.ContextKeySystemPromptOverride, true)
		return
	}
	first := dto.ClaudeMediaMessage{Type: dto.ContentTypeText}
	first.SetText(prompt)
	request.System = append([]dto.ClaudeMediaMessage{first}, contents...)
	common.SetContextKey(c, constant.ContextKeySystemPromptOverride, true)
}

// PrependSystemPromptForGemini prepends the operator prompt to Gemini's
// system instruction parts.
func PrependSystemPromptForGemini(c *gin.Context, info *relaycommon.RelayInfo, request *dto.GeminiChatRequest) {
	prompt := injectedPrompt(info)
	if prompt == "" || request == nil {
		return
	}
	if request.SystemInstructions == nil {
		request.SystemInstructions = &dto.GeminiChatContent{
			Parts: []dto.GeminiPart{{Text: prompt}},
		}
		common.SetContextKey(c, constant.ContextKeySystemPromptOverride, true)
		return
	}
	for i := range request.SystemInstructions.Parts {
		if request.SystemInstructions.Parts[i].Text == "" {
			continue
		}
		request.SystemInstructions.Parts[i].Text = prompt + "\n" + request.SystemInstructions.Parts[i].Text
		common.SetContextKey(c, constant.ContextKeySystemPromptOverride, true)
		return
	}
	request.SystemInstructions.Parts = append([]dto.GeminiPart{{Text: prompt}}, request.SystemInstructions.Parts...)
	common.SetContextKey(c, constant.ContextKeySystemPromptOverride, true)
}
