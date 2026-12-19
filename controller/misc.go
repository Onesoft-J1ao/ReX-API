package controller

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"html/template"
	"net/http"
	"net/url"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/i18n"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/oauth"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/console_setting"
	"github.com/QuantumNous/new-api/setting/new_user_notice_setting"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/QuantumNous/new-api/setting/perf_metrics_setting"
	"github.com/QuantumNous/new-api/setting/playground_setting"
	"github.com/QuantumNous/new-api/setting/system_setting"

	"github.com/gin-gonic/gin"
)

func TestStatus(c *gin.Context) {
	err := model.PingDB()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"success": false,
			"message": "数据库连接失败",
		})
		return
	}
	// 获取HTTP统计信息
	httpStats := middleware.GetStats()
	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"message":    "Server is running",
		"http_stats": httpStats,
	})
	return
}

func GetStatus(c *gin.Context) {

	cs := console_setting.GetConsoleSetting()
	passkeySetting := system_setting.PasskeySettingsSnapshot()
	common.OptionMapRWMutex.RLock()
	defer common.OptionMapRWMutex.RUnlock()

	legalSetting := system_setting.GetLegalSettings()
	newUserNotice := new_user_notice_setting.GetSetting()

	data := gin.H{
		"version":                      common.Version,
		"start_time":                   common.StartTime,
		"email_verification":           common.EmailVerificationEnabled,
		"github_oauth":                 common.GitHubOAuthEnabled,
		"github_client_id":             common.GitHubClientId,
		"discord_oauth":                system_setting.GetDiscordSettings().Enabled,
		"discord_client_id":            system_setting.GetDiscordSettings().ClientId,
		"linuxdo_oauth":                common.LinuxDOOAuthEnabled,
		"linuxdo_client_id":            common.LinuxDOClientId,
		"linuxdo_minimum_trust_level":  common.LinuxDOMinimumTrustLevel,
		"telegram_oauth":               common.TelegramOAuthEnabled,
		"telegram_oauth_configured":    oauth.TelegramConfigurationError() == nil,
		"telegram_bot_name":            common.TelegramBotName,
		"theme":                        "default",
		"system_name":                  common.SystemName,
		"logo":                         common.Logo,
		"footer_html":                  common.Footer,
		"wechat_qrcode":                common.WeChatAccountQRCodeImageURL,
		"wechat_login":                 common.WeChatAuthEnabled,
		"server_address":               system_setting.ServerAddress,
		"turnstile_check":              common.TurnstileCheckEnabled,
		"bangumi_watch_enabled":        middleware.BangumiWatchOptions(),
		"turnstile_site_key":           common.TurnstileSiteKey,
		"phantom_check":                common.PhantomCheckEnabled,
		"phantom_service_url":          common.PhantomServiceURL,
		"hcaptcha_check":               common.HCaptchaEnabled,
		"hcaptcha_site_key":            common.HCaptchaSiteKey,
		"cap_enabled":                  common.CapEnabled,
		"cap_api_endpoint":             buildCapEndpoint(common.CapServerURL, common.CapSiteKey),
		"cap_checkin_api_endpoint":     buildCapEndpoint(common.CapServerURL, common.CapCheckinSiteKey),
		"captcha_type":                 common.CaptchaType,
		"login_captcha_difficulty":     common.LoginCaptchaDifficulty,
		"checkin_captcha_difficulty":   common.CheckinCaptchaDifficulty,
		"force_checkin_captcha":        common.ForceCheckinCaptcha,
		"force_redemption_captcha":     common.ForceRedemptionCaptcha,
		"custom_tabs":                  common.CustomTabs,
		"status_check_announcement":    common.StatusCheckAnnouncement,
		"playground":                   playground_setting.Get(),
		"notice_popup_enabled":         common.NoticePopupEnabled,
		"notice_popup_mode":            common.NoticePopupMode,
		"notice_popup_on_dashboard":    common.NoticePopupOnDashboardEnabled,
		"notice_header_button_mode":    common.NoticeHeaderButtonMode,
		"new_user_notice_enabled":      newUserNotice.Enabled,
		"new_user_notice_max_age_days": newUserNotice.MaxAgeDays,
		"new_user_notice_title":        newUserNotice.Title,
		"new_user_notice_content":      newUserNotice.Content,
		"new_user_notice_link_url":     newUserNotice.LinkURL,
		"new_user_notice_link_text":    newUserNotice.LinkText,
		"docs_link":                    operation_setting.GetGeneralSetting().DocsLink,
		"quota_per_unit":               common.QuotaPerUnit,
		// 兼容旧前端：保留 display_in_currency，同时提供新的 quota_display_type
		"display_in_currency":           operation_setting.IsCurrencyDisplay(),
		"quota_display_type":            operation_setting.GetQuotaDisplayType(),
		"custom_currency_symbol":        operation_setting.GetGeneralSetting().CustomCurrencySymbol,
		"custom_currency_exchange_rate": operation_setting.GetGeneralSetting().CustomCurrencyExchangeRate,
		"enable_batch_update":           common.BatchUpdateEnabled,
		"enable_drawing":                common.DrawingEnabled,
		"enable_task":                   common.TaskEnabled,
		"enable_data_export":            common.DataExportEnabled,
		"data_export_default_time":      common.DataExportDefaultTime,
		"perf_metrics_bucket_time":      perf_metrics_setting.GetSetting().BucketTime,
		"default_collapse_sidebar":      common.DefaultCollapseSidebar,
		"mj_notify_enabled":             setting.MjNotifyEnabled,
		"chats":                         setting.Chats,
		"demo_site_enabled":             operation_setting.DemoSiteEnabled,
		"self_use_mode_enabled":         operation_setting.SelfUseModeEnabled,
		"register_enabled":              common.RegisterEnabled,
		"password_login_enabled":        common.PasswordLoginEnabled,
		"password_register_enabled":     common.PasswordRegisterEnabled,
		"default_use_auto_group":        setting.DefaultUseAutoGroup,
		"support_enabled":               common.SupportEnabled,
		"site_appearance":               console_setting.GetAppearanceSetting(),
		"homepage":                      console_setting.GetHomepageSetting(),
		"spa_meta":                      console_setting.GetSPAMetaSetting(),

		"password_login_encryption_enabled": common.PasswordLoginEncryptionEnabled,

		"usd_exchange_rate": operation_setting.USDExchangeRate,
		"price":             operation_setting.Price,
		"stripe_unit_price": setting.StripeUnitPrice,

		// 面板启用开关
		"api_info_enabled":      cs.ApiInfoEnabled,
		"uptime_kuma_enabled":   cs.UptimeKumaEnabled,
		"announcements_enabled": cs.AnnouncementsEnabled,
		"faq_enabled":           cs.FAQEnabled,
		// The rankings page reads this to decide whether the "Users" tab exists.
		"rankings_user_view_visible": cs.RankingsUserViewVisible,
		// 上游状态面板只暴露开关；状态页地址本身没有必要下发给访客。
		"upstream_status_enabled": cs.UpstreamStatusEnabled,
		// QQ 群卡片要把链接本身发给访客，否则前端无处可跳。
		"support_qq_enabled": cs.SupportQqEnabled && cs.SupportQqUrl != "",
		"support_qq_url":     cs.SupportQqUrl,

		// 模块管理配置
		"HeaderNavModules":    common.OptionMap["HeaderNavModules"],
		"SidebarModulesAdmin": common.OptionMap["SidebarModulesAdmin"],
		// 侧边栏的外部管理链接。运营者自己维护，因此源码里不写死任何地址。
		"SidebarAdminLinks": common.OptionMap["SidebarAdminLinks"],

		"oidc_enabled":                system_setting.GetOIDCSettings().Enabled,
		"oidc_client_id":              system_setting.GetOIDCSettings().ClientId,
		"oidc_authorization_endpoint": system_setting.GetOIDCSettings().AuthorizationEndpoint,
		"oidc_display_name":           system_setting.GetOIDCSettings().GetEffectiveDisplayName(),
		"passkey_login":               passkeySetting.Enabled,
		"passkey_display_name":        passkeySetting.RPDisplayName,
		"passkey_rp_id":               passkeySetting.EffectiveRPID(),
		"passkey_rp_ids":              passkeySetting.RelyingPartyIDs(),
		"passkey_allow_insecure":      passkeySetting.AllowInsecureOrigin,
		"passkey_user_verification":   passkeySetting.UserVerification,
		"passkey_attachment":          passkeySetting.AttachmentPreference,
		"setup":                       constant.Setup,
		"user_agreement_enabled":      legalSetting.UserAgreement != "",
		"privacy_policy_enabled":      legalSetting.PrivacyPolicy != "",
		"checkin_enabled":             operation_setting.GetCheckinSetting().Enabled,
		"checkin_min_user_quota":      operation_setting.GetCheckinSetting().MinUserQuota,
		"checkin_min_used_quota":      operation_setting.GetCheckinSetting().MinUsedQuota,
		"checkin_daily_user_limit":    operation_setting.GetCheckinSetting().DailyUserLimit,
		"checkin_daily_quota_limit":   operation_setting.GetCheckinSetting().DailyQuotaLimit,
		"checkin_deductible_groups":   operation_setting.GetCheckinSetting().DeductibleGroups,
	}

	// 根据启用状态注入可选内容
	if cs.ApiInfoEnabled {
		data["api_info"] = console_setting.GetApiInfo()
	}
	if cs.AnnouncementsEnabled {
		data["announcements"] = console_setting.GetAnnouncements()
	}
	if cs.FAQEnabled {
		data["faq"] = console_setting.GetFAQ()
	}

	// Add enabled custom OAuth providers
	customProviders := oauth.GetEnabledCustomProviders()
	if len(customProviders) > 0 {
		type CustomOAuthInfo struct {
			Id                    int    `json:"id"`
			Name                  string `json:"name"`
			Slug                  string `json:"slug"`
			Icon                  string `json:"icon"`
			ClientId              string `json:"client_id"`
			AuthorizationEndpoint string `json:"authorization_endpoint"`
			Scopes                string `json:"scopes"`
			PkceRequired          bool   `json:"pkce_required"`
		}
		providersInfo := make([]CustomOAuthInfo, 0, len(customProviders))
		for _, p := range customProviders {
			config := p.GetConfig()
			providersInfo = append(providersInfo, CustomOAuthInfo{
				Id:                    config.Id,
				Name:                  config.Name,
				Slug:                  config.Slug,
				Icon:                  config.Icon,
				ClientId:              config.ClientId,
				AuthorizationEndpoint: config.AuthorizationEndpoint,
				Scopes:                config.Scopes,
				PkceRequired:          config.PkceRequired,
			})
		}
		data["custom_oauth_providers"] = providersInfo
	}

	// The build stamp is a deploy fingerprint. Only the root session sees it;
	// everyone else, including an anonymous status read, gets the field omitted.
	if c.GetInt("role") != common.RoleRootUser {
		delete(data, "version")
		delete(data, "start_time")
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    data,
	})
	return
}

func buildCapEndpoint(serverURL, siteKey string) string {
	serverURL = strings.TrimRight(strings.TrimSpace(serverURL), "/")
	siteKey = strings.TrimSpace(siteKey)
	if serverURL == "" || siteKey == "" {
		return ""
	}
	return serverURL + "/" + siteKey + "/"
}

func GetNotice(c *gin.Context) {
	common.OptionMapRWMutex.RLock()
	defer common.OptionMapRWMutex.RUnlock()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    common.OptionMap["Notice"],
	})
	return
}

func GetAbout(c *gin.Context) {
	common.OptionMapRWMutex.RLock()
	defer common.OptionMapRWMutex.RUnlock()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    common.OptionMap["About"],
	})
	return
}

func GetUserAgreement(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    system_setting.GetLegalSettings().UserAgreement,
	})
	return
}

func GetPrivacyPolicy(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    system_setting.GetLegalSettings().PrivacyPolicy,
	})
	return
}

func GetMidjourney(c *gin.Context) {
	common.OptionMapRWMutex.RLock()
	defer common.OptionMapRWMutex.RUnlock()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    common.OptionMap["Midjourney"],
	})
	return
}

func GetHomePageContent(c *gin.Context) {
	common.OptionMapRWMutex.RLock()
	defer common.OptionMapRWMutex.RUnlock()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    common.OptionMap["HomePageContent"],
	})
	return
}

func GetLandingModels(c *gin.Context) {
	common.OptionMapRWMutex.RLock()
	defer common.OptionMapRWMutex.RUnlock()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    common.OptionMap["LandingModels"],
	})
	return
}

func SendEmailVerification(c *gin.Context) {
	email := model.NormalizeEmail(c.Query("email"))
	if err := common.Validate.Var(email, "required,email"); err != nil {
		common.ApiErrorI18n(c, i18n.MsgInvalidParams)
		return
	}
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "无效的邮箱地址",
		})
		return
	}
	localPart := parts[0]
	domainPart := parts[1]
	if common.EmailDomainRestrictionEnabled {
		allowed := false
		for _, domain := range common.EmailDomainWhitelist {
			if domainPart == domain {
				allowed = true
				break
			}
		}
		if !allowed {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": "The administrator has enabled the email domain name whitelist, and your email address is not allowed due to special symbols or it's not in the whitelist.",
			})
			return
		}
	}
	if common.EmailAliasRestrictionEnabled {
		containsSpecialSymbols := strings.Contains(localPart, "+") || strings.Contains(localPart, ".")
		if containsSpecialSymbols {
			c.JSON(http.StatusOK, gin.H{
				"success": false,
				"message": "管理员已启用邮箱地址别名限制，您的邮箱地址由于包含特殊符号而被拒绝。",
			})
			return
		}
	}

	if model.IsEmailAlreadyTaken(email) {
		common.ApiErrorI18n(c, i18n.MsgUserEmailAlreadyTaken)
		return
	}
	code := common.GenerateVerificationCode(6)
	content, err := common.RenderEmailVerificationTemplate(code)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.RegisterVerificationCodeWithKey(email, code, common.EmailVerificationPurpose)
	subject := fmt.Sprintf("%s邮箱验证邮件", common.SystemName)
	err = common.SendEmail(subject, email, content)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
	})
	return
}

func SendPasswordResetEmail(c *gin.Context) {
	email := model.NormalizeEmail(c.Query("email"))
	if err := common.Validate.Var(email, "required,email"); err != nil {
		common.ApiErrorI18n(c, i18n.MsgInvalidParams)
		return
	}
	if _, err := model.GetUniqueUserByEmail(email); err == nil {
		code := common.GenerateVerificationCode(0)
		common.RegisterVerificationCodeWithKey(email, code, common.PasswordResetPurpose)
		link := fmt.Sprintf("%s/user/reset?email=%s&token=%s",
			strings.TrimRight(system_setting.ServerAddress, "/"),
			url.QueryEscape(email), code)
		subject := fmt.Sprintf("%s密码重置", common.SystemName)
		body := fmt.Sprintf(
			`<h1 style="margin:0 0 8px;font-size:20px;line-height:28px;font-weight:600;color:#111827;">重置密码</h1>`+
				`<p style="margin:0 0 20px;font-size:14px;line-height:22px;color:#4b5563;">收到了 %s 的密码重置请求。如果是你本人操作，点下面的按钮继续。</p>`+
				`<p style="margin:0 0 20px;"><a href="%s" style="display:inline-block;padding:10px 18px;background:#111827;color:#ffffff;border-radius:8px;font-size:14px;font-weight:600;text-decoration:none;">重置密码</a></p>`+
				`<p style="margin:0 0 8px;font-size:12px;line-height:18px;color:#9ca3af;word-break:break-all;">如果按钮打不开，复制这个地址：<br>%s</p>`+
				`<p style="margin:0;font-size:13px;line-height:20px;color:#6b7280;">链接 %d 分钟内有效。如果不是你的操作，忽略这封邮件即可，密码不会改变。</p>`,
			html.EscapeString(common.SystemName), html.EscapeString(link), html.EscapeString(link), common.VerificationValidMinutes)
		content, renderErr := common.RenderEmailLayout(template.HTML(body), "这封邮件由系统自动发送，用于重置密码。")
		if renderErr != nil {
			logger.LogError(c.Request.Context(), "failed to render password reset email: "+renderErr.Error())
		} else if err := common.SendEmail(subject, email, content); err != nil {
			logger.LogError(c.Request.Context(), fmt.Sprintf("failed to send password reset email to %s: %s", email, err.Error()))
		}
	} else if err != nil && !errors.Is(err, model.ErrEmailNotFound) {
		logger.LogWarn(c.Request.Context(), fmt.Sprintf("skip password reset email for %s: %s", email, err.Error()))
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
	})
}

type PasswordResetRequest struct {
	Email string `json:"email"`
	Token string `json:"token"`
}

func ResetPassword(c *gin.Context) {
	var req PasswordResetRequest
	err := json.NewDecoder(c.Request.Body).Decode(&req)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	req.Email = model.NormalizeEmail(req.Email)
	if req.Email == "" || req.Token == "" {
		common.ApiErrorI18n(c, i18n.MsgInvalidParams)
		return
	}
	if !common.VerifyCodeWithKey(req.Email, req.Token, common.PasswordResetPurpose) {
		common.ApiErrorI18n(c, i18n.MsgUserPasswordResetLinkInvalid)
		return
	}
	password := common.GenerateVerificationCode(12)
	err = model.ResetUserPasswordByEmail(req.Email, password)
	if err != nil {
		if errors.Is(err, model.ErrEmailNotFound) || errors.Is(err, model.ErrEmailAmbiguous) {
			common.ApiErrorI18n(c, i18n.MsgUserPasswordResetLinkInvalid)
			return
		}
		common.ApiError(c, err)
		return
	}
	common.DeleteKey(req.Email, common.PasswordResetPurpose)
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    password,
	})
	return
}
