package prompt_setting

import (
	"errors"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/setting/config"
)

// MaxPromptLength bounds the stored operator prompt so a malformed option
// write cannot inflate every forwarded request body without limit.
const MaxPromptLength = 32768

const (
	EnabledKey = "prompt_setting.enabled"
	PromptKey  = "prompt_setting.prompt"
	GroupsKey  = "prompt_setting.groups"
)

// PromptSetting controls the operator system prompt that is prepended ahead
// of the caller's own system prompt before a chat request is forwarded.
type PromptSetting struct {
	Enabled bool   `json:"enabled"`
	Prompt  string `json:"prompt"`
	// Groups is a comma-separated list of local user groups that receive the
	// prompt. Empty applies to every group.
	Groups string `json:"groups"`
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
	}
	return nil
}
