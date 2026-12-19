package prompt_setting

import (
	"errors"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/config"
)

// MaxPromptLength bounds the stored operator prompt so a malformed option
// write cannot inflate every forwarded request body without limit.
const MaxPromptLength = 32768

const (
	EnabledKey      = "prompt_setting.enabled"
	PromptKey       = "prompt_setting.prompt"
	GroupsKey       = "prompt_setting.groups"
	GroupPromptsKey = "prompt_setting.group_prompts"
	MaxGroupPrompts = 100
)

// PromptSetting controls the operator system prompt that is prepended ahead
// of the caller's own system prompt before a chat request is forwarded.
type PromptSetting struct {
	Enabled bool   `json:"enabled"`
	Prompt  string `json:"prompt"`
	// Groups is a comma-separated list of local user groups that receive the
	// default prompt. Empty applies to every group.
	Groups string `json:"groups"`
	// GroupPrompts holds per-group overrides as a JSON array of
	// {"group":"...","prompt":"..."}. A matching entry wins over the default.
	GroupPrompts string `json:"group_prompts"`
}

// GroupPrompt is one per-group prompt override stored in GroupPrompts.
type GroupPrompt struct {
	Group  string `json:"group"`
	Prompt string `json:"prompt"`
}

var promptSetting = PromptSetting{}

func init() {
	config.GlobalConfig.Register("prompt_setting", &promptSetting)
}

func GetSetting() PromptSetting {
	return promptSetting
}

// GetPromptForGroup returns the configured prompt when it applies to group.
// The returned text is trimmed so an accidental leading newline cannot shift
// the injected block below the caller's prompt.
func GetPromptForGroup(group string) string {
	setting := promptSetting
	if !setting.Enabled {
		return ""
	}
	entries := parseGroupPrompts(setting.GroupPrompts)
	for _, entry := range entries {
		if strings.TrimSpace(entry.Group) != group {
			continue
		}
		if prompt := strings.TrimSpace(entry.Prompt); prompt != "" {
			return prompt
		}
	}
	prompt := strings.TrimSpace(setting.Prompt)
	if prompt == "" {
		return ""
	}
	groups := strings.TrimSpace(setting.Groups)
	if groups == "" {
		return prompt
	}
	for _, name := range strings.Split(groups, ",") {
		if strings.TrimSpace(name) == group {
			return prompt
		}
	}
	return ""
}

func ValidateOption(key, value string) error {
	switch key {
	case EnabledKey:
		if _, err := strconv.ParseBool(strings.TrimSpace(value)); err != nil {
			return errors.New("prompt_setting.enabled must be true or false")
		}
	case PromptKey:
		if len(value) > MaxPromptLength {
			return errors.New("prompt_setting.prompt exceeds the maximum length")
		}
	case GroupsKey:
		if len(value) > 1024 {
			return errors.New("prompt_setting.groups is too long")
		}
	case GroupPromptsKey:
		if len(value) > 200000 {
			return errors.New("prompt_setting.group_prompts is too long")
		}
		if strings.TrimSpace(value) == "" {
			return nil
		}
		var entries []GroupPrompt
		if err := common.UnmarshalJsonStr(value, &entries); err != nil {
			return errors.New("prompt_setting.group_prompts must be a JSON array")
		}
		if len(entries) > MaxGroupPrompts {
			return errors.New("prompt_setting.group_prompts has too many entries")
		}
		seen := make(map[string]struct{}, len(entries))
		for _, entry := range entries {
			group := strings.TrimSpace(entry.Group)
			if group == "" {
				return errors.New("prompt_setting.group_prompts contains an empty group")
			}
			if _, exists := seen[group]; exists {
				return errors.New("prompt_setting.group_prompts contains a duplicate group")
			}
			seen[group] = struct{}{}
			if len(entry.Prompt) > MaxPromptLength {
				return errors.New("prompt_setting.group_prompts contains a prompt that is too long")
			}
		}
	}
	return nil
}

func parseGroupPrompts(raw string) []GroupPrompt {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var entries []GroupPrompt
	if err := common.UnmarshalJsonStr(raw, &entries); err != nil {
		return nil
	}
	return entries
}
