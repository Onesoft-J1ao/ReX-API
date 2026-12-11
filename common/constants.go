package common

import (
	"crypto/tls"
	//"os"
	//"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
)

var StartTime = time.Now().Unix() // unit: second

// RegisterDailyLimit caps how many accounts may be created in one local day.
// It bounds signup abuse rather than traffic, so it counts every account created
// that day (including ones later removed) and zero means unlimited. It is
// separate from RegisterRateLimit, which is a short-window burst limiter.
var RegisterDailyLimit = 60
var Version = "v0.0.0" // this hard coding will be replaced automatically when building, no need to manually change
var SystemName = "ReX API"
var Footer = ""

// UserBannedMessage is optional administrator-controlled HTML shown when a
// disabled account attempts to sign in. An empty value uses the translated
// default message.
var UserBannedMessage = ""
var Logo = ""
var TopUpLink = ""

// var ChatLink = ""
// var ChatLink2 = ""
var QuotaPerUnit = 500 * 1000.0 // $0.002 / 1K tokens

// FreeModelPriceThresholdUSD is the smallest billable public model price.
// Input/output prices use USD per million tokens; fixed prices use USD per request.
const FreeModelPriceThresholdUSD = 0.000002

// 保留旧变量以兼容历史逻辑，实际展示由 general_setting.quota_display_type 控制
var DisplayInCurrencyEnabled = true
var DisplayTokenStatEnabled = true
var DrawingEnabled = true
var TaskEnabled = true
var DataExportEnabled = true
var DataExportInterval = 5         // unit: minute
var DataExportDefaultTime = "hour" // unit: minute
var DefaultCollapseSidebar = false // default value of collapse sidebar

// Any options with "Secret", "Token" in its key won't be return by GetOptions
const SensitiveOptionPlaceholder = "***"

var SessionSecret = uuid.New().String()
var CryptoSecret = uuid.New().String()
var SessionCookieSecure = false
var SessionCookieTrustedURLs []string

const (
	DefaultUserSessionActiveLimit           = 50
	DefaultUserSessionIssuanceLimit         = 100
	DefaultUserSessionIssuanceWindowSeconds = 24 * 60 * 60
	DefaultUserSessionRevokedRetentionDays  = 7
	DefaultUserSessionHourlyAlertThreshold  = 5000
)

var (
	UserSessionActiveLimit           = DefaultUserSessionActiveLimit
	UserSessionIssuanceLimit         = DefaultUserSessionIssuanceLimit
	UserSessionIssuanceWindowSeconds = int64(DefaultUserSessionIssuanceWindowSeconds)
	UserSessionRevokedRetentionDays  = DefaultUserSessionRevokedRetentionDays
	UserSessionHourlyAlertThreshold  = DefaultUserSessionHourlyAlertThreshold
)

var OptionMap map[string]string
var OptionMapRWMutex sync.RWMutex

var ItemsPerPage = 10
var MaxRecentItems = 1000

var PasswordLoginEnabled = true
var PasswordLoginEncryptionEnabled = false
var PasswordRegisterEnabled = true
var EmailVerificationEnabled = false
var GitHubOAuthEnabled = false
var LinuxDOOAuthEnabled = false
var WeChatAuthEnabled = false
var TelegramOAuthEnabled = false
var TurnstileCheckEnabled = false
var PhantomCheckEnabled = false
var RegisterEnabled = true

var EmailDomainRestrictionEnabled = false // 是否启用邮箱域名限制
var EmailAliasRestrictionEnabled = false  // 是否启用邮箱别名限制
var EmailDomainWhitelist = []string{
	"gmail.com",
	"163.com",
	"126.com",
	"qq.com",
	"outlook.com",
	"hotmail.com",
	"icloud.com",
	"yahoo.com",
	"foxmail.com",
}
var EmailLoginAuthServerList = []string{
	"smtp.sendcloud.net",
	"smtp.azurecomm.net",
}

var DebugEnabled bool
var MemoryCacheEnabled bool

var LogConsumeEnabled = true

var TLSInsecureSkipVerify bool
var InsecureTLSConfig = &tls.Config{InsecureSkipVerify: true}

var SMTPServer = ""
var SMTPPort = 587
var SMTPSSLEnabled = false
var SMTPStartTLSEnabled = false
var SMTPInsecureSkipVerify = false
var SMTPForceAuthLogin = false
var SMTPAccount = ""
var SMTPFrom = ""
var SMTPToken = ""
var EmailVerificationTemplate = DefaultEmailVerificationTemplate

var GitHubClientId = ""
var GitHubClientSecret = ""
var GitHubAPIToken = ""
var LinuxDOClientId = ""
var LinuxDOClientSecret = ""
var LinuxDOMinimumTrustLevel = 0

var WeChatServerAddress = ""
var WeChatServerToken = ""
var WeChatAccountQRCodeImageURL = ""

var TurnstileSiteKey = ""
var TurnstileSecretKey = ""

var HCaptchaEnabled = false
var HCaptchaSiteKey = ""
var HCaptchaSecretKey = ""

// Fork additions - Cap CAPTCHA (PoW) and unified captcha settings.
var CapEnabled = false
var CapServerURL = ""
var CapAdminAPIKey = ""
var CapSiteKey = ""
var CapSecretKey = ""
var CapCheckinSiteKey = ""
var CapCheckinSecretKey = ""
var ForceCheckinCaptcha = false
var ForceRedemptionCaptcha = false

// ForceRecordIpLog makes every consume and error log record the caller IP even
// when the owning user left their own record_ip_log privacy toggle off. It
// exists for abuse investigation of shared or leaked API keys. Off by default
// because it overrides a user-visible privacy setting, and root-only so a
// regular admin cannot turn it on.
var ForceRecordIpLog = false

// CaptchaType selects the active captcha provider: "turnstile", "hcaptcha", or "cap".
var CaptchaType = "turnstile"

// Difficulty values are synchronized to the corresponding Cap Standalone keys.
var LoginCaptchaDifficulty = 4

var CheckinCaptchaDifficulty = 4
var PhantomServiceURL = ""

// PaymentAnnouncement is optional markdown text shown on the topup page below payment methods
var PaymentAnnouncement = ""

// CustomTabs stores a JSON array of admin-defined sidebar tab entries
var CustomTabs = "[]"

// StatusCheckGroups stores the group names shown by the status page. An empty
// JSON array shows every active group; flexible probes require explicit groups.
var StatusCheckGroups = "[]"

// StatusCheckCacheExcludedModels stores model names that should not contribute
// to the status page's cache hit rate.
var StatusCheckCacheExcludedModels = "[]"

// StatusCheckAnnouncement is optional markdown text shown above the status
// page's group metrics.
var StatusCheckAnnouncement = ""

// StatusCheckFlexibleMode controls low-frequency active probes for explicitly
// configured status-check groups. Each group remains disabled until it gets an
// enabled entry in this map.
var StatusCheckFlexibleMode = `{"groups":{}}`

// NoticePopupEnabled shows the system notice in the configured placement.
var NoticePopupEnabled = false

// NoticePopupMode controls where the system notice popup appears: home,
// dashboard, or both.
var NoticePopupMode = "home"

// NoticePopupOnDashboardEnabled is retained for compatibility with older
// installations that used a separate dashboard switch.
var NoticePopupOnDashboardEnabled = false

// NoticeHeaderButtonMode controls whether the top-bar notice button opens a
// popover or a dialog.
var NoticeHeaderButtonMode = "popover"

var TelegramBotToken = ""
var TelegramBotName = ""

var QuotaForNewUser = 0
var QuotaForInviter = 0
var QuotaForInvitee = 0
var ChannelDisableThreshold = 5.0
var AutomaticDisableChannelEnabled = false
var AutomaticEnableChannelEnabled = false
var ChannelAutoStatusEmailEnabled = true
var QuotaRemindEnabled = true
var QuotaRemindThreshold = 1000

// PreConsumedQuota is retained for old option clients; token reservations now
// use quota_setting.pre_consume_multiplier and the estimated input cost.
var PreConsumedQuota = 500

// SupportEnabled controls access to the in-console support inbox.
var SupportEnabled = true

// SupportMessageLimit caps retained messages in each user's support thread.
// It is configurable through the SupportMessageLimit system option.
var SupportMessageLimit = 100

var RetryTimes = 0

//var RootUserEmail = ""

var IsMasterNode bool

const (
	NodeNameSourceManual   = "manual"
	NodeNameSourceHostname = "hostname"
)

// NodeName 节点名称，优先从 NODE_NAME 环境变量读取，未配置时回退主机名。
// 用于审计日志和后台任务中标识节点身份；多实例部署时建议显式配置稳定 NODE_NAME。
var NodeName = ""

// NodeNameSource records how NodeName was chosen so future instance-management
// reporting can distinguish operator-configured names from automatic fallback.
var NodeNameSource = NodeNameSourceHostname

var NodeNameManuallyConfigured bool

var requestInterval int
var RequestInterval time.Duration

var SyncFrequency int // unit is second

var BatchUpdateEnabled = false
var BatchUpdateInterval int

var RelayTimeout int // unit is second

var RelayIdleConnTimeout int // unit is second

// RelayResponseHeaderTimeout limits how long the relay transport waits for the
// upstream response headers after the request has been fully written.
// 0 disables it (previous behaviour: wait forever).
//
// Note this is NOT the same as RelayTimeout (http.Client.Timeout), which covers
// the whole response read and therefore breaks legitimate long streaming calls.
// ResponseHeaderTimeout only bounds the wait for the response headers; once the
// headers arrive, streaming is unaffected.
//
// The default is 120s, not the 1800s this once used. A 30-minute bound meant a
// single upstream that accepted the TCP connection and then never answered held
// its handler goroutine -- and the accepted client socket -- for half an hour.
// A hundred such requests were enough to fill the accept backlog and make the
// site unreachable while the process still reported healthy. 120s still leaves
// room for a slow non-streaming generation to produce its headers, and it is
// longer than RelayStreamFirstByteTimeout so the streaming bound always fires
// first for streaming calls.
var RelayResponseHeaderTimeout int // unit is second
var RelayMaxIdleConns int
var RelayMaxIdleConnsPerHost int

// RelayStreamFirstByteTimeout bounds how long a *streaming* relay request waits
// for the first byte of the upstream response headers. 0 disables it.
//
// This is the lever that keeps Cloudflare's 524 out of the picture. A streaming
// upstream that accepts the connection and then never answers (or answers after
// minutes) leaves the origin with nothing to send, so Cloudflare sees an
// unresponsive origin and returns 524 at ~100s. The origin cannot distinguish
// that from a slow-but-healthy upstream, so it must bound the wait itself and
// fail below 100s, with a real status code the client can retry on.
//
// It only applies to streaming requests: any upstream that streams sends the
// response headers before the first chunk, so this cannot truncate a stream or
// a long generation. It is deliberately NOT applied to non-streaming requests,
// where "time to first byte" is the whole generation time and a bound would cut
// legitimate long calls. Unlike RelayTimeout it never applies to the response
// body, so an established SSE stream runs to completion.
var RelayStreamFirstByteTimeout int // unit is second

// LogQueueSize is the capacity of the asynchronous log write queue. It is a
// backpressure buffer, not a lossy one: a full queue blocks the producing
// request until the writer catches up.
var LogQueueSize int

var GeminiSafetySetting string

// https://docs.cohere.com/docs/safety-modes Type; NONE/CONTEXTUAL/STRICT
var CohereSafetySetting string

const (
	RequestIdKey         = "X-Oneapi-Request-Id"
	UpstreamRequestIdKey = "X-Upstream-Request-Id"
)

const (
	RoleGuestUser  = 0
	RoleCommonUser = 1
	RoleAdminUser  = 10
	RoleRootUser   = 100
)

func IsValidateRole(role int) bool {
	return role == RoleGuestUser || role == RoleCommonUser || role == RoleAdminUser || role == RoleRootUser
}

var (
	FileUploadPermission    = RoleGuestUser
	FileDownloadPermission  = RoleGuestUser
	ImageUploadPermission   = RoleGuestUser
	ImageDownloadPermission = RoleGuestUser
)

// All duration's unit is seconds
// Shouldn't larger then RateLimitKeyExpirationDuration
var (
	GlobalApiRateLimitEnable   bool
	GlobalApiRateLimitNum      int
	GlobalApiRateLimitDuration int64

	GlobalWebRateLimitEnable   bool
	GlobalWebRateLimitNum      int
	GlobalWebRateLimitDuration int64

	CriticalRateLimitEnable   bool
	CriticalRateLimitNum            = 20
	CriticalRateLimitDuration int64 = 20 * 60

	// Authentication endpoints use dedicated buckets so normal sign-in and
	// registration traffic cannot be exhausted by other critical operations.
	LoginRateLimitNum               = 30
	LoginRateLimitDuration    int64 = 10 * 60
	RegisterRateLimitNum            = 20
	RegisterRateLimitDuration int64 = 10 * 60
	// OAuth state and callback requests use a more permissive dedicated bucket
	// because a single login flow can legitimately make several redirects.
	OAuthRateLimitNum            = 60
	OAuthRateLimitDuration int64 = 10 * 60
	// Redemption requests use a separate per-user bucket so normal critical
	// operations cannot make valid codes fail due to a shared limit.
	RedemptionRateLimitNum            = 60
	RedemptionRateLimitDuration int64 = 20 * 60

	UploadRateLimitNum            = 10
	UploadRateLimitDuration int64 = 60

	DownloadRateLimitNum            = 10
	DownloadRateLimitDuration int64 = 60

	// Anime metadata is proxied to a third-party API on the viewer's behalf, so
	// the limit protects that API's quota rather than this instance.
	//
	// A viewer browsing sources legitimately spends one request per source: the
	// page lists 18 website sources and a full sweep is 19 requests, so a limit
	// of 30 locked the page out on the first reload. 120 leaves room for two
	// sweeps plus the surrounding calendar, subject and episode calls while
	// still bounding abuse. The source catalog itself is not counted, because it
	// reads an embedded file and reaches no upstream.
	BangumiRateLimitNum            = 120
	BangumiRateLimitDuration int64 = 60

	// Anime video is streamed rather than fetched once: a player issues a range
	// request for each seek and a few more while it buffers, so the metadata
	// limit would cut a viewer off mid-episode. This bounds abuse without
	// interfering with ordinary playback, which spends this instance's bandwidth
	// and disk instead of a third party's quota.
	BangumiStreamRateLimitNum            = 240
	BangumiStreamRateLimitDuration int64 = 60

	// Per-user search rate limit (applies after authentication, keyed by user ID)
	SearchRateLimitEnable         = true
	SearchRateLimitNum            = 10
	SearchRateLimitDuration int64 = 60
)

// BangumiProxyURL routes the anime upstreams through a proxy.
//
// bgm.tv, dandanplay and Mikan are unreachable from some networks while the
// rest of what this instance fetches is not, so these fetches take a proxy of
// their own rather than the process-wide HTTP_PROXY: a process-wide one would
// also drag the cover-image proxy and the download feature through it. Empty
// means direct.
var BangumiProxyURL = GetEnvOrDefaultString("BANGUMI_PROXY_URL", "")

var RateLimitKeyExpirationDuration = 20 * time.Minute

const (
	UserStatusEnabled  = 1 // don't use 0, 0 is the default value!
	UserStatusDisabled = 2 // also don't use 0
)

const (
	TokenStatusEnabled   = 1 // don't use 0, 0 is the default value!
	TokenStatusDisabled  = 2 // also don't use 0
	TokenStatusExpired   = 3
	TokenStatusExhausted = 4
)

const (
	RedemptionCodeStatusEnabled  = 1 // don't use 0, 0 is the default value!
	RedemptionCodeStatusDisabled = 2 // also don't use 0
	RedemptionCodeStatusUsed     = 3 // also don't use 0
)

const (
	ChannelStatusUnknown          = 0
	ChannelStatusEnabled          = 1 // don't use 0, 0 is the default value!
	ChannelStatusManuallyDisabled = 2 // also don't use 0
	ChannelStatusAutoDisabled     = 3
)

const (
	TopUpStatusPending = "pending"
	TopUpStatusSuccess = "success"
	TopUpStatusFailed  = "failed"
	TopUpStatusExpired = "expired"
)
