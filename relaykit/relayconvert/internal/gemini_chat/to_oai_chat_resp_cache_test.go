package geminichat

import (
	"testing"

	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// #8136: adjacent text parts must be joined verbatim, without a synthetic
// newline between them. A newline is only a separator between different kinds
// of content (text vs. media/code).
func TestResponseGeminiChat2OpenAIVerbatimTextParts(t *testing.T) {
	resp := ResponseGeminiChat2OpenAI("test", 0, &dto.GeminiChatResponse{
		Candidates: []dto.GeminiChatCandidate{{
			Index: 0,
			Content: dto.GeminiChatContent{
				Role: "model",
				Parts: []dto.GeminiPart{
					{Text: "hello"},
					{Text: " "},
					{Text: "world"},
				},
			},
		}},
	})
	require.Len(t, resp.Choices, 1)
	assert.Equal(t, "hello world", resp.Choices[0].Message.StringContent())

	// A code block after text still gets a separator.
	withCode := ResponseGeminiChat2OpenAI("test", 0, &dto.GeminiChatResponse{
		Candidates: []dto.GeminiChatCandidate{{
			Index: 0,
			Content: dto.GeminiChatContent{
				Role: "model",
				Parts: []dto.GeminiPart{
					{Text: "run:"},
					{ExecutableCode: &dto.GeminiPartExecutableCode{Language: "python", Code: "print(1)"}},
				},
			},
		}},
	})
	require.Len(t, withCode.Choices, 1)
	assert.Equal(t, "run:\n```python\nprint(1)\n```", withCode.Choices[0].Message.StringContent())
}

// #8431: Claude thinking_tokens become OpenAI reasoning_tokens, bounded by
// output_tokens so reasoning can never exceed completion.
func TestClaudeUsageGetThinkingTokens(t *testing.T) {
	assert.Zero(t, (*dto.ClaudeUsage)(nil).GetThinkingTokens())
	assert.Zero(t, (&dto.ClaudeUsage{}).GetThinkingTokens())

	u := &dto.ClaudeUsage{
		OutputTokens:        100,
		OutputTokensDetails: &dto.ClaudeOutputTokensDetails{ThinkingTokens: 40},
	}
	assert.Equal(t, 40, u.GetThinkingTokens())

	// Negative is floored at zero.
	negative := &dto.ClaudeUsage{OutputTokens: 100, OutputTokensDetails: &dto.ClaudeOutputTokensDetails{ThinkingTokens: -5}}
	assert.Zero(t, negative.GetThinkingTokens())

	// Larger than output_tokens is capped at output_tokens.
	oversized := &dto.ClaudeUsage{OutputTokens: 10, OutputTokensDetails: &dto.ClaudeOutputTokensDetails{ThinkingTokens: 999}}
	assert.Equal(t, 10, oversized.GetThinkingTokens())

	// Zero output_tokens caps at zero.
	noOutput := &dto.ClaudeUsage{OutputTokens: 0, OutputTokensDetails: &dto.ClaudeOutputTokensDetails{ThinkingTokens: 50}}
	assert.Zero(t, noOutput.GetThinkingTokens())
}

// cloneClaudeUsage must carry OutputTokensDetails so billing usage snapshots
// keep the reasoning breakdown.
func TestCloneBillingUsageKeepsClaudeOutputTokensDetails(t *testing.T) {
	usage := &dto.ClaudeUsage{
		OutputTokens:        7,
		OutputTokensDetails: &dto.ClaudeOutputTokensDetails{ThinkingTokens: 3},
	}
	sidecar := dto.NewClaudeMessagesBillingUsage(usage)
	clone := dto.CloneBillingUsage(sidecar)
	require.NotNil(t, clone)
	require.NotNil(t, clone.ClaudeUsage)
	require.NotNil(t, clone.ClaudeUsage.OutputTokensDetails)
	assert.Equal(t, 3, clone.ClaudeUsage.OutputTokensDetails.ThinkingTokens)
}