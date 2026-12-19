package new_user_notice_setting

import (
	"errors"
	"net/url"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/setting/config"
)

const (
	EnabledKey    = "new_user_notice_setting.enabled"
	MaxAgeDaysKey = "new_user_notice_setting.max_age_days"
	TitleKey      = "new_user_notice_setting.title"
	ContentKey    = "new_user_notice_setting.content"
	LinkURLKey    = "new_user_notice_setting.link_url"
	LinkTextKey   = "new_user_notice_setting.link_text"

	MaxTitleLength    = 200
	MaxContentLength  = 20000
	MaxLinkURLLength  = 1024
	MaxLinkTextLength = 200
)

// Setting controls the welcome popup shown once to recently registered users.
type Setting struct {
	Enabled    bool   `json:"enabled"`
	MaxAgeDays int    `json:"max_age_days"`
	Title      string `json:"title"`
	Content    string `json:"content"`
	LinkURL    string `json:"link_url"`
	LinkText   string `json:"link_text"`
}

var setting = Setting{
	MaxAgeDays: 7,
	Title:      "新用户专享",
	LinkURL:    "/wallet",
	LinkText:   "查看 DS 2 元套餐",
}

func init() {
	config.GlobalConfig.Register("new_user_notice_setting", &setting)
}

func GetSetting() Setting { return setting }

func IsAllowedLinkURL(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return true
	}
	if len(raw) > MaxLinkURLLength {
		return false
	}
	if strings.HasPrefix(raw, "/") && !strings.HasPrefix(raw, "//") {
		return true
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return false
	}
	return parsed.Host != ""
}

func ValidateOption(key, value string) error {
	switch key {
	case EnabledKey:
		if _, err := strconv.ParseBool(strings.TrimSpace(value)); err != nil {
			return errors.New("new_user_notice_setting.enabled must be true or false")
		}
	case MaxAgeDaysKey:
		days, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil || days < 0 || days > 3650 {
			return errors.New("new_user_notice_setting.max_age_days must be between 0 and 3650")
		}
	case TitleKey:
		if len(value) > MaxTitleLength {
			return errors.New("new_user_notice_setting.title is too long")
		}
	case ContentKey:
		if len(value) > MaxContentLength {
			return errors.New("new_user_notice_setting.content is too long")
		}
	case LinkURLKey:
		if !IsAllowedLinkURL(value) {
			return errors.New("new_user_notice_setting.link_url must be a relative path or http(s) URL")
		}
	case LinkTextKey:
		if len(value) > MaxLinkTextLength {
			return errors.New("new_user_notice_setting.link_text is too long")
		}
	}
	return nil
}
