package model_rewrite_setting

import (
	"errors"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/config"
)

const (
	EnabledKey         = "model_rewrite_setting.enabled"
	ReturnRequestedKey = "model_rewrite_setting.return_requested_model"
	RulesKey           = "model_rewrite_setting.rules"
	MaxRules           = 200
	MaxModelNameLength = 256
	MaxRulesJSONLength = 100000
)

// Rule maps one client-facing model name to the model sent upstream and the
// model name returned to the caller. Empty fields leave that side unchanged.
type Rule struct {
	RequestModel  string `json:"request_model"`
	UpstreamModel string `json:"upstream_model"`
	ResponseModel string `json:"response_model"`
}

// Setting governs operator-controlled model name rewriting. It is global:
// enabling it is a deliberate administrator choice and applies to every group.
type Setting struct {
	Enabled              bool   `json:"enabled"`
	ReturnRequestedModel bool   `json:"return_requested_model"`
	Rules                string `json:"rules"`
}

var setting = Setting{}

func init() {
	config.GlobalConfig.Register("model_rewrite_setting", &setting)
}

func GetSetting() Setting { return setting }

// GetRule returns the exact match for the client-requested model.
func GetRule(requestedModel string) (Rule, bool) {
	s := setting
	if !s.Enabled {
		return Rule{}, false
	}
	requestedModel = strings.TrimSpace(requestedModel)
	if requestedModel == "" {
		return Rule{}, false
	}
	var rules []Rule
	if err := common.UnmarshalJsonStr(strings.TrimSpace(s.Rules), &rules); err != nil {
		return Rule{}, false
	}
	for _, rule := range rules {
		if strings.TrimSpace(rule.RequestModel) == requestedModel {
			return rule, true
		}
	}
	return Rule{}, false
}

// GetUpstreamModel returns the configured upstream model name, if any.
func GetUpstreamModel(requestedModel string) string {
	rule, ok := GetRule(requestedModel)
	if !ok {
		return ""
	}
	return strings.TrimSpace(rule.UpstreamModel)
}

// GetResponseModel returns the response model name override, if any.
func GetResponseModel(requestedModel string) string {
	rule, ok := GetRule(requestedModel)
	if ok {
		if responseModel := strings.TrimSpace(rule.ResponseModel); responseModel != "" {
			return responseModel
		}
	}
	if setting.ReturnRequestedModel {
		return strings.TrimSpace(requestedModel)
	}
	return ""
}

func ValidateOption(key, value string) error {
	switch key {
	case EnabledKey, ReturnRequestedKey:
		if _, err := strconv.ParseBool(strings.TrimSpace(value)); err != nil {
			return errors.New(key + " must be true or false")
		}
	case RulesKey:
		if len(value) > MaxRulesJSONLength {
			return errors.New("model_rewrite_setting.rules is too long")
		}
		if strings.TrimSpace(value) == "" {
			return nil
		}
		var rules []Rule
		if err := common.UnmarshalJsonStr(value, &rules); err != nil {
			return errors.New("model_rewrite_setting.rules must be a JSON array")
		}
		if len(rules) > MaxRules {
			return errors.New("model_rewrite_setting.rules has too many entries")
		}
		seen := make(map[string]struct{}, len(rules))
		for _, rule := range rules {
			requestModel := strings.TrimSpace(rule.RequestModel)
			if requestModel == "" {
				return errors.New("model_rewrite_setting.rules contains an empty request_model")
			}
			if len(requestModel) > MaxModelNameLength || len(strings.TrimSpace(rule.UpstreamModel)) > MaxModelNameLength || len(strings.TrimSpace(rule.ResponseModel)) > MaxModelNameLength {
				return errors.New("model_rewrite_setting.rules contains a model name that is too long")
			}
			if _, exists := seen[requestModel]; exists {
				return errors.New("model_rewrite_setting.rules contains a duplicate request_model")
			}
			seen[requestModel] = struct{}{}
		}
	}
	return nil
}
