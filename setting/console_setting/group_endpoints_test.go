package console_setting

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/QuantumNous/new-api/constant"
)

func withGroupEndpoints(t *testing.T, value string) {
	t.Helper()
	previous := consoleSetting.GroupEndpoints
	t.Cleanup(func() { consoleSetting.GroupEndpoints = previous })
	consoleSetting.GroupEndpoints = value
}

func TestNormalizeGroupEndpointRulesCanonicalises(t *testing.T) {
	normalized, err := NormalizeGroupEndpointRules(`[
		{"group":"Go Plan","endpoints":["Chat","RESPONSES"]},
		{"group":"default","endpoints":["chat_completions","claude"]}
	]`)
	require.NoError(t, err)
	assert.Contains(t, normalized, `"openai"`)
	assert.Contains(t, normalized, `"openai-response"`)
	assert.Contains(t, normalized, `"anthropic"`)
	assert.NotContains(t, normalized, "RESPONSES")
}

func TestNormalizeGroupEndpointRulesAcceptsEmpty(t *testing.T) {
	for _, value := range []string{"", "  ", "[]", "null"} {
		normalized, err := NormalizeGroupEndpointRules(value)
		require.NoError(t, err, "value %q should mean 'no narrowing'", value)
		assert.Equal(t, "[]", normalized)
	}
}

func TestNormalizeGroupEndpointRulesRejectsUnusable(t *testing.T) {
	cases := map[string]string{
		"missing group":     `[{"endpoints":["openai"]}]`,
		"empty endpoints":   `[{"group":"default","endpoints":[]}]`,
		"duplicate group":   `[{"group":"a","endpoints":["openai"]},{"group":"a","endpoints":["gemini"]}]`,
		"auto group":        `[{"group":"auto","endpoints":["openai"]}]`,
		"unknown endpoint":  `[{"group":"default","endpoints":["carrier-pigeon"]}]`,
		"not an array":      `{"group":"default"}`,
		"endpoints not str": `[{"group":"default","endpoints":[1]}]`,
	}
	for name, value := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := NormalizeGroupEndpointRules(value)
			assert.Error(t, err, "value %s should be rejected", value)
		})
	}
}

func TestGroupEndpointAllowed(t *testing.T) {
	withGroupEndpoints(t, `[{"group":"Go Plan","endpoints":["openai","anthropic"]}]`)

	// A ruled group allows only its listed endpoints.
	assert.True(t, GroupEndpointAllowed("Go Plan", constant.EndpointTypeOpenAI))
	assert.True(t, GroupEndpointAllowed("Go Plan", constant.EndpointTypeAnthropic))
	assert.False(t, GroupEndpointAllowed("Go Plan", constant.EndpointTypeOpenAIResponse))
	assert.False(t, GroupEndpointAllowed("Go Plan", constant.EndpointTypeGemini))

	// An unruled group keeps its full list...
	assert.True(t, GroupEndpointAllowed("default", constant.EndpointTypeOpenAIResponse))
	// ...and so does an empty group name or a rule set that is unset.
	assert.True(t, GroupEndpointAllowed("", constant.EndpointTypeGemini))
	withGroupEndpoints(t, "[]")
	assert.True(t, GroupEndpointAllowed("Go Plan", constant.EndpointTypeGemini))
}

func TestGroupEndpointAllowedIgnoresCorruptValue(t *testing.T) {
	// A hand-edited database row must not take every group down; an unreadable
	// rule set means "no narrowing" rather than "allow nothing".
	withGroupEndpoints(t, "{not json")
	assert.True(t, GroupEndpointAllowed("Go Plan", constant.EndpointTypeGemini))
}

func TestFilterGroupEndpoints(t *testing.T) {
	withGroupEndpoints(t, `[{"group":"free","endpoints":["openai"]}]`)

	endpoints := []constant.EndpointType{
		constant.EndpointTypeOpenAI,
		constant.EndpointTypeOpenAIResponse,
		constant.EndpointTypeAnthropic,
	}
	filtered := FilterGroupEndpoints("free", endpoints)
	assert.Equal(t, []constant.EndpointType{constant.EndpointTypeOpenAI}, filtered)

	// Order of the caller's list is preserved for the unruled group.
	full := FilterGroupEndpoints("default", endpoints)
	assert.Equal(t, endpoints, full)
}
