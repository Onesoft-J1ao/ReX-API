package model

import (
	"errors"
	"maps"
	"strconv"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/pkg/jsplugin"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/config"
	"github.com/QuantumNous/new-api/setting/console_setting"
	"github.com/QuantumNous/new-api/setting/model_rewrite_setting"
	"github.com/QuantumNous/new-api/setting/model_setting"
	"github.com/QuantumNous/new-api/setting/new_user_notice_setting"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/QuantumNous/new-api/setting/performance_setting"
	"github.com/QuantumNous/new-api/setting/playground_setting"
	"github.com/QuantumNous/new-api/setting/prompt_setting"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/QuantumNous/new-api/setting/system_setting"
	"gorm.io/gorm"
)

type Option struct {
	Key   string `json:"key" gorm:"primaryKey"`
	Value string `json:"value" gorm:"type:text"`
}

func AllOption() ([]*Option, error) {
	var options []*Option
	var err error
	err = DB.Find(&options).Error
	return options, err
}

func InitOptionMap() {
	common.OptionMapRWMutex.Lock()
	common.OptionMap = make(map[string]string)

	// 添加原有的系统配置
	common.OptionMap["FileUploadPermission"] = strconv.Itoa(common.FileUploadPermission)
	common.OptionMap["FileDownloadPermission"] = strconv.Itoa(common.FileDownloadPermission)
	common.OptionMap["ImageUploadPermission"] = strconv.Itoa(common.ImageUploadPermission)
	common.OptionMap["ImageDownloadPermission"] = strconv.Itoa(common.ImageDownloadPermission)
	common.OptionMap["PasswordLoginEnabled"] = strconv.FormatBool(common.PasswordLoginEnabled)
	common.OptionMap["PasswordRegisterEnabled"] = strconv.FormatBool(common.PasswordRegisterEnabled)
	common.OptionMap["EmailVerificationEnabled"] = strconv.FormatBool(common.EmailVerificationEnabled)
	common.OptionMap["GitHubOAuthEnabled"] = strconv.FormatBool(common.GitHubOAuthEnabled)
	common.OptionMap["LinuxDOOAuthEnabled"] = strconv.FormatBool(common.LinuxDOOAuthEnabled)
	common.OptionMap["TelegramOAuthEnabled"] = strconv.FormatBool(common.TelegramOAuthEnabled)
	common.OptionMap["WeChatAuthEnabled"] = strconv.FormatBool(common.WeChatAuthEnabled)
	common.OptionMap["TurnstileCheckEnabled"] = strconv.FormatBool(common.TurnstileCheckEnabled)
	common.OptionMap["HCaptchaEnabled"] = strconv.FormatBool(common.HCaptchaEnabled)
	common.OptionMap["CapEnabled"] = strconv.FormatBool(common.CapEnabled)
	common.OptionMap["ForceCheckinCaptcha"] = strconv.FormatBool(common.ForceCheckinCaptcha)
	common.OptionMap["ForceRedemptionCaptcha"] = strconv.FormatBool(common.ForceRedemptionCaptcha)
	common.OptionMap["PhantomCheckEnabled"] = strconv.FormatBool(common.PhantomCheckEnabled)
	common.OptionMap["HCaptchaEnabled"] = strconv.FormatBool(common.HCaptchaEnabled)
	common.OptionMap["HCaptchaSiteKey"] = common.HCaptchaSiteKey
	common.OptionMap["HCaptchaSecretKey"] = common.HCaptchaSecretKey
	common.OptionMap["CapEnabled"] = strconv.FormatBool(common.CapEnabled)
	common.OptionMap["CapServerURL"] = common.CapServerURL
	common.OptionMap["CapAdminAPIKey"] = common.CapAdminAPIKey
	common.OptionMap["CapSiteKey"] = common.CapSiteKey
	common.OptionMap["CapSecretKey"] = common.CapSecretKey
	common.OptionMap["CapCheckinSiteKey"] = common.CapCheckinSiteKey
	common.OptionMap["CapCheckinSecretKey"] = common.CapCheckinSecretKey
	common.OptionMap["ForceCheckinCaptcha"] = strconv.FormatBool(common.ForceCheckinCaptcha)
	common.OptionMap["ForceRedemptionCaptcha"] = strconv.FormatBool(common.ForceRedemptionCaptcha)
	common.OptionMap["ForceRecordIpLog"] = strconv.FormatBool(common.ForceRecordIpLog)
	common.OptionMap["CaptchaType"] = common.CaptchaType
	common.OptionMap["LoginCaptchaDifficulty"] = strconv.Itoa(common.LoginCaptchaDifficulty)
	common.OptionMap["CheckinCaptchaDifficulty"] = strconv.Itoa(common.CheckinCaptchaDifficulty)
	common.OptionMap["PaymentAnnouncement"] = common.PaymentAnnouncement
	common.OptionMap["CustomTabs"] = common.CustomTabs
	common.OptionMap["StatusCheckGroups"] = common.StatusCheckGroups
	common.OptionMap["StatusCheckCacheExcludedModels"] = common.StatusCheckCacheExcludedModels
	common.OptionMap["StatusCheckAnnouncement"] = common.StatusCheckAnnouncement
	common.OptionMap["StatusCheckFlexibleMode"] = common.StatusCheckFlexibleMode
	common.OptionMap["PlaygroundSettings"] = playground_setting.ToJSONString()
	common.OptionMap["NoticePopupEnabled"] = strconv.FormatBool(common.NoticePopupEnabled)
	common.OptionMap["NoticePopupMode"] = common.NoticePopupMode
	common.OptionMap["NoticePopupOnDashboardEnabled"] = strconv.FormatBool(common.NoticePopupOnDashboardEnabled)
	common.OptionMap["NoticeHeaderButtonMode"] = common.NoticeHeaderButtonMode
	common.OptionMap["RegisterEnabled"] = strconv.FormatBool(common.RegisterEnabled)
	common.OptionMap["RegisterDailyLimit"] = strconv.Itoa(common.RegisterDailyLimit)
	common.OptionMap["AutomaticDisableChannelEnabled"] = strconv.FormatBool(common.AutomaticDisableChannelEnabled)
	common.OptionMap["AutomaticEnableChannelEnabled"] = strconv.FormatBool(common.AutomaticEnableChannelEnabled)
	common.OptionMap["ChannelAutoStatusEmailEnabled"] = strconv.FormatBool(common.ChannelAutoStatusEmailEnabled)
	common.OptionMap["SupportEnabled"] = strconv.FormatBool(common.SupportEnabled)
	common.OptionMap["LogConsumeEnabled"] = strconv.FormatBool(common.LogConsumeEnabled)
	common.OptionMap["DisplayInCurrencyEnabled"] = strconv.FormatBool(common.DisplayInCurrencyEnabled)
	common.OptionMap["DisplayTokenStatEnabled"] = strconv.FormatBool(common.DisplayTokenStatEnabled)
	common.OptionMap["DrawingEnabled"] = strconv.FormatBool(common.DrawingEnabled)
	common.OptionMap["TaskEnabled"] = strconv.FormatBool(common.TaskEnabled)
	common.OptionMap["TaskPluginEnabled"] = strconv.FormatBool(constant.TaskPluginEnabled)
	jsplugin.DefaultRegistry.SetEnabled(constant.TaskPluginEnabled)
	common.OptionMap["TaskPluginOverrideEnabled"] = strconv.FormatBool(constant.TaskPluginOverrideEnabled)
	jsplugin.DefaultRegistry.SetOverrideEnabled(constant.TaskPluginOverrideEnabled)
	common.OptionMap[setting.TaskPluginMarketplaceSourcesKey] = setting.TaskPluginMarketplaceSources2JsonString()
	common.OptionMap[setting.TaskPluginDisabledFactoryKeysKey] = "[]"
	jsplugin.DefaultRegistry.SetDisabledFactoryKeys(nil)
	common.OptionMap["DataExportEnabled"] = strconv.FormatBool(common.DataExportEnabled)
	common.OptionMap["ChannelDisableThreshold"] = strconv.FormatFloat(common.ChannelDisableThreshold, 'f', -1, 64)
	common.OptionMap["EmailDomainRestrictionEnabled"] = strconv.FormatBool(common.EmailDomainRestrictionEnabled)
	common.OptionMap["EmailAliasRestrictionEnabled"] = strconv.FormatBool(common.EmailAliasRestrictionEnabled)
	common.OptionMap["EmailDomainWhitelist"] = strings.Join(common.EmailDomainWhitelist, ",")
	common.OptionMap["SMTPServer"] = ""
	common.OptionMap["SMTPFrom"] = ""
	common.OptionMap["SMTPPort"] = strconv.Itoa(common.SMTPPort)
	common.OptionMap["SMTPAccount"] = ""
	common.OptionMap["SMTPToken"] = ""
	common.OptionMap["SMTPSSLEnabled"] = strconv.FormatBool(common.SMTPSSLEnabled)
	common.OptionMap["SMTPStartTLSEnabled"] = strconv.FormatBool(common.SMTPStartTLSEnabled)
	common.OptionMap["SMTPInsecureSkipVerify"] = strconv.FormatBool(common.SMTPInsecureSkipVerify)
	common.OptionMap["SMTPForceAuthLogin"] = strconv.FormatBool(common.SMTPForceAuthLogin)
	common.OptionMap["EmailVerificationTemplate"] = common.EmailVerificationTemplate
	common.OptionMap["UserBannedMessage"] = common.UserBannedMessage
	common.OptionMap["Notice"] = ""
	common.OptionMap["About"] = ""
	common.OptionMap["HomePageContent"] = ""
	common.OptionMap["LandingModels"] = ""
	common.OptionMap["Footer"] = common.Footer
	common.OptionMap["SystemName"] = common.SystemName
	common.OptionMap["Logo"] = common.Logo
	common.OptionMap["ServerAddress"] = ""
	common.OptionMap["TaskPublicAddress"] = system_setting.TaskPublicAddress
	common.OptionMap["WorkerUrl"] = system_setting.WorkerUrl
	common.OptionMap["WorkerValidKey"] = system_setting.WorkerValidKey
	common.OptionMap["WorkerAllowHttpImageRequestEnabled"] = strconv.FormatBool(system_setting.WorkerAllowHttpImageRequestEnabled)
	common.OptionMap["WorkerMeshyImageProxyEnabled"] = strconv.FormatBool(system_setting.WorkerMeshyImageProxyEnabled)
	common.OptionMap["WorkerMeshyImageProxyBaseURL"] = system_setting.WorkerMeshyImageProxyBaseURL
	common.OptionMap["WorkerMeshyImageProxyAPIKey"] = system_setting.WorkerMeshyImageProxyAPIKey
	common.OptionMap["PayAddress"] = ""
	common.OptionMap["CustomCallbackAddress"] = ""
	common.OptionMap["EpayId"] = ""
	common.OptionMap["EpayKey"] = ""
	common.OptionMap["EpayGateways"] = operation_setting.EpayGateways2JsonString()
	common.OptionMap["Price"] = strconv.FormatFloat(operation_setting.Price, 'f', -1, 64)
	common.OptionMap["USDExchangeRate"] = strconv.FormatFloat(operation_setting.USDExchangeRate, 'f', -1, 64)
	common.OptionMap["MinTopUp"] = strconv.Itoa(operation_setting.MinTopUp)
	common.OptionMap["StripeMinTopUp"] = strconv.Itoa(setting.StripeMinTopUp)
	common.OptionMap["StripeApiSecret"] = setting.StripeApiSecret
	common.OptionMap["StripeWebhookSecret"] = setting.StripeWebhookSecret
	common.OptionMap["StripePriceId"] = setting.StripePriceId
	common.OptionMap["StripeUnitPrice"] = strconv.FormatFloat(setting.StripeUnitPrice, 'f', -1, 64)
	common.OptionMap["StripePromotionCodesEnabled"] = strconv.FormatBool(setting.StripePromotionCodesEnabled)
	common.OptionMap["CreemApiKey"] = setting.CreemApiKey
	common.OptionMap["CreemProducts"] = setting.CreemProducts
	common.OptionMap["CreemTestMode"] = strconv.FormatBool(setting.CreemTestMode)
	common.OptionMap["CreemWebhookSecret"] = setting.CreemWebhookSecret
	common.OptionMap["WaffoEnabled"] = strconv.FormatBool(setting.WaffoEnabled)
	common.OptionMap["WaffoApiKey"] = setting.WaffoApiKey
	common.OptionMap["WaffoPrivateKey"] = setting.WaffoPrivateKey
	common.OptionMap["WaffoPublicCert"] = setting.WaffoPublicCert
	common.OptionMap["WaffoSandboxPublicCert"] = setting.WaffoSandboxPublicCert
	common.OptionMap["WaffoSandboxApiKey"] = setting.WaffoSandboxApiKey
	common.OptionMap["WaffoSandboxPrivateKey"] = setting.WaffoSandboxPrivateKey
	common.OptionMap["WaffoSandbox"] = strconv.FormatBool(setting.WaffoSandbox)
	common.OptionMap["WaffoMerchantId"] = setting.WaffoMerchantId
	common.OptionMap["WaffoNotifyUrl"] = setting.WaffoNotifyUrl
	common.OptionMap["WaffoReturnUrl"] = setting.WaffoReturnUrl
	common.OptionMap["WaffoSubscriptionReturnUrl"] = setting.WaffoSubscriptionReturnUrl
	common.OptionMap["WaffoCurrency"] = setting.WaffoCurrency
	common.OptionMap["WaffoUnitPrice"] = strconv.FormatFloat(setting.WaffoUnitPrice, 'f', -1, 64)
	common.OptionMap["WaffoMinTopUp"] = strconv.Itoa(setting.WaffoMinTopUp)
	common.OptionMap["WaffoPayMethods"] = setting.WaffoPayMethods2JsonString()
	common.OptionMap["WaffoPancakeMerchantID"] = setting.WaffoPancakeMerchantID
	common.OptionMap["WaffoPancakePrivateKey"] = setting.WaffoPancakePrivateKey
	common.OptionMap["WaffoPancakeReturnURL"] = setting.WaffoPancakeReturnURL
	common.OptionMap["WaffoPancakeUseConfiguredProductPrice"] = strconv.FormatBool(setting.WaffoPancakeUseConfiguredProductPrice)
	common.OptionMap["WaffoPancakeUSDToCurrencyRate"] = strconv.FormatFloat(setting.WaffoPancakeUSDToCurrencyRate, 'f', -1, 64)
	common.OptionMap["WaffoPancakeUnitPrice"] = strconv.FormatFloat(setting.WaffoPancakeUnitPrice, 'f', -1, 64)
	common.OptionMap["WaffoPancakeMinTopUp"] = strconv.Itoa(setting.WaffoPancakeMinTopUp)
	common.OptionMap["WaffoPancakeStoreID"] = setting.WaffoPancakeStoreID
	common.OptionMap["WaffoPancakeProductID"] = setting.WaffoPancakeProductID
	common.OptionMap["MoneroEnabled"] = strconv.FormatBool(setting.MoneroEnabled)
	common.OptionMap["MoneroWalletRPCURL"] = setting.MoneroWalletRPCURL
	common.OptionMap["MoneroWalletRPCUsername"] = setting.MoneroWalletRPCUsername
	common.OptionMap["MoneroWalletRPCPassword"] = setting.MoneroWalletRPCPassword
	common.OptionMap["MoneroNetwork"] = setting.MoneroNetwork
	common.OptionMap["MoneroConfirmations"] = strconv.Itoa(setting.MoneroConfirmations)
	common.OptionMap["MoneroMaxSubaddresses"] = strconv.Itoa(setting.MoneroMaxSubaddresses)
	common.OptionMap["MoneroUSDToCurrencyRate"] = strconv.FormatFloat(setting.MoneroUSDToCurrencyRate, 'f', -1, 64)
	common.OptionMap["NowPaymentsEnabled"] = strconv.FormatBool(setting.NowPaymentsEnabled)
	common.OptionMap["NowPaymentsAPIKey"] = setting.NowPaymentsAPIKey
	common.OptionMap["NowPaymentsIPNSecret"] = setting.NowPaymentsIPNSecret
	common.OptionMap["NowPaymentsAPIBaseURL"] = setting.NowPaymentsAPIBaseURL
	common.OptionMap["NowPaymentsPayCurrencies"] = setting.NowPaymentsPayCurrencies
	common.OptionMap["NowPaymentsMinTopUp"] = strconv.Itoa(setting.NowPaymentsMinTopUp)
	common.OptionMap["NowPaymentsUSDToCurrencyRate"] = strconv.FormatFloat(setting.NowPaymentsUSDToCurrencyRate, 'f', -1, 64)
	common.OptionMap["NowPaymentsPaymentExpirationMins"] = strconv.Itoa(setting.NowPaymentsPaymentExpirationMins)
	common.OptionMap["TopupGroupRatio"] = common.TopupGroupRatio2JSONString()
	common.OptionMap["Chats"] = setting.Chats2JsonString()
	common.OptionMap["AutoGroups"] = setting.AutoGroups2JsonString()
	common.OptionMap["DefaultUseAutoGroup"] = strconv.FormatBool(setting.DefaultUseAutoGroup)
	common.OptionMap["AutoGroupDescription"] = setting.AutoGroupDescription
	common.OptionMap["MaxTokenAutoGroups"] = strconv.Itoa(setting.GetMaxTokenAutoGroups())
	common.OptionMap["PayMethods"] = operation_setting.PayMethods2JsonString()
	common.OptionMap["GitHubClientId"] = ""
	common.OptionMap["GitHubClientSecret"] = ""
	common.OptionMap["GitHubAPIToken"] = ""
	common.OptionMap["TelegramBotToken"] = ""
	common.OptionMap["TelegramBotName"] = ""
	common.OptionMap["WeChatServerAddress"] = ""
	common.OptionMap["WeChatServerToken"] = ""
	common.OptionMap["WeChatAccountQRCodeImageURL"] = ""
	common.OptionMap["TurnstileSiteKey"] = ""
	common.OptionMap["TurnstileSecretKey"] = ""
	common.OptionMap["HCaptchaSiteKey"] = common.HCaptchaSiteKey
	common.OptionMap["HCaptchaSecretKey"] = common.HCaptchaSecretKey
	common.OptionMap["CapServerURL"] = common.CapServerURL
	common.OptionMap["CapAdminAPIKey"] = common.CapAdminAPIKey
	common.OptionMap["CapSiteKey"] = common.CapSiteKey
	common.OptionMap["CapSecretKey"] = common.CapSecretKey
	common.OptionMap["CapCheckinSiteKey"] = common.CapCheckinSiteKey
	common.OptionMap["CapCheckinSecretKey"] = common.CapCheckinSecretKey
	common.OptionMap["CaptchaType"] = common.CaptchaType
	common.OptionMap["LoginCaptchaDifficulty"] = strconv.Itoa(common.LoginCaptchaDifficulty)
	common.OptionMap["CheckinCaptchaDifficulty"] = strconv.Itoa(common.CheckinCaptchaDifficulty)
	common.OptionMap["PhantomServiceURL"] = ""
	common.OptionMap["QuotaForNewUser"] = strconv.Itoa(common.QuotaForNewUser)
	common.OptionMap["QuotaForInviter"] = strconv.Itoa(common.QuotaForInviter)
	common.OptionMap["QuotaForInvitee"] = strconv.Itoa(common.QuotaForInvitee)
	common.OptionMap["QuotaRemindEnabled"] = strconv.FormatBool(common.QuotaRemindEnabled)
	common.OptionMap["QuotaRemindThreshold"] = strconv.Itoa(common.QuotaRemindThreshold)
	common.OptionMap["PreConsumedQuota"] = strconv.Itoa(common.PreConsumedQuota)
	common.OptionMap["SupportMessageLimit"] = strconv.Itoa(common.SupportMessageLimit)
	common.OptionMap["ModelRequestRateLimitCount"] = strconv.Itoa(setting.ModelRequestRateLimitCount)
	common.OptionMap["ModelRequestRateLimitDurationMinutes"] = strconv.Itoa(setting.ModelRequestRateLimitDurationMinutes)
	common.OptionMap["ModelRequestRateLimitSuccessCount"] = strconv.Itoa(setting.ModelRequestRateLimitSuccessCount)
	common.OptionMap["ModelRequestRateLimitGroup"] = setting.ModelRequestRateLimitGroup2JSONString()
	common.OptionMap["ModelRatio"] = ratio_setting.ModelRatio2JSONString()
	common.OptionMap["ModelPrice"] = ratio_setting.ModelPrice2JSONString()
	common.OptionMap["CacheRatio"] = ratio_setting.CacheRatio2JSONString()
	common.OptionMap["CreateCacheRatio"] = ratio_setting.CreateCacheRatio2JSONString()
	common.OptionMap["GroupRatio"] = ratio_setting.GroupRatio2JSONString()
	common.OptionMap["GroupGroupRatio"] = ratio_setting.GroupGroupRatio2JSONString()
	common.OptionMap["GroupDefaultModel"] = ratio_setting.GroupDefaultModel2JSONString()
	common.OptionMap["GroupRetryTimes"] = ratio_setting.GroupRetryTimes2JSONString()
	common.OptionMap["UserUsableGroups"] = setting.UserUsableGroups2JSONString()
	common.OptionMap["CompletionRatio"] = ratio_setting.CompletionRatio2JSONString()
	common.OptionMap["ImageRatio"] = ratio_setting.ImageRatio2JSONString()
	common.OptionMap["AudioRatio"] = ratio_setting.AudioRatio2JSONString()
	common.OptionMap["AudioCompletionRatio"] = ratio_setting.AudioCompletionRatio2JSONString()
	common.OptionMap["TopUpLink"] = common.TopUpLink
	//common.OptionMap["ChatLink"] = common.ChatLink
	//common.OptionMap["ChatLink2"] = common.ChatLink2
	common.OptionMap["QuotaPerUnit"] = strconv.FormatFloat(common.QuotaPerUnit, 'f', -1, 64)
	common.OptionMap["RetryTimes"] = strconv.Itoa(common.RetryTimes)
	common.OptionMap["DataExportInterval"] = strconv.Itoa(common.DataExportInterval)
	common.OptionMap["DataExportDefaultTime"] = common.DataExportDefaultTime
	common.OptionMap["DefaultCollapseSidebar"] = strconv.FormatBool(common.DefaultCollapseSidebar)
	common.OptionMap["MjNotifyEnabled"] = strconv.FormatBool(setting.MjNotifyEnabled)
	common.OptionMap["MjAccountFilterEnabled"] = strconv.FormatBool(setting.MjAccountFilterEnabled)
	common.OptionMap["MjModeClearEnabled"] = strconv.FormatBool(setting.MjModeClearEnabled)
	common.OptionMap["MjForwardUrlEnabled"] = strconv.FormatBool(setting.MjForwardUrlEnabled)
	common.OptionMap["MjActionCheckSuccessEnabled"] = strconv.FormatBool(setting.MjActionCheckSuccessEnabled)
	common.OptionMap["CheckSensitiveEnabled"] = strconv.FormatBool(setting.CheckSensitiveEnabled)
	common.OptionMap["DemoSiteEnabled"] = strconv.FormatBool(operation_setting.DemoSiteEnabled)
	common.OptionMap["SelfUseModeEnabled"] = strconv.FormatBool(operation_setting.SelfUseModeEnabled)
	common.OptionMap["ModelRequestRateLimitEnabled"] = strconv.FormatBool(setting.ModelRequestRateLimitEnabled)
	common.OptionMap["CheckSensitiveOnPromptEnabled"] = strconv.FormatBool(setting.CheckSensitiveOnPromptEnabled)
	common.OptionMap["StopOnSensitiveEnabled"] = strconv.FormatBool(setting.StopOnSensitiveEnabled)
	common.OptionMap["SensitiveWords"] = setting.SensitiveWordsToString()
	common.OptionMap["StreamCacheQueueLength"] = strconv.Itoa(setting.StreamCacheQueueLength)
	common.OptionMap["AutomaticDisableKeywords"] = operation_setting.AutomaticDisableKeywordsToString()
	common.OptionMap["AutomaticDisableStatusCodes"] = operation_setting.AutomaticDisableStatusCodesToString()
	common.OptionMap["AutomaticRetryStatusCodes"] = operation_setting.AutomaticRetryStatusCodesToString()
	common.OptionMap["ExposeRatioEnabled"] = strconv.FormatBool(ratio_setting.IsExposeRatioEnabled())

	// 自动添加所有注册的模型配置
	modelConfigs := config.GlobalConfig.ExportAllConfigs()
	for k, v := range modelConfigs {
		common.OptionMap[k] = v
	}

	common.OptionMapRWMutex.Unlock()
	loadOptionsFromDatabase()
}

func loadOptionsFromDatabase() {
	requestPolicyOptionMutex.Lock()
	defer requestPolicyOptionMutex.Unlock()
	defer func() {
		if err := refreshRequestPolicySnapshot(); err != nil {
			common.SysError("invalid request policy: " + err.Error())
		}
	}()
	passkeyOptionMutex.Lock()
	defer passkeyOptionMutex.Unlock()
	options, _ := AllOption()
	hasPopupMode := false
	hasEpayGateways := false
	legacyDashboardPopupEnabled := false
	passkeyOptions := make(map[string]string)
	for _, option := range options {
		if option.Key == "NoticePopupMode" {
			hasPopupMode = true
		}
		if option.Key == "EpayGateways" {
			hasEpayGateways = true
		}
		if option.Key == "NoticePopupOnDashboardEnabled" && option.Value == "true" {
			legacyDashboardPopupEnabled = true
		}
		if IsPasskeyDomainOption(option.Key) {
			passkeyOptions[option.Key] = option.Value
			continue
		}
		err := updateOptionMap(option.Key, option.Value)
		if err != nil {
			common.SysLog("failed to update option map: " + err.Error())
		}
	}
	if !hasEpayGateways && operation_setting.MigrateLegacyEpayGateway() {
		value := operation_setting.EpayGateways2JsonString()
		common.OptionMap["EpayGateways"] = value
		option := Option{Key: "EpayGateways"}
		if err := DB.FirstOrCreate(&option, Option{Key: "EpayGateways"}).Error; err != nil {
			common.SysLog("failed to create migrated Epay gateways option: " + err.Error())
			return
		}
		option.Value = value
		if err := DB.Save(&option).Error; err != nil {
			common.SysLog("failed to persist migrated Epay gateways: " + err.Error())
		}
	}
	applyPasskeyDomainOptions(passkeyOptions)
	if !hasPopupMode && legacyDashboardPopupEnabled {
		_ = updateOptionMap("NoticePopupMode", "both")
	}
}

func SyncOptions(frequency int) {
	for {
		time.Sleep(time.Duration(frequency) * time.Second)
		common.SysLog("syncing options from database")
		loadOptionsFromDatabase()
	}
}

func validateOptionValue(key string, value string) error {
	if err := console_setting.ValidatePublicOption(key, value); err != nil {
		return err
	}
	if strings.HasPrefix(key, "prompt_setting.") {
		return prompt_setting.ValidateOption(key, value)
	}
	if strings.HasPrefix(key, "model_rewrite_setting.") {
		return model_rewrite_setting.ValidateOption(key, value)
	}
	if strings.HasPrefix(key, "new_user_notice_setting.") {
		return new_user_notice_setting.ValidateOption(key, value)
	}
	if key == "console_setting.model_square_visible_groups" {
		_, err := console_setting.NormalizeModelSquareVisibleGroups(value)
		return err
	}
	if key == "console_setting.group_access_rules" {
		_, err := console_setting.NormalizeGroupAccessRules(value)
		return err
	}
	if key == "console_setting.group_families" {
		_, err := console_setting.NormalizeGroupFamilies(value)
		return err
	}
	if key == "console_setting.group_endpoints" {
		_, err := console_setting.NormalizeGroupEndpointRules(value)
		return err
	}
	if err := operation_setting.ValidateQuotaOption(key, value); err != nil {
		return err
	}
	if key == operation_setting.ToolPriceOptionKey {
		return operation_setting.ValidateToolPricesJSON(value)
	}
	if key == "EpayGateways" {
		return operation_setting.ValidateEpayGatewaysJSON(value)
	}
	if key == "error_rewrite.enabled" {
		_, err := strconv.ParseBool(value)
		return err
	}
	if key == "error_rewrite.rules" {
		return operation_setting.ValidateErrorRewriteRulesJSON(value)
	}
	if key == operation_setting.ChannelTestConcurrencyOptionKey {
		return operation_setting.ValidateChannelTestConcurrency(value)
	}
	if key == "MaxTokenAutoGroups" {
		return setting.ValidateMaxTokenAutoGroups(value)
	}
	if key == "global.effort_model_routes" {
		return model_setting.ValidateEffortModelRoutes(value)
	}
	if key == "SupportMessageLimit" {
		limit, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil || limit < 1 || limit > 1000 {
			return errors.New("SupportMessageLimit must be between 1 and 1000")
		}
	}
	if key == "EmailVerificationTemplate" {
		return common.ValidateEmailVerificationTemplate(value)
	}
	// These three hold a raw quota count, not a currency amount. The form used to
	// accept decimals, and strconv.Atoi fails on them; the failure was discarded,
	// so saving 0.05 stored the string but left the in-memory grant at 0 and new
	// users were credited nothing. Reject anything that is not a whole,
	// non-negative number so the save fails loudly instead.
	if key == "QuotaForNewUser" || key == "QuotaForInviter" || key == "QuotaForInvitee" {
		quota, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil || quota < 0 {
			return errors.New(key + " must be a non-negative whole number of quota units, not a decimal")
		}
	}
	return validateNumericOption(key, value)
}

func normalizeOptionValue(key, value string) (string, error) {
	switch key {
	case "console_setting.model_square_visible_groups":
		return console_setting.NormalizeModelSquareVisibleGroups(value)
	case "console_setting.group_access_rules":
		return console_setting.NormalizeGroupAccessRules(value)
	case "console_setting.group_families":
		return console_setting.NormalizeGroupFamilies(value)
	case "console_setting.group_endpoints":
		return console_setting.NormalizeGroupEndpointRules(value)
	default:
		return value, nil
	}
}

func UpdateOption(key string, value string) error {
	if IsRequestPolicyOption(key) {
		return UpdateRequestPolicyOptions(map[string]string{key: value})
	}
	if IsPasskeyDomainOption(key) {
		_, err := UpdatePasskeyDomainOptions(map[string]string{key: value}, false, "")
		return err
	}
	if IsModelPricingOption(key) {
		return UpdateModelPricingOptions(map[string]string{key: value})
	}
	normalizedValue, err := normalizeOptionValue(key, value)
	if err != nil {
		return err
	}
	value = normalizedValue
	if err := validateOptionValue(key, value); err != nil {
		return err
	}
	// Save to database first
	option := Option{
		Key: key,
	}
	// https://gorm.io/docs/update.html#Save-All-Fields
	DB.FirstOrCreate(&option, Option{Key: key})
	option.Value = value
	// Save is a combination function.
	// If save value does not contain primary key, it will execute Create,
	// otherwise it will execute Update (with all fields).
	DB.Save(&option)
	// Update OptionMap
	if err := updateOptionMap(key, value); err != nil {
		return err
	}
	// 遗留键别名。分组设置页历史上把倍率存成裸 `GroupRatio` / `GroupGroupRatio`，
	// 而网关读的是注册过的 `group_ratio_setting.*` —— 于是「后台改分组倍率不
	// 生效」。这里补一次写入，让老键名的保存真正落到生效键上。
	if alias, ok := legacyOptionAliases[key]; ok {
		return UpdateOption(alias, value)
	}
	return nil
}

// legacyOptionAliases maps a legacy option key to the registered key that
// actually feeds the running configuration. Only keys whose value is still
// written under the old name belong here.
var legacyOptionAliases = map[string]string{
	"GroupRatio":      "group_ratio_setting.group_ratio",
	"GroupGroupRatio": "group_ratio_setting.group_group_ratio",
}

// UpdateOptionsBulk persists multiple key/value pairs in a single database
// transaction, then dispatches them through updateOptionMap in one pass. If
// any DB write fails the whole transaction rolls back and no in-memory state
// is touched — safe for callers that must commit a set of related options
// atomically (e.g. payment gateway binding).
func UpdateOptionsBulk(values map[string]string) error {
	if len(values) == 0 {
		return nil
	}
	for key := range values {
		if IsPasskeyDomainOption(key) {
			_, err := UpdatePasskeyDomainOptions(values, false, "")
			return err
		}
	}
	for key, value := range values {
		normalizedValue, err := normalizeOptionValue(key, value)
		if err != nil {
			return err
		}
		values[key] = normalizedValue
		value = normalizedValue
		if err := validateOptionValue(key, value); err != nil {
			return err
		}
	}
	var policySnapshot *RequestPolicySnapshot
	for key := range values {
		if IsRequestPolicyOption(key) {
			requestPolicyOptionMutex.Lock()
			defer requestPolicyOptionMutex.Unlock()
			options := maps.Clone(CurrentRequestPolicy().Options)
			for key, value := range values {
				if IsRequestPolicyOption(key) {
					options[key] = value
				}
			}
			var err error
			policySnapshot, err = BuildRequestPolicy(options)
			if err != nil {
				return err
			}
			break
		}
	}

	err := DB.Transaction(func(tx *gorm.DB) error {
		for k, v := range values {
			option := Option{Key: k}
			if err := tx.FirstOrCreate(&option, Option{Key: k}).Error; err != nil {
				return err
			}
			option.Value = v
			if err := tx.Save(&option).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	for k, v := range values {
		if err := updateOptionMap(k, v); err != nil {
			return err
		}
	}
	if policySnapshot != nil {
		requestPolicySnapshot.Store(policySnapshot)
	}
	return nil
}

// applyQuotaOption assigns a raw quota option, keeping the current value when the
// stored string is not a whole non-negative number. The settings form once
// accepted decimals; loading such a value must not silently reset the grant to
// zero, which is what discarding strconv.Atoi's error used to do.
func applyQuotaOption(target *int, value string) {
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || parsed < 0 {
		common.SysLog("ignoring invalid quota option value: " + value)
		return
	}
	*target = parsed
}

func updateOptionMap(key string, value string) (err error) {
	if key == retiredThemeOptionKey {
		common.OptionMapRWMutex.Lock()
		delete(common.OptionMap, key)
		common.OptionMapRWMutex.Unlock()
		return nil
	}
	common.OptionMapRWMutex.Lock()
	defer common.OptionMapRWMutex.Unlock()
	common.OptionMap[key] = value

	// 检查是否是模型配置 - 使用更规范的方式处理
	if handleConfigUpdate(key, value) {
		return nil // 已由配置系统处理
	}

	// 处理传统配置项...
	if strings.HasSuffix(key, "Permission") {
		intValue, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			common.SysLog("ignoring invalid permission option " + key + "=" + value)
		} else {
			switch key {
			case "FileUploadPermission":
				common.FileUploadPermission = intValue
			case "FileDownloadPermission":
				common.FileDownloadPermission = intValue
			case "ImageUploadPermission":
				common.ImageUploadPermission = intValue
			case "ImageDownloadPermission":
				common.ImageDownloadPermission = intValue
			}
		}
	}
	if strings.HasSuffix(key, "Enabled") || key == "DefaultCollapseSidebar" || key == "DefaultUseAutoGroup" || key == "SMTPForceAuthLogin" || key == "SMTPInsecureSkipVerify" || key == "CapEnabled" || key == "ForceCheckinCaptcha" || key == "ForceRedemptionCaptcha" || key == "ForceRecordIpLog" {
		boolValue := value == "true"
		switch key {
		case "PasswordRegisterEnabled":
			common.PasswordRegisterEnabled = boolValue
		case "PasswordLoginEnabled":
			common.PasswordLoginEnabled = boolValue
		case "EmailVerificationEnabled":
			common.EmailVerificationEnabled = boolValue
		case "GitHubOAuthEnabled":
			common.GitHubOAuthEnabled = boolValue
		case "LinuxDOOAuthEnabled":
			common.LinuxDOOAuthEnabled = boolValue
		case "WeChatAuthEnabled":
			common.WeChatAuthEnabled = boolValue
		case "TelegramOAuthEnabled":
			common.TelegramOAuthEnabled = boolValue
		case "TurnstileCheckEnabled":
			common.TurnstileCheckEnabled = boolValue
		case "HCaptchaEnabled":
			common.HCaptchaEnabled = boolValue
		case "CapEnabled":
			common.CapEnabled = boolValue
		case "ForceCheckinCaptcha":
			common.ForceCheckinCaptcha = boolValue
		case "ForceRedemptionCaptcha":
			common.ForceRedemptionCaptcha = boolValue
		case "ForceRecordIpLog":
			common.ForceRecordIpLog = boolValue
		case "PhantomCheckEnabled":
			common.PhantomCheckEnabled = boolValue
		case "NoticePopupEnabled":
			common.NoticePopupEnabled = boolValue
		case "NoticePopupOnDashboardEnabled":
			common.NoticePopupOnDashboardEnabled = boolValue
		case "RegisterEnabled":
			common.RegisterEnabled = boolValue
		case "EmailDomainRestrictionEnabled":
			common.EmailDomainRestrictionEnabled = boolValue
		case "EmailAliasRestrictionEnabled":
			common.EmailAliasRestrictionEnabled = boolValue
		case "AutomaticDisableChannelEnabled":
			common.AutomaticDisableChannelEnabled = boolValue
		case "AutomaticEnableChannelEnabled":
			common.AutomaticEnableChannelEnabled = boolValue
		case "ChannelAutoStatusEmailEnabled":
			common.ChannelAutoStatusEmailEnabled = boolValue
		case "SupportEnabled":
			common.SupportEnabled = boolValue
		case "LogConsumeEnabled":
			common.LogConsumeEnabled = boolValue
		case "DisplayInCurrencyEnabled":
			// 兼容旧字段：同步到新配置 general_setting.quota_display_type（运行时生效）
			// true -> USD, false -> TOKENS
			newVal := "USD"
			if !boolValue {
				newVal = "TOKENS"
			}
			if cfg := config.GlobalConfig.Get("general_setting"); cfg != nil {
				_ = config.UpdateConfigFromMap(cfg, map[string]string{"quota_display_type": newVal})
			}
		case "DisplayTokenStatEnabled":
			common.DisplayTokenStatEnabled = boolValue
		case "DrawingEnabled":
			common.DrawingEnabled = boolValue
		case "TaskEnabled":
			common.TaskEnabled = boolValue
		case "TaskPluginEnabled":
			constant.TaskPluginEnabled = boolValue
			jsplugin.DefaultRegistry.SetEnabled(boolValue)
		case "TaskPluginOverrideEnabled":
			constant.TaskPluginOverrideEnabled = boolValue
			jsplugin.DefaultRegistry.SetOverrideEnabled(boolValue)
		case "DataExportEnabled":
			common.DataExportEnabled = boolValue
		case "DefaultCollapseSidebar":
			common.DefaultCollapseSidebar = boolValue
		case "MjNotifyEnabled":
			setting.MjNotifyEnabled = boolValue
		case "MjAccountFilterEnabled":
			setting.MjAccountFilterEnabled = boolValue
		case "MjModeClearEnabled":
			setting.MjModeClearEnabled = boolValue
		case "MjForwardUrlEnabled":
			setting.MjForwardUrlEnabled = boolValue
		case "MjActionCheckSuccessEnabled":
			setting.MjActionCheckSuccessEnabled = boolValue
		case "CheckSensitiveEnabled":
			setting.CheckSensitiveEnabled = boolValue
		case "DemoSiteEnabled":
			operation_setting.DemoSiteEnabled = boolValue
		case "SelfUseModeEnabled":
			operation_setting.SelfUseModeEnabled = boolValue
		case "CheckSensitiveOnPromptEnabled":
			setting.CheckSensitiveOnPromptEnabled = boolValue
		case "ModelRequestRateLimitEnabled":
			setting.ModelRequestRateLimitEnabled = boolValue
		case "StopOnSensitiveEnabled":
			setting.StopOnSensitiveEnabled = boolValue
		case "SMTPSSLEnabled":
			common.SMTPSSLEnabled = boolValue
		case "SMTPStartTLSEnabled":
			common.SMTPStartTLSEnabled = boolValue
		case "SMTPInsecureSkipVerify":
			common.SMTPInsecureSkipVerify = boolValue
		case "SMTPForceAuthLogin":
			common.SMTPForceAuthLogin = boolValue
		case "WorkerAllowHttpImageRequestEnabled":
			system_setting.WorkerAllowHttpImageRequestEnabled = boolValue
		case "WorkerMeshyImageProxyEnabled":
			system_setting.WorkerMeshyImageProxyEnabled = boolValue
		case "DefaultUseAutoGroup":
			setting.DefaultUseAutoGroup = boolValue
		case "ExposeRatioEnabled":
			ratio_setting.SetExposeRatioEnabled(boolValue)
		}
	}
	if key == setting.TaskPluginDisabledFactoryKeysKey {
		jsplugin.DefaultRegistry.SetDisabledFactoryKeys(setting.ParseTaskPluginDisabledFactoryKeys(value))
	}
	switch key {
	case "EmailDomainWhitelist":
		common.EmailDomainWhitelist = strings.Split(value, ",")
	case "SMTPServer":
		common.SMTPServer = value
	case "SMTPPort":
		assignIntOption(&common.SMTPPort, "SMTPPort", value)
	case "RegisterDailyLimit":
		assignIntOption(&common.RegisterDailyLimit, "RegisterDailyLimit", value)
	case "SMTPAccount":
		common.SMTPAccount = value
	case "SMTPFrom":
		common.SMTPFrom = value
	case "SMTPToken":
		common.SMTPToken = value
	case "EmailVerificationTemplate":
		common.EmailVerificationTemplate = value
	case "UserBannedMessage":
		common.UserBannedMessage = value
	case "ServerAddress":
		system_setting.ServerAddress = value
	case "TaskPublicAddress":
		system_setting.TaskPublicAddress = value
	case "WorkerUrl":
		system_setting.WorkerUrl = value
	case "WorkerValidKey":
		system_setting.WorkerValidKey = value
	case "WorkerMeshyImageProxyBaseURL":
		system_setting.WorkerMeshyImageProxyBaseURL = value
	case "WorkerMeshyImageProxyAPIKey":
		system_setting.WorkerMeshyImageProxyAPIKey = value
	case "PayAddress":
		operation_setting.PayAddress = value
	case "Chats":
		err = setting.UpdateChatsByJsonString(value)
	case "AutoGroups":
		err = setting.UpdateAutoGroupsByJsonString(value)
	case "AutoGroupDescription":
		setting.AutoGroupDescription = value
	case "MaxTokenAutoGroups":
		err = setting.UpdateMaxTokenAutoGroups(value)
	case "SupportMessageLimit":
		assignIntOption(&common.SupportMessageLimit, "SupportMessageLimit", value)
	case "CustomCallbackAddress":
		operation_setting.CustomCallbackAddress = value
	case "EpayId":
		operation_setting.EpayId = value
	case "EpayKey":
		operation_setting.EpayKey = value
	case "EpayGateways":
		err = operation_setting.UpdateEpayGatewaysByJsonString(value)
	case "Price":
		assignFloatOption(&operation_setting.Price, "Price", value)
	case "USDExchangeRate":
		assignFloatOption(&operation_setting.USDExchangeRate, "USDExchangeRate", value)
	case "MinTopUp":
		assignIntOption(&operation_setting.MinTopUp, "MinTopUp", value)
	case "StripeApiSecret":
		setting.StripeApiSecret = value
	case "StripeWebhookSecret":
		setting.StripeWebhookSecret = value
	case "StripePriceId":
		setting.StripePriceId = value
	case "StripeUnitPrice":
		assignFloatOption(&setting.StripeUnitPrice, "StripeUnitPrice", value)
	case "StripeMinTopUp":
		assignIntOption(&setting.StripeMinTopUp, "StripeMinTopUp", value)
	case "StripePromotionCodesEnabled":
		setting.StripePromotionCodesEnabled = value == "true"
	case "CreemApiKey":
		setting.CreemApiKey = value
	case "CreemProducts":
		setting.CreemProducts = value
	case "CreemTestMode":
		setting.CreemTestMode = value == "true"
	case "CreemWebhookSecret":
		setting.CreemWebhookSecret = value
	case "WaffoEnabled":
		setting.WaffoEnabled = value == "true"
	case "WaffoApiKey":
		setting.WaffoApiKey = value
	case "WaffoPrivateKey":
		setting.WaffoPrivateKey = value
	case "WaffoPublicCert":
		setting.WaffoPublicCert = value
	case "WaffoSandboxPublicCert":
		setting.WaffoSandboxPublicCert = value
	case "WaffoSandboxApiKey":
		setting.WaffoSandboxApiKey = value
	case "WaffoSandboxPrivateKey":
		setting.WaffoSandboxPrivateKey = value
	case "WaffoSandbox":
		setting.WaffoSandbox = value == "true"
	case "WaffoMerchantId":
		setting.WaffoMerchantId = value
	case "WaffoNotifyUrl":
		setting.WaffoNotifyUrl = value
	case "WaffoReturnUrl":
		setting.WaffoReturnUrl = value
	case "WaffoSubscriptionReturnUrl":
		setting.WaffoSubscriptionReturnUrl = value
	case "WaffoCurrency":
		setting.WaffoCurrency = value
	case "WaffoUnitPrice":
		assignFloatOption(&setting.WaffoUnitPrice, "WaffoUnitPrice", value)
	case "WaffoMinTopUp":
		assignIntOption(&setting.WaffoMinTopUp, "WaffoMinTopUp", value)
	case "WaffoPancakeMerchantID":
		setting.WaffoPancakeMerchantID = value
	case "WaffoPancakePrivateKey":
		setting.WaffoPancakePrivateKey = value
	case "WaffoPancakeReturnURL":
		setting.WaffoPancakeReturnURL = value
	case "WaffoPancakeUseConfiguredProductPrice":
		setting.WaffoPancakeUseConfiguredProductPrice = value == "true"
	case "WaffoPancakeUSDToCurrencyRate":
		assignFloatOption(&setting.WaffoPancakeUSDToCurrencyRate, "WaffoPancakeUSDToCurrencyRate", value)
	case "WaffoPancakeStoreID":
		setting.WaffoPancakeStoreID = value
	case "WaffoPancakeProductID":
		setting.WaffoPancakeProductID = value
	case "WaffoPancakeUnitPrice":
		assignFloatOption(&setting.WaffoPancakeUnitPrice, "WaffoPancakeUnitPrice", value)
	case "WaffoPancakeMinTopUp":
		assignIntOption(&setting.WaffoPancakeMinTopUp, "WaffoPancakeMinTopUp", value)
	case "MoneroEnabled":
		setting.MoneroEnabled = value == "true"
	case "MoneroWalletRPCURL":
		setting.MoneroWalletRPCURL = value
	case "MoneroWalletRPCUsername":
		setting.MoneroWalletRPCUsername = value
	case "MoneroWalletRPCPassword":
		setting.MoneroWalletRPCPassword = value
	case "MoneroNetwork":
		setting.MoneroNetwork = value
	case "MoneroConfirmations":
		assignIntOption(&setting.MoneroConfirmations, "MoneroConfirmations", value)
	case "MoneroMaxSubaddresses":
		assignIntOption(&setting.MoneroMaxSubaddresses, "MoneroMaxSubaddresses", value)
	case "MoneroUSDToCurrencyRate":
		assignFloatOption(&setting.MoneroUSDToCurrencyRate, "MoneroUSDToCurrencyRate", value)
	case "NowPaymentsEnabled":
		setting.NowPaymentsEnabled = value == "true"
	case "NowPaymentsAPIKey":
		setting.NowPaymentsAPIKey = value
	case "NowPaymentsIPNSecret":
		setting.NowPaymentsIPNSecret = value
	case "NowPaymentsAPIBaseURL":
		setting.NowPaymentsAPIBaseURL = value
	case "NowPaymentsPayCurrencies":
		setting.NowPaymentsPayCurrencies = value
	case "NowPaymentsMinTopUp":
		assignIntOption(&setting.NowPaymentsMinTopUp, "NowPaymentsMinTopUp", value)
	case "NowPaymentsUSDToCurrencyRate":
		assignFloatOption(&setting.NowPaymentsUSDToCurrencyRate, "NowPaymentsUSDToCurrencyRate", value)
	case "NowPaymentsPaymentExpirationMins":
		assignIntOption(&setting.NowPaymentsPaymentExpirationMins, "NowPaymentsPaymentExpirationMins", value)
	case "TopupGroupRatio":
		err = common.UpdateTopupGroupRatioByJSONString(value)
	case "GitHubClientId":
		common.GitHubClientId = value
	case "GitHubClientSecret":
		common.GitHubClientSecret = value
	case "GitHubAPIToken":
		common.GitHubAPIToken = value
	case "LinuxDOClientId":
		common.LinuxDOClientId = value
	case "LinuxDOClientSecret":
		common.LinuxDOClientSecret = value
	case "LinuxDOMinimumTrustLevel":
		assignIntOption(&common.LinuxDOMinimumTrustLevel, "LinuxDOMinimumTrustLevel", value)
	case "Footer":
		common.Footer = value
	case "SystemName":
		common.SystemName = value
	case "Logo":
		common.Logo = value
	case "WeChatServerAddress":
		common.WeChatServerAddress = value
	case "WeChatServerToken":
		common.WeChatServerToken = value
	case "WeChatAccountQRCodeImageURL":
		common.WeChatAccountQRCodeImageURL = value
	case "TelegramBotToken":
		common.TelegramBotToken = value
	case "TelegramBotName":
		common.TelegramBotName = value
	case "TurnstileSiteKey":
		common.TurnstileSiteKey = value
	case "TurnstileSecretKey":
		common.TurnstileSecretKey = value
	case "HCaptchaSiteKey":
		common.HCaptchaSiteKey = value
	case "HCaptchaSecretKey":
		common.HCaptchaSecretKey = value
	case "CapServerURL":
		common.CapServerURL = strings.TrimRight(strings.TrimSpace(value), "/")
	case "CapAdminAPIKey":
		common.CapAdminAPIKey = value
	case "CapSiteKey":
		common.CapSiteKey = value
	case "CapSecretKey":
		common.CapSecretKey = value
	case "CapCheckinSiteKey":
		common.CapCheckinSiteKey = value
	case "CapCheckinSecretKey":
		common.CapCheckinSecretKey = value
	case "CaptchaType":
		common.CaptchaType = value
	case "LoginCaptchaDifficulty":
		if v, err := strconv.Atoi(value); err == nil {
			common.LoginCaptchaDifficulty = v
		}
	case "CheckinCaptchaDifficulty":
		if v, err := strconv.Atoi(value); err == nil {
			common.CheckinCaptchaDifficulty = v
		}
	case "PhantomServiceURL":
		common.PhantomServiceURL = value
	case "PaymentAnnouncement":
		common.PaymentAnnouncement = value
	case "NoticePopupMode":
		switch value {
		case "home", "dashboard", "both":
			common.NoticePopupMode = value
		default:
			return errors.New("invalid NoticePopupMode")
		}
	case "NoticeHeaderButtonMode":
		switch value {
		case "popover", "dialog":
			common.NoticeHeaderButtonMode = value
		default:
			return errors.New("invalid NoticeHeaderButtonMode")
		}
	case "CustomTabs":
		common.CustomTabs = value
	case "StatusCheckGroups":
		common.StatusCheckGroups = value
	case "StatusCheckCacheExcludedModels":
		common.StatusCheckCacheExcludedModels = value
	case "StatusCheckAnnouncement":
		common.StatusCheckAnnouncement = value
	case "StatusCheckFlexibleMode":
		common.StatusCheckFlexibleMode = value
	case "PlaygroundSettings":
		err = playground_setting.UpdateByJSONString(value)
	case "QuotaForNewUser":
		applyQuotaOption(&common.QuotaForNewUser, value)
	case "QuotaForInviter":
		applyQuotaOption(&common.QuotaForInviter, value)
	case "QuotaForInvitee":
		applyQuotaOption(&common.QuotaForInvitee, value)
	case "QuotaRemindEnabled":
		common.QuotaRemindEnabled = value == "true"
	case "QuotaRemindThreshold":
		assignIntOption(&common.QuotaRemindThreshold, "QuotaRemindThreshold", value)
	case "PreConsumedQuota":
		assignIntOption(&common.PreConsumedQuota, "PreConsumedQuota", value)
	case "ModelRequestRateLimitCount":
		assignIntOption(&setting.ModelRequestRateLimitCount, "ModelRequestRateLimitCount", value)
	case "ModelRequestRateLimitDurationMinutes":
		assignIntOption(&setting.ModelRequestRateLimitDurationMinutes, "ModelRequestRateLimitDurationMinutes", value)
	case "ModelRequestRateLimitSuccessCount":
		assignIntOption(&setting.ModelRequestRateLimitSuccessCount, "ModelRequestRateLimitSuccessCount", value)
	case "ModelRequestRateLimitGroup":
		err = setting.UpdateModelRequestRateLimitGroupByJSONString(value)
	case "RetryTimes":
		assignIntOption(&common.RetryTimes, "RetryTimes", value)
	case "DataExportInterval":
		assignIntOption(&common.DataExportInterval, "DataExportInterval", value)
	case "DataExportDefaultTime":
		common.DataExportDefaultTime = value
	case "ModelRatio":
		err = ratio_setting.UpdateModelRatioByJSONString(value)
	case "GroupRatio":
		err = ratio_setting.UpdateGroupRatioByJSONString(value)
	case "GroupGroupRatio":
		err = ratio_setting.UpdateGroupGroupRatioByJSONString(value)
	case "GroupDefaultModel":
		err = ratio_setting.UpdateGroupDefaultModelByJSONString(value)
	case "GroupRetryTimes":
		err = ratio_setting.UpdateGroupRetryTimesByJSONString(value)
	case "UserUsableGroups":
		err = setting.UpdateUserUsableGroupsByJSONString(value)
	case "CompletionRatio":
		err = ratio_setting.UpdateCompletionRatioByJSONString(value)
	case "ModelPrice":
		err = ratio_setting.UpdateModelPriceByJSONString(value)
	case "CacheRatio":
		err = ratio_setting.UpdateCacheRatioByJSONString(value)
	case "CreateCacheRatio":
		err = ratio_setting.UpdateCreateCacheRatioByJSONString(value)
	case "ImageRatio":
		err = ratio_setting.UpdateImageRatioByJSONString(value)
	case "AudioRatio":
		err = ratio_setting.UpdateAudioRatioByJSONString(value)
	case "AudioCompletionRatio":
		err = ratio_setting.UpdateAudioCompletionRatioByJSONString(value)
	case "TopUpLink":
		common.TopUpLink = value
	//case "ChatLink":
	//	common.ChatLink = value
	//case "ChatLink2":
	//	common.ChatLink2 = value
	case "ChannelDisableThreshold":
		assignFloatOption(&common.ChannelDisableThreshold, "ChannelDisableThreshold", value)
	case "QuotaPerUnit":
		assignFloatOption(&common.QuotaPerUnit, "QuotaPerUnit", value)
	case "SensitiveWords":
		setting.SensitiveWordsFromString(value)
	case "AutomaticDisableKeywords":
		operation_setting.AutomaticDisableKeywordsFromString(value)
	case "AutomaticDisableStatusCodes":
		err = operation_setting.AutomaticDisableStatusCodesFromString(value)
	case "AutomaticRetryStatusCodes":
		err = operation_setting.AutomaticRetryStatusCodesFromString(value)
	case "StreamCacheQueueLength":
		assignIntOption(&setting.StreamCacheQueueLength, "StreamCacheQueueLength", value)
	case "PayMethods":
		err = operation_setting.UpdatePayMethodsByJsonString(value)
	case "WaffoPayMethods":
		// WaffoPayMethods is read directly from OptionMap via setting.GetWaffoPayMethods().
		// The value is already stored in OptionMap at the top of this function (line: common.OptionMap[key] = value).
		// No additional in-memory variable to update.
	}
	return err
}

// handleConfigUpdate 处理分层配置更新，返回是否已处理
func handleConfigUpdate(key, value string) bool {
	if key == operation_setting.ToolPriceOptionKey {
		operation_setting.LoadToolPricesFromJSONString(value)
		return true
	}

	parts := strings.SplitN(key, ".", 2)
	if len(parts) != 2 {
		return false // 不是分层配置
	}

	configName := parts[0]
	configKey := parts[1]

	// 获取配置对象
	cfg := config.GlobalConfig.Get(configName)
	if cfg == nil {
		return false // 未注册的配置
	}

	// 更新配置
	configMap := map[string]string{
		configKey: value,
	}
	config.UpdateConfigFromMap(cfg, configMap)

	// 特定配置的后处理
	if configName == "performance_setting" {
		performance_setting.UpdateAndSync()
	} else if configName == "billing_setting" {
		InvalidatePricingCache()
		ratio_setting.InvalidateExposedDataCache()
	}

	return true // 已处理
}
