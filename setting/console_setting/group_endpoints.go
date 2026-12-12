package console_setting

import (
	"fmt"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
)

// GroupEndpointRule narrows the protocols a group serves.
//
// A group is not always able to serve everything its channels can: an upstream
// may answer /v1/chat/completions while rejecting /v1/responses, or the reverse.
// The gateway used to advertise whatever the channel type implied, so the model
// square offered an endpoint the group could not actually take, and the visitor
// only found out after sending the request.
//
// A rule lists the endpoints a group DOES serve. Every endpoint the channel and
// model imply stays advertised unless the rule leaves it out, so an unlisted
// group keeps its current behaviour and adding a rule is a deliberate act.
type GroupEndpointRule struct {
	Group     string   `json:"group"`
	Endpoints []string `json:"endpoints"`
}

// endpointAliases maps the operator-facing spellings onto the stored endpoint
// type. The console shows the protocol names people say out loud; the relay
// compares the constant. Accepting both keeps the setting from failing on a
// value the form itself suggests.
var endpointAliases = map[string]constant.EndpointType{
	"openai":                  constant.EndpointTypeOpenAI,
	"chat":                    constant.EndpointTypeOpenAI,
	"chat-completions":        constant.EndpointTypeOpenAI,
	"chatcompletion":          constant.EndpointTypeOpenAI,
	"openai-response":         constant.EndpointTypeOpenAIResponse,
	"response":                constant.EndpointTypeOpenAIResponse,
	"responses":               constant.EndpointTypeOpenAIResponse,
	"openai-response-compact": constant.EndpointTypeOpenAIResponseCompact,
	"openai-alpha-search":     constant.EndpointTypeOpenAIAlphaSearch,
	"anthropic":               constant.EndpointTypeAnthropic,
	"claude":                  constant.EndpointTypeAnthropic,
	"gemini":                  constant.EndpointTypeGemini,
	"jina-rerank":             constant.EndpointTypeJinaRerank,
	"rerank":                  constant.EndpointTypeJinaRerank,
	"image-generation":        constant.EndpointTypeImageGeneration,
	"image":                   constant.EndpointTypeImageGeneration,
	"embeddings":              constant.EndpointTypeEmbeddings,
	"embedding":               constant.EndpointTypeEmbeddings,
	"openai-video":            constant.EndpointTypeOpenAIVideo,
	"video":                   constant.EndpointTypeOpenAIVideo,
	"3d":                      constant.EndpointType3D,
	"systemone":               constant.EndpointTypeSystemOne,
}

// NormalizeEndpointType resolves an operator-facing endpoint name. An unknown
// name is a save error rather than a dropped entry: a rule the operator believes
// is active but that never matched is worse than a failed save.
func NormalizeEndpointType(name string) (constant.EndpointType, error) {
	key := strings.ToLower(strings.TrimSpace(name))
	key = strings.ReplaceAll(key, "_", "-")
	if endpoint, ok := endpointAliases[key]; ok {
		return endpoint, nil
	}
	return "", fmt.Errorf("unknown endpoint type %q", name)
}

// NormalizeGroupEndpointRules validates and canonicalises operator-supplied
// rules. An empty value is valid and means "every group keeps its full endpoint
// list".
func NormalizeGroupEndpointRules(value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" || trimmed == "[]" || trimmed == "null" {
		return "[]", nil
	}

	var rules []GroupEndpointRule
	if err := common.UnmarshalJsonStr(trimmed, &rules); err != nil {
		return "", fmt.Errorf("group endpoint rules must be a JSON array: %w", err)
	}

	seen := make(map[string]struct{}, len(rules))
	canonical := make([]GroupEndpointRule, 0, len(rules))
	for index, rule := range rules {
		group := strings.TrimSpace(rule.Group)
		if group == "" {
			return "", fmt.Errorf("group endpoint rule #%d is missing a group", index+1)
		}
		if group == "auto" {
			return "", fmt.Errorf("the automatic group cannot be narrowed")
		}
		if _, exists := seen[group]; exists {
			return "", fmt.Errorf("group %q appears more than once", group)
		}
		seen[group] = struct{}{}

		// An empty endpoint list would silently disable the whole group, which
		// is never what "I narrowed the endpoints" means. Removing the rule is
		// how a group goes back to its full list.
		if len(rule.Endpoints) == 0 {
			return "", fmt.Errorf("group %q needs at least one endpoint", group)
		}
		endpoints := make([]string, 0, len(rule.Endpoints))
		endpointSeen := make(map[string]struct{}, len(rule.Endpoints))
		for _, name := range rule.Endpoints {
			endpoint, err := NormalizeEndpointType(name)
			if err != nil {
				return "", fmt.Errorf("group %q: %w", group, err)
			}
			if _, exists := endpointSeen[string(endpoint)]; exists {
				continue
			}
			endpointSeen[string(endpoint)] = struct{}{}
			endpoints = append(endpoints, string(endpoint))
		}

		canonical = append(canonical, GroupEndpointRule{
			Group:     group,
			Endpoints: endpoints,
		})
	}

	encoded, err := common.Marshal(canonical)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

// GetGroupEndpointRules returns the operator-supplied rules, or nil when none
// are configured. Callers treat nil as "do not narrow anything".
func GetGroupEndpointRules() []GroupEndpointRule {
	raw := strings.TrimSpace(consoleSetting.GroupEndpoints)
	if raw == "" || raw == "[]" || raw == "null" {
		return nil
	}
	var rules []GroupEndpointRule
	if err := common.UnmarshalJsonStr(raw, &rules); err != nil {
		common.SysLog("failed to parse group endpoint rules: " + err.Error())
		return nil
	}
	return rules
}

// GroupEndpointAllowed reports whether a group serves this endpoint. A group
// with no rule allows every endpoint, which is the behaviour every deployment
// had before this setting existed.
func GroupEndpointAllowed(group string, endpoint constant.EndpointType) bool {
	group = strings.TrimSpace(group)
	if group == "" {
		return true
	}
	rules := GetGroupEndpointRules()
	if len(rules) == 0 {
		return true
	}
	for _, rule := range rules {
		if rule.Group != group {
			continue
		}
		for _, allowed := range rule.Endpoints {
			if allowed == string(endpoint) {
				return true
			}
		}
		return false
	}
	return true
}

// FilterGroupEndpoints drops the endpoints a group does not serve, keeping the
// caller's order. The empty result is left to the caller: a group that serves
// nothing is a configuration error the pricing page should still show, not a
// model that silently disappears.
func FilterGroupEndpoints(group string, endpoints []constant.EndpointType) []constant.EndpointType {
	if len(endpoints) == 0 {
		return endpoints
	}
	filtered := make([]constant.EndpointType, 0, len(endpoints))
	for _, endpoint := range endpoints {
		if GroupEndpointAllowed(group, endpoint) {
			filtered = append(filtered, endpoint)
		}
	}
	return filtered
}
