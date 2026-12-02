package config

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/apolloconfig/agollo/v5"
	apolloConfig "github.com/apolloconfig/agollo/v5/env/config"
	"github.com/spf13/viper"
)

type Config struct {
	Push           PushConfig           `mapstructure:"push"`
	ConfigSource   string               `mapstructure:"config_source"`
	App            AppConfig            `mapstructure:"app"`
	Log            LogConfig            `mapstructure:"log"`
	Database       DatabaseConfig       `mapstructure:"database"`
	JWT            JWTConfig            `mapstructure:"jwt"`
	OTel           OTelConfig           `mapstructure:"otel"`
	Storage        StorageConfig        `mapstructure:"storage"`
	External       ExternalConfig       `mapstructure:"external"`
	AppAuth        AppAuthConfig        `mapstructure:"app_auth"`
	Wechat         WechatConfig         `mapstructure:"wechat"`
	Redis          RedisConfig          `mapstructure:"redis"`
	SMS            SMSConfig            `mapstructure:"sms"`
	Feishu         FeishuConfig         `mapstructure:"feishu"`
	FeedbackBot    FeedbackBotConfig    `mapstructure:"feedback_bot"`
	WechatPay      WechatPayConfig      `mapstructure:"wechat_pay"`
	Worker         WorkerConfig         `mapstructure:"worker"`
	TaskQueue      TaskQueueConfig      `mapstructure:"task_queue"`
	AIUsagePricing AIUsagePricingConfig `mapstructure:"ai_usage_pricing"`
	Apollo         ApolloConfig         `mapstructure:"apollo"`
	CanteenCapture CanteenCaptureConfig `mapstructure:"canteen_capture"`
	ResearchWeight ResearchWeightConfig `mapstructure:"research_weight"`
	Promoter       PromoterConfig       `mapstructure:"promoter"`
	WechatTransfer WechatTransferConfig `mapstructure:"wechat_transfer"`
}

type PushConfig struct {
	Enabled         bool            `mapstructure:"enabled"`
	ExpoProjectID   string          `mapstructure:"expo_project_id"`
	ExpoAccessToken string          `mapstructure:"expo_access_token"`
	Honor           HonorPushConfig `mapstructure:"honor"`
}

type HonorPushConfig struct {
	Enabled      bool   `mapstructure:"enabled"`
	AppID        string `mapstructure:"app_id"`
	ClientID     string `mapstructure:"client_id"`
	ClientSecret string `mapstructure:"client_secret"`
}

func (c HonorPushConfig) Ready() bool {
	appID := strings.TrimSpace(c.AppID)
	if !c.Enabled || len(appID) == 0 || len(appID) > 64 || strings.TrimSpace(c.ClientID) == "" || strings.TrimSpace(c.ClientSecret) == "" {
		return false
	}
	for _, r := range appID {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

type AppConfig struct {
	DietDecisionVersion string `mapstructure:"diet_decision_version"`
	Name                string `mapstructure:"name"`
	Env                 string `mapstructure:"env"`
	Host                string `mapstructure:"host"`
	Port                int    `mapstructure:"port"`
	AdminBaseURL        string `mapstructure:"admin_base_url"`
	AllowDebugRegister  bool   `mapstructure:"allow_debug_register"`
}

type LogConfig struct {
	Level    string `mapstructure:"level"`
	Format   string `mapstructure:"format"`
	Output   string `mapstructure:"output"`
	FilePath string `mapstructure:"file_path"`
}

type DatabaseConfig struct {
	Driver   string `mapstructure:"driver"`
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Name     string `mapstructure:"name"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	SSLMode  string `mapstructure:"sslmode"`
	Schema   string `mapstructure:"schema"`
}

type JWTConfig struct {
	Secret                 string `mapstructure:"secret"`
	AccessTokenTTLSeconds  int64  `mapstructure:"access_token_ttl_seconds"`
	RefreshTokenTTLSeconds int64  `mapstructure:"refresh_token_ttl_seconds"`
}

type OTelConfig struct {
	Enabled                     bool    `mapstructure:"enabled"`
	TracesEnabled               bool    `mapstructure:"traces_enabled"`
	MetricsEnabled              bool    `mapstructure:"metrics_enabled"`
	CollectorEndpoint           string  `mapstructure:"collector_endpoint"`
	Insecure                    bool    `mapstructure:"insecure"`
	MetricExportIntervalSeconds float64 `mapstructure:"metric_export_interval_seconds"`
}

type StorageConfig struct {
	COSRegion               string `mapstructure:"cos_region"`
	COSSecretID             string `mapstructure:"cos_secret_id"`
	COSSecretKey            string `mapstructure:"cos_secret_key"`
	COSFoodImagesBucket     string `mapstructure:"food_images_bucket"`
	COSHealthReportsBucket  string `mapstructure:"health_reports_bucket"`
	COSUserAvatarsBucket    string `mapstructure:"user_avatars_bucket"`
	COSIconBucket           string `mapstructure:"icon_bucket"`
	CDNFoodImagesBaseURL    string `mapstructure:"food_images_cdn_base_url"`
	CDNUserAvatarsBaseURL   string `mapstructure:"user_avatars_cdn_base_url"`
	CDNHealthReportsBaseURL string `mapstructure:"health_reports_cdn_base_url"`
	CDNIconBaseURL          string `mapstructure:"icon_cdn_base_url"`
}

type ExternalConfig struct {
	AppID                         string              `mapstructure:"appid"`
	Secret                        string              `mapstructure:"secret"`
	SupabaseURL                   string              `mapstructure:"supabase_url"`
	SupabaseKey                   string              `mapstructure:"supabase_service_role_key"`
	TiandituTK                    string              `mapstructure:"tianditu_tk"`
	OfoxAIAPIKey                  string              `mapstructure:"ofoxai_api_key"`
	OfoxAIBaseURL                 string              `mapstructure:"ofoxai_base_url"`
	Gemini35APIKey                string              `mapstructure:"gemini35_api_key"`
	Gemini35BaseURL               string              `mapstructure:"gemini35_base_url"`
	Gemini35Model                 string              `mapstructure:"gemini35_model"`
	OpenLuxAPIKey                 string              `mapstructure:"openlux_api_key"`
	OpenLuxBaseURL                string              `mapstructure:"openlux_base_url"`
	OpenLuxOrdinaryGeminiPercent  int                 `mapstructure:"openlux_ordinary_gemini_traffic_percent"`
	OpenLuxPrecisionGeminiPercent int                 `mapstructure:"openlux_precision_gemini_traffic_percent"`
	A6APIKey                      string              `mapstructure:"a6_api_key"`
	A6BaseURL                     string              `mapstructure:"a6_base_url"`
	WanjieRelayEnabled            bool                `mapstructure:"wanjie_relay_enabled"`
	VisionRouting                 VisionRoutingConfig `mapstructure:"vision_routing"`
	LLMProvider                   string              `mapstructure:"llm_provider"`
	DeepSeekAPIKey                string              `mapstructure:"deepseek_api_key"`
	DeepSeekBaseURL               string              `mapstructure:"deepseek_base_url"`
	PixelAvatarAPIKey             string              `mapstructure:"pixel_avatar_api_key"`
	PixelAvatarBaseURL            string              `mapstructure:"pixel_avatar_base_url"`
	PixelAvatarModel              string              `mapstructure:"pixel_avatar_model"`
	DoubaoAPIKey                  string              `mapstructure:"doubao_api_key"`
	DoubaoWebSearchAPIKey         string              `mapstructure:"doubao_web_search_api_key"`
	DoubaoBaseURL                 string              `mapstructure:"doubao_base_url"`
	DashScopeAPIKey               string              `mapstructure:"dashscope_api_key"`
	DashScopeBaseURL              string              `mapstructure:"dashscope_base_url"`
	Qwen38OrdinaryTrafficPercent  int                 `mapstructure:"qwen38_ordinary_traffic_percent"`
	Qwen38PrecisionTrafficPercent int                 `mapstructure:"qwen38_precision_traffic_percent"`
	NutritionEmbeddingEnabled     bool                `mapstructure:"nutrition_embedding_enabled"`
	NutritionEmbeddingAPIKey      string              `mapstructure:"nutrition_embedding_api_key"`
	NutritionEmbeddingBaseURL     string              `mapstructure:"nutrition_embedding_base_url"`
	NutritionEmbeddingModel       string              `mapstructure:"nutrition_embedding_model"`
	NutritionEmbeddingDimensions  int                 `mapstructure:"nutrition_embedding_dimensions"`

	// DeepSeekOfficial* is an account on DeepSeek's own platform (api.deepseek.com), separate
	// from DeepSeekAPIKey, which other features reach through a gateway. Only the pet chat
	// uses it: deepseek-flash with server-side safety checks needs the official API.
	DeepSeekOfficialAPIKey  string `mapstructure:"deepseek_official_api_key"`
	DeepSeekOfficialBaseURL string `mapstructure:"deepseek_official_base_url"`
	// PetChatLLMProvider picks the pet chat model: "" or "deepseek" uses DeepSeek when the
	// official key is set, "qwen" keeps the chat on Qwen.
	PetChatLLMProvider string `mapstructure:"pet_chat_llm_provider"`
}

// VisionRoutingConfig controls channel scheduling. Only OrdinaryImageModel
// changes a product model: the Gemini model ordinary photos use on the relay
// channels.
type VisionRoutingConfig struct {
	BalancedRoutingEnabled bool     `mapstructure:"balanced_routing_enabled"`
	ResponseWaitSeconds    int      `mapstructure:"response_wait_seconds"`
	A6ShadowPercent        int      `mapstructure:"a6_shadow_percent"`
	ShadowMaxConcurrent    int      `mapstructure:"shadow_max_concurrent"`
	ShadowTimeoutSeconds   int      `mapstructure:"shadow_timeout_seconds"`
	CostRoutingEnabled     bool     `mapstructure:"cost_routing_enabled"`
	A6ApprovedModels       []string `mapstructure:"a6_approved_models"`
	A6IndependentUpstream  bool     `mapstructure:"a6_independent_upstream"`
	HedgeMinSeconds        int      `mapstructure:"hedge_min_seconds"`
	HedgeMaxSeconds        int      `mapstructure:"hedge_max_seconds"`
	ThirdHedgeSeconds      int      `mapstructure:"third_hedge_seconds"`
	OverallTimeoutSeconds  int      `mapstructure:"overall_timeout_seconds"`
	CircuitFailures        int      `mapstructure:"circuit_failures"`
	CircuitCooldownSeconds int      `mapstructure:"circuit_cooldown_seconds"`
	UncertainReviewEnabled bool     `mapstructure:"uncertain_review_enabled"`
	OrdinaryImageModel     string   `mapstructure:"ordinary_image_model"`
	// OrdinaryHedgeSeconds fixes how long an ordinary photo waits for the lead
	// channel before a second channel starts; 0 keeps the adaptive delay. At
	// response_wait_seconds or more the second channel runs only on failure.
	OrdinaryHedgeSeconds int `mapstructure:"ordinary_hedge_seconds"`
	// PrecisionFlow routes single and dual-angle precision photos: "legacy"
	// keeps the split plan/estimate/aggregate pipeline, "ordinary" runs the
	// one-call ordinary flow led by PrecisionOrdinaryModel on A6 with the
	// ordinary channels behind it. Video and split-item precision stay legacy.
	PrecisionFlow                 string `mapstructure:"precision_flow"`
	PrecisionOrdinaryModel        string `mapstructure:"precision_ordinary_model"`
	PrecisionOrdinaryHedgeSeconds int    `mapstructure:"precision_ordinary_hedge_seconds"`
	// LastResortSilenceSeconds is how long the newest channel of an ordinary
	// photo may stay silent before Wanjie starts beside it; 0 uses the built-in
	// 25 s, and response_wait_seconds or more turns it off (Wanjie only after
	// every other channel has finished).
	LastResortSilenceSeconds int `mapstructure:"last_resort_silence_seconds"`
	// OrdinaryChannelOrder ranks the cheaper relays for ordinary photos and
	// text, e.g. "a6,openlux" (default) or "openlux,a6". Wanjie stays the last
	// resort either way, and a channel that fails or turns slow moves back.
	OrdinaryChannelOrder string `mapstructure:"ordinary_channel_order"`
	// OrdinaryBackupModel is tried on the same relays after the ordinary model,
	// so one model going down does not fail the photo. Empty means
	// gemini-3.5-flash; "off" disables it.
	OrdinaryBackupModel string `mapstructure:"ordinary_backup_model"`
}

type AppAuthConfig struct {
	WechatAppID               string `mapstructure:"wechat_app_id"`
	WechatAppSecret           string `mapstructure:"wechat_app_secret"`
	DevelopmentMockLogin      bool   `mapstructure:"development_mock_login"`
	DevelopmentMockWechatCode string `mapstructure:"development_mock_wechat_code"`
}

type WechatConfig struct {
	MiniProgram     WechatMiniProgramConfig     `mapstructure:"mini_program"`
	MobileApp       WechatMobileAppConfig       `mapstructure:"mobile_app"`
	Pay             WechatPayConfig             `mapstructure:"pay"`
	XPay            WechatXPayConfig            `mapstructure:"xpay"`
	ContentSecurity WechatContentSecurityConfig `mapstructure:"content_security"`
}

type WechatContentSecurityConfig struct {
	MessageToken   string `mapstructure:"message_token"`
	EncodingAESKey string `mapstructure:"encoding_aes_key"`
}

type WechatMiniProgramConfig struct {
	AppID     string `mapstructure:"app_id"`
	AppSecret string `mapstructure:"app_secret"`
}

type WechatMobileAppConfig struct {
	AppID               string `mapstructure:"app_id"`
	AppSecret           string `mapstructure:"app_secret"`
	DevelopmentMockCode string `mapstructure:"development_mock_code"`
}

type RedisConfig struct {
	Mode      string `mapstructure:"mode"`
	URL       string `mapstructure:"url"`
	Password  string `mapstructure:"password"`
	DB        int    `mapstructure:"db"`
	KeyPrefix string `mapstructure:"key_prefix"`
}

type SMSConfig struct {
	TencentCloudSecretID             string `mapstructure:"tencentcloud_secret_id"`
	TencentCloudSecretKey            string `mapstructure:"tencentcloud_secret_key"`
	TencentCloudRegion               string `mapstructure:"tencentcloud_region"`
	TencentCloudSMSSDKAppID          string `mapstructure:"tencentcloud_sms_sdk_app_id"`
	TencentCloudSMSSignName          string `mapstructure:"tencentcloud_sms_sign_name"`
	TencentCloudSMSVerificationTplID string `mapstructure:"tencentcloud_sms_verification_template_id"`
	MockEnabled                      bool   `mapstructure:"mock_enabled"`
	MockCode                         string `mapstructure:"mock_code"`
	CodeTTLMinutes                   int    `mapstructure:"code_ttl_minutes"`
	ThrottleSeconds                  int    `mapstructure:"throttle_seconds"`
	IPThrottleSeconds                int    `mapstructure:"ip_throttle_seconds"`
}

type FeishuConfig struct {
	FeedbackWebhookURL    string `mapstructure:"feedback_webhook_url"`
	FeedbackWebhookSecret string `mapstructure:"feedback_webhook_secret"`
	ReportWebhookURL      string `mapstructure:"report_webhook_url"`
	ReportWebhookSecret   string `mapstructure:"report_webhook_secret"`
	AppID                 string `mapstructure:"app_id"`
	AppSecret             string `mapstructure:"app_secret"`
}

type FeedbackBotConfig struct {
	Enabled        bool   `mapstructure:"enabled"`
	BaseURL        string `mapstructure:"base_url"`
	AuthToken      string `mapstructure:"auth_token"`
	ProjectKey     string `mapstructure:"project_key"`
	TimeoutSeconds int    `mapstructure:"timeout_seconds"`
}

type WechatPayConfig struct {
	AppPayAppID                 string `mapstructure:"app_pay_app_id"`
	AppID                       string `mapstructure:"app_id"`
	MchID                       string `mapstructure:"mchid"`
	NotifyURL                   string `mapstructure:"notify_url"`
	OpenAPINotifyURL            string `mapstructure:"open_api_notify_url"`
	SerialNo                    string `mapstructure:"serial_no"`
	APIV3Key                    string `mapstructure:"api_v3_key"`
	APIV2Key                    string `mapstructure:"api_v2_key"`
	LegacyAPIV2Key              string `mapstructure:"wechat_pay_api_v2_key"`
	PrivateKey                  string `mapstructure:"private_key"`
	PublicKey                   string `mapstructure:"public_key"`
	PapaySignNotifyURL          string `mapstructure:"papay_sign_notify_url"`
	PapayPayNotifyURL           string `mapstructure:"papay_pay_notify_url"`
	LegacyPapaySignNotifyURL    string `mapstructure:"wechat_pay_papay_sign_notify_url"`
	LegacyPapayPayNotifyURL     string `mapstructure:"wechat_pay_papay_pay_notify_url"`
	ExpirySubscribeTemplateID   string `mapstructure:"expiry_subscribe_template_id"`
	AnalysisSubscribeTemplateID string `mapstructure:"analysis_subscribe_template_id"`
}

// WechatXPayConfig holds the server-only credentials for Mini Program virtual
// payments. AppKey and MessageToken must be supplied via Apollo or environment
// variables and must never be sent to the client.
type WechatXPayConfig struct {
	OfferID      string `mapstructure:"offer_id"`
	AppKey       string `mapstructure:"app_key"`
	Sandbox      bool   `mapstructure:"sandbox"`
	MessageToken string `mapstructure:"message_token"`
}

// CanteenCaptureConfig sets window capture rewards in fen. Zero amounts mean
// the amounts are not announced yet; rewards are then recorded as pending and
// priced once the amounts are set.
type CanteenCaptureConfig struct {
	WindowRewardCents   int64                            `mapstructure:"window_reward_cents"`
	PhotoHalfBonusCents int64                            `mapstructure:"photo_half_bonus_cents"`
	PhotoFullBonusCents int64                            `mapstructure:"photo_full_bonus_cents"`
	WithdrawMinCents    int64                            `mapstructure:"withdraw_min_cents"`
	DisableAutoPublish  bool                             `mapstructure:"disable_auto_publish"`
	MembershipOptions   []CanteenCaptureMembershipOption `mapstructure:"membership_options"`
}

// ResearchWeightConfig switches on automatic scale reading and review of
// weighed benchmark samples. It stays off by default and only takes effect
// when app.env is production, because local development shares the
// production database: a laptop must never start reviewing real
// contributors' samples.
type ResearchWeightConfig struct {
	AutoReviewEnabled bool `mapstructure:"auto_review_enabled"`
}

// PromoterConfig sets the promoter commission rules. The feature stays off
// until Enabled is set; zero values fall back to the defaults documented in
// docs/design/promoter-commission-withdrawal-2026-10-26.md.
type PromoterConfig struct {
	Enabled          bool   `mapstructure:"enabled"`
	DefaultRateBps   int    `mapstructure:"default_rate_bps"`
	SettleDelayHours int    `mapstructure:"settle_delay_hours"`
	BindingValidDays int    `mapstructure:"binding_valid_days"`
	BindWindowHours  int    `mapstructure:"bind_window_hours"`
	AgreementVersion string `mapstructure:"agreement_version"`
	// ManualReview holds new applications for an admin to approve. Off, an
	// application opens the promoter account at once and the real name is
	// checked when the first withdrawal is reviewed.
	ManualReview     bool  `mapstructure:"manual_review"`
	SyncIntervalSecs int   `mapstructure:"sync_interval_seconds"`
	WithdrawMinCents int64 `mapstructure:"withdraw_min_cents"`
	WithdrawMaxCents int64 `mapstructure:"withdraw_max_cents"`
	WithdrawPerDay   int   `mapstructure:"withdraw_daily_limit"`
}

// WechatTransferConfig switches on WeChat Pay merchant transfers (商家转账)
// for payouts. The merchant and keys come from wechat.pay; app_id defaults to
// the mini program and notify_url to the API host for app.env.
type WechatTransferConfig struct {
	Enabled           bool   `mapstructure:"enabled"`
	AppID             string `mapstructure:"app_id"`
	NotifyURL         string `mapstructure:"notify_url"`
	QueryIntervalSecs int    `mapstructure:"query_interval_seconds"`
}

type CanteenCaptureMembershipOption struct {
	Code      string `mapstructure:"code"`
	Title     string `mapstructure:"title"`
	PlanCode  string `mapstructure:"plan_code"`
	Days      int    `mapstructure:"days"`
	CostCents int64  `mapstructure:"cost_cents"`
}

type WorkerConfig struct {
	ID                  string  `mapstructure:"id"`
	Count               int     `mapstructure:"count"`
	PollIntervalSeconds float64 `mapstructure:"poll_interval_seconds"`
}

type TaskQueueConfig struct {
	Driver        string   `mapstructure:"driver"`
	BufferSize    int      `mapstructure:"buffer_size"`
	Topic         string   `mapstructure:"topic"`
	Brokers       []string `mapstructure:"brokers"`
	ConsumerGroup string   `mapstructure:"consumer_group"`
	// MinPartitions keeps the Kafka topic wide enough for every worker loop to
	// share load; 0 disables the startup and periodic partition check.
	MinPartitions int `mapstructure:"min_partitions"`
}

type AIUsagePricingConfig struct {
	DefaultTextModel               string  `mapstructure:"default_text_model"`
	CreditsPerCNY                  float64 `mapstructure:"credits_per_cny"`
	USDToCNY                       float64 `mapstructure:"usd_to_cny"`
	CostMultiplier                 float64 `mapstructure:"cost_multiplier"`
	MinimumCredits                 int     `mapstructure:"minimum_credits"`
	MaximumCreditsPerRequest       int     `mapstructure:"maximum_credits_per_request"`
	InputUSDPerMillionTokens       float64 `mapstructure:"input_usd_per_million_tokens"`
	OutputUSDPerMillionTokens      float64 `mapstructure:"output_usd_per_million_tokens"`
	CachedInputUSDPerMillionTokens float64 `mapstructure:"cached_input_usd_per_million_tokens"`
	PricingSource                  string  `mapstructure:"pricing_source"`
}

type ApolloConfig struct {
	AppID            string   `mapstructure:"app_id"`
	Cluster          string   `mapstructure:"cluster"`
	ConfigServerURL  string   `mapstructure:"config_server_url"`
	Namespaces       []string `mapstructure:"namespaces"`
	AccessKeySecret  string   `mapstructure:"access_key_secret"`
	BackupConfigPath string   `mapstructure:"backup_config_path"`
	EnableBackup     bool     `mapstructure:"enable_backup"`
	MustStart        bool     `mapstructure:"must_start"`
	Label            string   `mapstructure:"label"`
	SyncTimeoutSec   int      `mapstructure:"sync_timeout_seconds"`
}

func Load(baseDir string) (*Config, error) {
	slog.Info("开始加载后端配置", slog.String("config.base_dir", baseDir))
	source, err := readConfigSource(baseDir)
	if err != nil {
		return nil, err
	}
	slog.Info("配置源已确定", slog.String("config.source", source))

	v := viper.New()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	setDefaults(v)
	v.Set("config_source", source)
	switch source {
	case "local":
		configPath := filepath.Join(baseDir, "app-config.yaml")
		if err := readYAMLConfigFile(v, configPath); err != nil {
			return nil, err
		}
		logConfigFileSnapshot("本地配置文件已读取", configPath)
		v.Set("config_source", source)
		bindLegacyEnv(v)
		if err := applyLocalConfigOverrides(v); err != nil {
			return nil, err
		}
	case "apollo":
		bootstrap := viper.New()
		setDefaults(bootstrap)
		bootstrap.Set("config_source", source)
		configPath := filepath.Join(baseDir, "apollo-config.yaml")
		if err := readYAMLConfigFile(bootstrap, configPath); err != nil {
			return nil, err
		}
		logConfigFileSnapshot("Apollo 启动配置文件已读取", configPath)
		bootstrap.Set("config_source", source)
		cloudV, err := loadApolloConfig(context.Background(), bootstrap)
		if err != nil {
			return nil, err
		}
		v = cloudV
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}
	cfg.ConfigSource = source
	applyPixelAvatarProcessEnvOverrides(&cfg.External)
	trimExternalConfig(&cfg.External)
	trimAppAuthConfig(&cfg.AppAuth)
	trimWechatConfig(&cfg.Wechat)
	trimRedisConfig(&cfg.Redis)
	trimSMSConfig(&cfg.SMS)
	trimFeedbackBotConfig(&cfg.FeedbackBot)
	cfg.Push.ExpoProjectID = strings.TrimSpace(cfg.Push.ExpoProjectID)
	cfg.Push.ExpoAccessToken = strings.TrimSpace(cfg.Push.ExpoAccessToken)
	cfg.Push.Honor.AppID = strings.TrimSpace(cfg.Push.Honor.AppID)
	cfg.Push.Honor.ClientID = strings.TrimSpace(cfg.Push.Honor.ClientID)
	cfg.Push.Honor.ClientSecret = strings.TrimSpace(cfg.Push.Honor.ClientSecret)
	if err := applyConfigFileOnlyValues(v, &cfg); err != nil {
		return nil, err
	}
	cfg.ApplyLocalWorkerSafety()
	v.Set("worker.count", cfg.Worker.Count)
	logConfigSnapshot("后端配置解析完成", strings.TrimSpace(v.GetString("config_file_used")), v)
	return &cfg, nil
}

func readConfigSource(baseDir string) (string, error) {
	if source := normalizeConfigSource(os.Getenv("CONFIG_SOURCE")); source != "" {
		if source != "local" && source != "apollo" {
			return "", fmt.Errorf("CONFIG_SOURCE must be local or apollo, got %q", source)
		}
		slog.Info("CONFIG_SOURCE 已从进程环境变量读取", slog.String("config.source", source))
		return source, nil
	}

	sourceV := viper.New()
	envPath := filepath.Join(baseDir, ".env")
	sourceV.SetConfigFile(envPath)
	sourceV.SetConfigType("env")
	if err := sourceV.ReadInConfig(); err != nil {
		if isConfigNotFound(err) || os.IsNotExist(err) {
			return "", fmt.Errorf("CONFIG_SOURCE must be set in the process environment or .env")
		}
		return "", err
	}
	source := normalizeConfigSource(sourceV.GetString("CONFIG_SOURCE"))
	if source == "" {
		return "", fmt.Errorf("CONFIG_SOURCE must be set to local or apollo in .env")
	}
	if source != "local" && source != "apollo" {
		return "", fmt.Errorf("CONFIG_SOURCE must be local or apollo, got %q", source)
	}
	slog.Info("CONFIG_SOURCE 已从 .env 文件读取",
		slog.String("config.env_file", envPath),
		slog.String("config.source", source),
	)
	return source, nil
}

func readYAMLConfigFile(v *viper.Viper, path string) error {
	reader := viper.New()
	reader.SetConfigFile(path)
	reader.SetConfigType("yaml")
	if err := reader.ReadInConfig(); err != nil {
		if isConfigNotFound(err) {
			return fmt.Errorf("%s must exist", filepath.Base(path))
		}
		return err
	}
	v.Set("config_file_used", path)
	return v.MergeConfigMap(reader.AllSettings())
}

func isConfigNotFound(err error) bool {
	var notFound viper.ConfigFileNotFoundError
	if errors.As(err, &notFound) {
		return true
	}
	return strings.Contains(err.Error(), "Not Found") || strings.Contains(err.Error(), "not found")
}

func normalizeConfigSource(source string) string {
	source = strings.TrimSpace(strings.ToLower(source))
	return source
}

func applyLocalConfigOverrides(v *viper.Viper) error {
	configFile := strings.TrimSpace(v.GetString("config_file_used"))
	if configFile == "" {
		return nil
	}
	fileV := viper.New()
	fileV.SetConfigFile(configFile)
	if err := fileV.ReadInConfig(); err != nil {
		return err
	}
	var fileCfg Config
	if err := fileV.Unmarshal(&fileCfg); err != nil {
		return err
	}
	trimExternalConfig(&fileCfg.External)
	trimAppAuthConfig(&fileCfg.AppAuth)
	trimWechatConfig(&fileCfg.Wechat)
	trimRedisConfig(&fileCfg.Redis)
	trimSMSConfig(&fileCfg.SMS)
	trimFeedbackBotConfig(&fileCfg.FeedbackBot)
	if fileCfg.Wechat.MiniProgram.AppID != "" {
		v.Set("wechat.mini_program.app_id", fileCfg.Wechat.MiniProgram.AppID)
	}
	if fileCfg.Wechat.MiniProgram.AppSecret != "" {
		v.Set("wechat.mini_program.app_secret", fileCfg.Wechat.MiniProgram.AppSecret)
	}
	if fileCfg.Wechat.MobileApp.AppID != "" {
		v.Set("wechat.mobile_app.app_id", fileCfg.Wechat.MobileApp.AppID)
	}
	if fileCfg.Wechat.MobileApp.AppSecret != "" {
		v.Set("wechat.mobile_app.app_secret", fileCfg.Wechat.MobileApp.AppSecret)
	}
	if fileCfg.Wechat.MobileApp.DevelopmentMockCode != "" {
		v.Set("wechat.mobile_app.development_mock_code", fileCfg.Wechat.MobileApp.DevelopmentMockCode)
	}
	if fileCfg.Wechat.Pay.AppPayAppID != "" {
		v.Set("wechat.pay.app_pay_app_id", fileCfg.Wechat.Pay.AppPayAppID)
	}
	if fileCfg.Wechat.Pay.AppID != "" {
		v.Set("wechat.pay.app_id", fileCfg.Wechat.Pay.AppID)
	}
	if fileCfg.Wechat.Pay.MchID != "" {
		v.Set("wechat.pay.mchid", fileCfg.Wechat.Pay.MchID)
	}
	if fileCfg.Wechat.Pay.NotifyURL != "" {
		v.Set("wechat.pay.notify_url", fileCfg.Wechat.Pay.NotifyURL)
	}
	if fileCfg.Wechat.Pay.OpenAPINotifyURL != "" {
		v.Set("wechat.pay.open_api_notify_url", fileCfg.Wechat.Pay.OpenAPINotifyURL)
	}
	if fileCfg.Wechat.Pay.SerialNo != "" {
		v.Set("wechat.pay.serial_no", fileCfg.Wechat.Pay.SerialNo)
	}
	if fileCfg.Wechat.Pay.APIV3Key != "" {
		v.Set("wechat.pay.api_v3_key", fileCfg.Wechat.Pay.APIV3Key)
	}
	if fileCfg.Wechat.Pay.PrivateKey != "" {
		v.Set("wechat.pay.private_key", fileCfg.Wechat.Pay.PrivateKey)
	}
	if fileCfg.Wechat.Pay.PublicKey != "" {
		v.Set("wechat.pay.public_key", fileCfg.Wechat.Pay.PublicKey)
	}
	if fileCfg.Wechat.Pay.ExpirySubscribeTemplateID != "" {
		v.Set("wechat.pay.expiry_subscribe_template_id", fileCfg.Wechat.Pay.ExpirySubscribeTemplateID)
	}
	if fileCfg.Wechat.Pay.AnalysisSubscribeTemplateID != "" {
		v.Set("wechat.pay.analysis_subscribe_template_id", fileCfg.Wechat.Pay.AnalysisSubscribeTemplateID)
	}
	if fileCfg.AppAuth.WechatAppID != "" {
		v.Set("app_auth.wechat_app_id", fileCfg.AppAuth.WechatAppID)
	}
	if fileCfg.AppAuth.WechatAppSecret != "" {
		v.Set("app_auth.wechat_app_secret", fileCfg.AppAuth.WechatAppSecret)
	}
	if fileV.IsSet("app_auth.development_mock_login") {
		v.Set("app_auth.development_mock_login", fileCfg.AppAuth.DevelopmentMockLogin)
	}
	if fileCfg.AppAuth.DevelopmentMockWechatCode != "" {
		v.Set("app_auth.development_mock_wechat_code", fileCfg.AppAuth.DevelopmentMockWechatCode)
	}
	if fileCfg.Redis.URL != "" {
		v.Set("redis.url", fileCfg.Redis.URL)
	}
	if fileV.IsSet("redis.mode") {
		v.Set("redis.mode", fileCfg.Redis.Mode)
	}
	if fileCfg.Redis.Password != "" {
		v.Set("redis.password", fileCfg.Redis.Password)
	}
	if fileV.IsSet("redis.db") {
		v.Set("redis.db", fileCfg.Redis.DB)
	}
	if fileV.IsSet("redis.key_prefix") {
		v.Set("redis.key_prefix", fileCfg.Redis.KeyPrefix)
	}
	if fileCfg.SMS.TencentCloudSecretID != "" {
		v.Set("sms.tencentcloud_secret_id", fileCfg.SMS.TencentCloudSecretID)
	}
	if fileCfg.SMS.TencentCloudSecretKey != "" {
		v.Set("sms.tencentcloud_secret_key", fileCfg.SMS.TencentCloudSecretKey)
	}
	if fileCfg.SMS.TencentCloudRegion != "" {
		v.Set("sms.tencentcloud_region", fileCfg.SMS.TencentCloudRegion)
	}
	if fileCfg.SMS.TencentCloudSMSSDKAppID != "" {
		v.Set("sms.tencentcloud_sms_sdk_app_id", fileCfg.SMS.TencentCloudSMSSDKAppID)
	}
	if fileCfg.SMS.TencentCloudSMSSignName != "" {
		v.Set("sms.tencentcloud_sms_sign_name", fileCfg.SMS.TencentCloudSMSSignName)
	}
	if fileCfg.SMS.TencentCloudSMSVerificationTplID != "" {
		v.Set("sms.tencentcloud_sms_verification_template_id", fileCfg.SMS.TencentCloudSMSVerificationTplID)
	}
	if fileV.IsSet("sms.mock_enabled") {
		v.Set("sms.mock_enabled", fileCfg.SMS.MockEnabled)
	}
	if fileCfg.SMS.MockCode != "" {
		v.Set("sms.mock_code", fileCfg.SMS.MockCode)
	}
	if fileV.IsSet("sms.code_ttl_minutes") {
		v.Set("sms.code_ttl_minutes", fileCfg.SMS.CodeTTLMinutes)
	}
	if fileV.IsSet("sms.throttle_seconds") {
		v.Set("sms.throttle_seconds", fileCfg.SMS.ThrottleSeconds)
	}
	if fileV.IsSet("sms.ip_throttle_seconds") {
		v.Set("sms.ip_throttle_seconds", fileCfg.SMS.IPThrottleSeconds)
	}
	if fileCfg.External.DoubaoAPIKey != "" {
		v.Set("external.doubao_api_key", fileCfg.External.DoubaoAPIKey)
	}
	if fileCfg.External.DoubaoWebSearchAPIKey != "" {
		v.Set("external.doubao_web_search_api_key", fileCfg.External.DoubaoWebSearchAPIKey)
	}
	if fileCfg.External.DoubaoBaseURL != "" {
		v.Set("external.doubao_base_url", fileCfg.External.DoubaoBaseURL)
	}
	if fileCfg.External.DashScopeAPIKey != "" {
		v.Set("external.dashscope_api_key", fileCfg.External.DashScopeAPIKey)
	}
	if fileCfg.External.DashScopeBaseURL != "" {
		v.Set("external.dashscope_base_url", fileCfg.External.DashScopeBaseURL)
	}
	if fileV.IsSet("external.qwen38_ordinary_traffic_percent") {
		v.Set("external.qwen38_ordinary_traffic_percent", fileCfg.External.Qwen38OrdinaryTrafficPercent)
	}
	if fileV.IsSet("external.qwen38_precision_traffic_percent") {
		v.Set("external.qwen38_precision_traffic_percent", fileCfg.External.Qwen38PrecisionTrafficPercent)
	}
	if fileCfg.External.OfoxAIAPIKey != "" {
		v.Set("external.ofoxai_api_key", fileCfg.External.OfoxAIAPIKey)
	}
	if fileCfg.External.Gemini35APIKey != "" {
		v.Set("external.gemini35_api_key", fileCfg.External.Gemini35APIKey)
	}
	if fileCfg.External.Gemini35BaseURL != "" {
		v.Set("external.gemini35_base_url", fileCfg.External.Gemini35BaseURL)
	}
	if fileCfg.External.Gemini35Model != "" {
		v.Set("external.gemini35_model", fileCfg.External.Gemini35Model)
	}
	if fileCfg.External.OpenLuxAPIKey != "" {
		v.Set("external.openlux_api_key", fileCfg.External.OpenLuxAPIKey)
	}
	if fileCfg.External.OpenLuxBaseURL != "" {
		v.Set("external.openlux_base_url", fileCfg.External.OpenLuxBaseURL)
	}
	if fileV.IsSet("external.openlux_ordinary_gemini_traffic_percent") {
		v.Set("external.openlux_ordinary_gemini_traffic_percent", fileCfg.External.OpenLuxOrdinaryGeminiPercent)
	}
	if fileV.IsSet("external.openlux_precision_gemini_traffic_percent") {
		v.Set("external.openlux_precision_gemini_traffic_percent", fileCfg.External.OpenLuxPrecisionGeminiPercent)
	}
	if fileV.IsSet("external.a6_api_key") {
		v.Set("external.a6_api_key", fileCfg.External.A6APIKey)
	}
	if fileV.IsSet("external.a6_base_url") {
		v.Set("external.a6_base_url", fileCfg.External.A6BaseURL)
	}
	if fileV.IsSet("external.wanjie_relay_enabled") {
		v.Set("external.wanjie_relay_enabled", fileCfg.External.WanjieRelayEnabled)
	}
	for _, key := range fileV.AllKeys() {
		if strings.HasPrefix(key, "external.vision_routing.") {
			v.Set(key, fileV.Get(key))
		}
	}
	if fileCfg.External.DeepSeekAPIKey != "" {
		v.Set("external.deepseek_api_key", fileCfg.External.DeepSeekAPIKey)
	}
	if fileCfg.External.DeepSeekBaseURL != "" {
		v.Set("external.deepseek_base_url", fileCfg.External.DeepSeekBaseURL)
	}
	if fileCfg.External.DeepSeekOfficialAPIKey != "" {
		v.Set("external.deepseek_official_api_key", fileCfg.External.DeepSeekOfficialAPIKey)
	}
	if fileCfg.External.DeepSeekOfficialBaseURL != "" {
		v.Set("external.deepseek_official_base_url", fileCfg.External.DeepSeekOfficialBaseURL)
	}
	if fileCfg.External.PetChatLLMProvider != "" {
		v.Set("external.pet_chat_llm_provider", fileCfg.External.PetChatLLMProvider)
	}
	if fileV.IsSet("external.nutrition_embedding_enabled") {
		v.Set("external.nutrition_embedding_enabled", fileCfg.External.NutritionEmbeddingEnabled)
	}
	if fileCfg.External.NutritionEmbeddingAPIKey != "" {
		v.Set("external.nutrition_embedding_api_key", fileCfg.External.NutritionEmbeddingAPIKey)
	}
	if fileCfg.External.NutritionEmbeddingBaseURL != "" {
		v.Set("external.nutrition_embedding_base_url", fileCfg.External.NutritionEmbeddingBaseURL)
	}
	if fileCfg.External.NutritionEmbeddingModel != "" {
		v.Set("external.nutrition_embedding_model", fileCfg.External.NutritionEmbeddingModel)
	}
	if fileV.IsSet("external.nutrition_embedding_dimensions") {
		v.Set("external.nutrition_embedding_dimensions", fileCfg.External.NutritionEmbeddingDimensions)
	}
	if fileCfg.External.PixelAvatarAPIKey != "" {
		v.Set("external.pixel_avatar_api_key", fileCfg.External.PixelAvatarAPIKey)
	}
	if fileCfg.External.PixelAvatarBaseURL != "" {
		v.Set("external.pixel_avatar_base_url", fileCfg.External.PixelAvatarBaseURL)
	}
	if fileCfg.External.PixelAvatarModel != "" {
		v.Set("external.pixel_avatar_model", fileCfg.External.PixelAvatarModel)
	}
	if fileV.IsSet("worker.id") {
		v.Set("worker.id", fileCfg.Worker.ID)
	}
	if fileV.IsSet("worker.count") {
		v.Set("worker.count", fileCfg.Worker.Count)
	}
	if fileV.IsSet("worker.poll_interval_seconds") {
		v.Set("worker.poll_interval_seconds", fileCfg.Worker.PollIntervalSeconds)
	}
	if fileV.IsSet("task_queue.driver") {
		v.Set("task_queue.driver", strings.TrimSpace(fileCfg.TaskQueue.Driver))
	}
	if fileV.IsSet("task_queue.buffer_size") {
		v.Set("task_queue.buffer_size", fileCfg.TaskQueue.BufferSize)
	}
	if fileV.IsSet("task_queue.topic") {
		v.Set("task_queue.topic", strings.TrimSpace(fileCfg.TaskQueue.Topic))
	}
	if fileV.IsSet("task_queue.brokers") {
		v.Set("task_queue.brokers", normalizeCSV(fileCfg.TaskQueue.Brokers))
	}
	if fileV.IsSet("task_queue.consumer_group") {
		v.Set("task_queue.consumer_group", strings.TrimSpace(fileCfg.TaskQueue.ConsumerGroup))
	}
	if fileV.IsSet("task_queue.min_partitions") {
		v.Set("task_queue.min_partitions", fileCfg.TaskQueue.MinPartitions)
	}
	return nil
}

func loadApolloConfig(_ context.Context, bootstrap *viper.Viper) (*viper.Viper, error) {
	var cfg ApolloConfig
	if err := bootstrap.UnmarshalKey("apollo", &cfg); err != nil {
		return nil, fmt.Errorf("unmarshal apollo config: %w", err)
	}
	trimApolloConfig(&cfg)
	if cfg.AppID == "" {
		return nil, fmt.Errorf("apollo.app_id must be set")
	}
	if cfg.Cluster == "" {
		return nil, fmt.Errorf("apollo.cluster must be set")
	}
	if cfg.ConfigServerURL == "" {
		return nil, fmt.Errorf("apollo.config_server_url must be set")
	}
	if len(cfg.Namespaces) == 0 {
		return nil, fmt.Errorf("apollo.namespaces must contain at least one namespace")
	}
	if cfg.SyncTimeoutSec <= 0 {
		cfg.SyncTimeoutSec = 5
	}

	namespaceText := strings.Join(cfg.Namespaces, ",")
	clientConfig := &apolloConfig.AppConfig{
		AppID:             cfg.AppID,
		Cluster:           cfg.Cluster,
		IP:                cfg.ConfigServerURL,
		NamespaceName:     namespaceText,
		Secret:            cfg.AccessKeySecret,
		BackupConfigPath:  cfg.BackupConfigPath,
		IsBackupConfig:    cfg.EnableBackup,
		MustStart:         cfg.MustStart,
		Label:             cfg.Label,
		SyncServerTimeout: cfg.SyncTimeoutSec,
	}
	slog.Info("准备连接 Apollo",
		slog.String("apollo.config_server_url", cfg.ConfigServerURL),
		slog.String("apollo.app_id", cfg.AppID),
		slog.String("apollo.cluster", cfg.Cluster),
		slog.String("apollo.namespaces", namespaceText),
		slog.Bool("apollo.enable_backup", cfg.EnableBackup),
		slog.Bool("apollo.must_start", cfg.MustStart),
	)
	client, err := agollo.StartWithConfig(func() (*apolloConfig.AppConfig, error) {
		return clientConfig, nil
	})
	if err != nil {
		return nil, fmt.Errorf("apollo start: %w", err)
	}
	defer client.Close()

	cloudV := viper.New()
	cloudV.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	setDefaults(cloudV)
	// Apollo 是远程配置主来源，但部署侧仍可用环境变量注入单个密钥。
	// 这也保证新增配置无需等待 Apollo 属性键映射同步后才能生效。
	bindLegacyEnv(cloudV)
	cloudV.Set("config_source", "apollo")
	cloudV.Set("apollo", cfg)

	items := make([]maskedApolloConfigItem, 0)
	for _, namespace := range cfg.Namespaces {
		loaded, err := appendApolloNamespaceConfig(client, cloudV, cfg, namespace, &items)
		if err != nil {
			return nil, err
		}
		_ = loaded
	}
	if len(items) == 0 {
		return nil, fmt.Errorf(
			"apollo returned no config: app_id=%s cluster=%s namespaces=%s; check whether the namespace exists, the config has been published, and access_key_secret is correct",
			cfg.AppID,
			cfg.Cluster,
			strings.Join(cfg.Namespaces, ","),
		)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Namespace != items[j].Namespace {
			return items[i].Namespace < items[j].Namespace
		}
		return items[i].Key < items[j].Key
	})
	slog.Info("Apollo 配置已拉取",
		slog.Int("apollo.config_count", len(items)),
		slog.Any("apollo.configs", items),
	)
	logConfigSnapshot("Apollo 配置已映射为后端配置键", "", cloudV)
	return cloudV, nil
}

func appendApolloNamespaceConfig(client agollo.Client, cloudV *viper.Viper, cfg ApolloConfig, namespace string, items *[]maskedApolloConfigItem) (int, error) {
	if isYAMLNamespace(namespace) {
		content, err := fetchApolloNamespaceRawContent(cfg, namespace)
		if err != nil {
			return 0, err
		}
		return mergeApolloYAMLContent(cloudV, namespace, content, items), nil
	}

	cache := client.GetConfigCache(namespace)
	if cache == nil {
		slog.Warn("Apollo namespace 未返回配置缓存",
			slog.String("apollo.namespace", namespace),
		)
		return 0, nil
	}
	loaded := 0
	cache.Range(func(key, value any) bool {
		keyText := fmt.Sprint(key)
		valueText := fmt.Sprint(value)
		if strings.EqualFold(keyText, "content") && looksLikeYAMLConfig(valueText) {
			for yamlKey, yamlValue := range parseApolloYAMLContent(valueText) {
				if mappedKey := configKeyForSecret(yamlKey); mappedKey != "" {
					yamlValueText := fmt.Sprint(yamlValue)
					cloudV.Set(mappedKey, yamlValueText)
					*items = append(*items, maskedApolloConfigItem{
						Namespace: namespace,
						Key:       yamlKey,
						MappedKey: mappedKey,
						Value:     maskValue(yamlValueText),
					})
					loaded++
				}
			}
			return true
		}
		if mappedKey := configKeyForSecret(keyText); mappedKey != "" {
			cloudV.Set(mappedKey, valueText)
			*items = append(*items, maskedApolloConfigItem{
				Namespace: namespace,
				Key:       keyText,
				MappedKey: mappedKey,
				Value:     maskValue(valueText),
			})
			loaded++
		}
		return true
	})
	return loaded, nil
}

func isYAMLNamespace(namespace string) bool {
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(namespace)))
	return ext == ".yaml" || ext == ".yml"
}

func fetchApolloNamespaceRawContent(cfg ApolloConfig, namespace string) (string, error) {
	requestURL, err := buildApolloRawConfigURL(cfg, namespace)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequest(http.MethodGet, requestURL, nil)
	if err != nil {
		return "", fmt.Errorf("build apollo raw config request: %w", err)
	}
	if cfg.AccessKeySecret != "" {
		for key, value := range apolloAuthHeaders(requestURL, cfg.AppID, cfg.AccessKeySecret) {
			req.Header.Set(key, value)
		}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("fetch apollo raw yaml namespace %q: %w", namespace, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read apollo raw yaml namespace %q: %w", namespace, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("fetch apollo raw yaml namespace %q: status=%d body=%s", namespace, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	content := decodeApolloRawConfigBody(string(body))
	if content == "" {
		return "", fmt.Errorf("apollo raw yaml namespace %q returned empty content", namespace)
	}
	slog.Info("Apollo YAML namespace 原始文本已拉取",
		slog.String("apollo.namespace", namespace),
		slog.Int("apollo.raw_bytes", len(body)),
	)
	return content, nil
}

func decodeApolloRawConfigBody(body string) string {
	content := strings.TrimSpace(body)
	if strings.HasPrefix(content, "content=") {
		content = strings.TrimPrefix(content, "content=")
		content = unescapeJavaPropertiesValue(content)
	}
	return strings.TrimSpace(content)
}

func unescapeJavaPropertiesValue(value string) string {
	var out strings.Builder
	out.Grow(len(value))
	for i := 0; i < len(value); i++ {
		ch := value[i]
		if ch != '\\' || i == len(value)-1 {
			out.WriteByte(ch)
			continue
		}
		i++
		switch value[i] {
		case 'n':
			out.WriteByte('\n')
		case 'r':
			out.WriteByte('\r')
		case 't':
			out.WriteByte('\t')
		case 'f':
			out.WriteByte('\f')
		case '\\':
			out.WriteByte('\\')
		case ':', '=', ' ', '#', '!':
			out.WriteByte(value[i])
		default:
			out.WriteByte(value[i])
		}
	}
	return out.String()
}

func buildApolloRawConfigURL(cfg ApolloConfig, namespace string) (string, error) {
	base, err := url.Parse(strings.TrimRight(cfg.ConfigServerURL, "/") + "/")
	if err != nil {
		return "", fmt.Errorf("invalid apollo.config_server_url: %w", err)
	}
	rel := &url.URL{Path: fmt.Sprintf("configfiles/%s/%s/%s", cfg.AppID, cfg.Cluster, namespace)}
	resolved := base.ResolveReference(rel)
	query := resolved.Query()
	query.Set("ip", "127.0.0.1")
	if cfg.Label != "" {
		query.Set("label", cfg.Label)
	}
	resolved.RawQuery = query.Encode()
	return resolved.String(), nil
}

func apolloAuthHeaders(requestURL, appID, secret string) map[string]string {
	timestamp := fmt.Sprint(time.Now().UnixNano() / int64(time.Millisecond))
	pathWithQuery := apolloPathWithQuery(requestURL)
	mac := hmac.New(sha1.New, []byte(secret))
	_, _ = mac.Write([]byte(timestamp + "\n" + pathWithQuery))
	signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return map[string]string{
		"Authorization": fmt.Sprintf("Apollo %s:%s", appID, signature),
		"Timestamp":     timestamp,
	}
}

func apolloPathWithQuery(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	out := parsed.Path
	if parsed.RawQuery != "" {
		out += "?" + parsed.RawQuery
	}
	return out
}

func looksLikeYAMLConfig(content string) bool {
	content = strings.TrimSpace(content)
	return strings.Contains(content, "\n") && strings.Contains(content, ":")
}

func parseApolloYAMLContent(content string) map[string]any {
	reader := viper.New()
	reader.SetConfigType("yaml")
	if err := reader.ReadConfig(bytes.NewBufferString(content)); err != nil {
		slog.Warn("Apollo content YAML 解析失败",
			slog.String("error", err.Error()),
		)
		return nil
	}
	return flattenSettings(reader.AllSettings())
}

func mergeApolloYAMLContent(cloudV *viper.Viper, namespace string, content string, items *[]maskedApolloConfigItem) int {
	loaded := 0
	for yamlKey, yamlValue := range parseApolloYAMLContent(content) {
		if mappedKey := configKeyForSecret(yamlKey); mappedKey != "" {
			yamlValueText := fmt.Sprint(yamlValue)
			cloudV.Set(mappedKey, yamlValueText)
			*items = append(*items, maskedApolloConfigItem{
				Namespace: namespace,
				Key:       yamlKey,
				MappedKey: mappedKey,
				Value:     maskValue(yamlValueText),
			})
			loaded++
		}
	}
	return loaded
}

type maskedConfigKV struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type maskedApolloConfigItem struct {
	Namespace string `json:"namespace"`
	Key       string `json:"key"`
	MappedKey string `json:"mapped_key"`
	Value     string `json:"value"`
}

func logConfigSnapshot(message, path string, v *viper.Viper) {
	if v == nil {
		return
	}
	attrs := maskedSettingsAttrs("config", v.AllSettings())
	if strings.TrimSpace(path) != "" {
		attrs = append(attrs, slog.String("config.file", path))
	}
	slog.LogAttrs(context.Background(), slog.LevelInfo, message, attrs...)
}

func logConfigFileSnapshot(message, path string) {
	fileV := viper.New()
	fileV.SetConfigFile(path)
	if err := fileV.ReadInConfig(); err != nil {
		slog.Warn("配置文件日志快照读取失败",
			slog.String("config.file", path),
			slog.String("error", err.Error()),
		)
		return
	}
	attrs := maskedSettingsAttrs("config.file", fileV.AllSettings())
	attrs = append(attrs, slog.String("config.file", path))
	slog.LogAttrs(context.Background(), slog.LevelInfo, message, attrs...)
}

func maskedSettingsAttrs(prefix string, settings map[string]any) []slog.Attr {
	flat := flattenSettings(settings)
	return []slog.Attr{
		slog.Int(prefix+".key_count", len(flat)),
		slog.Any(prefix+".keys", maskSettings(settings)),
	}
}

func maskSettings(settings map[string]any) []maskedConfigKV {
	flat := flattenSettings(settings)
	out := make([]maskedConfigKV, 0, len(flat))
	for _, key := range sortedKeys(flat) {
		out = append(out, maskedConfigKV{Key: key, Value: maskValue(fmt.Sprint(flat[key]))})
	}
	return out
}

func flattenSettings(settings map[string]any) map[string]any {
	out := map[string]any{}
	flattenValue("", settings, out)
	return out
}

func flattenValue(prefix string, value any, out map[string]any) {
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			next := key
			if prefix != "" {
				next = prefix + "." + key
			}
			flattenValue(next, child, out)
		}
	case map[any]any:
		for key, child := range typed {
			keyText := fmt.Sprint(key)
			next := keyText
			if prefix != "" {
				next = prefix + "." + keyText
			}
			flattenValue(next, child, out)
		}
	case []string:
		out[prefix] = strings.Join(typed, ",")
	case []any:
		parts := make([]string, 0, len(typed))
		for _, item := range typed {
			parts = append(parts, fmt.Sprint(item))
		}
		out[prefix] = strings.Join(parts, ",")
	default:
		out[prefix] = typed
	}
}

func sortedKeys(values map[string]any) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		if strings.TrimSpace(key) == "" {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func maskValue(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	value = strings.ReplaceAll(value, "\r", "")
	value = strings.ReplaceAll(value, "\n", "\\n")
	runes := []rune(value)
	if len(runes) <= 2 {
		return strings.Repeat("*", len(runes))
	}
	if len(runes) <= 8 {
		return string(runes[:1]) + strings.Repeat("*", len(runes)-2) + string(runes[len(runes)-1:])
	}
	return string(runes[:3]) + strings.Repeat("*", 6) + string(runes[len(runes)-3:])
}

func configKeyForSecret(secretKey string) string {
	key := strings.TrimSpace(secretKey)
	if key == "" {
		return ""
	}
	normalized := strings.ToLower(strings.ReplaceAll(key, "__", "."))
	normalized = strings.ReplaceAll(normalized, "-", "_")
	if strings.Contains(normalized, ".") {
		return normalized
	}
	if mapped, ok := cloudConfigKeyAliases[strings.ToUpper(key)]; ok {
		return mapped
	}
	return normalized
}

var cloudConfigKeyAliases = map[string]string{
	"PUSH_ENABLED":                             "push.enabled",
	"PUSH_EXPO_PROJECT_ID":                     "push.expo_project_id",
	"PUSH_EXPO_ACCESS_TOKEN":                   "push.expo_access_token",
	"PUSH_HONOR_ENABLED":                       "push.honor.enabled",
	"PUSH_HONOR_APP_ID":                        "push.honor.app_id",
	"PUSH_HONOR_CLIENT_ID":                     "push.honor.client_id",
	"PUSH_HONOR_CLIENT_SECRET":                 "push.honor.client_secret",
	"PORT":                                     "app.port",
	"APPID":                                    "external.appid",
	"SECRET":                                   "external.secret",
	"WECHAT_MINI_PROGRAM_APP_ID":               "wechat.mini_program.app_id",
	"WECHAT_MINI_PROGRAM_APP_SECRET":           "wechat.mini_program.app_secret",
	"WECHAT_MINIPROGRAM_APP_ID":                "wechat.mini_program.app_id",
	"WECHAT_MINIPROGRAM_APP_SECRET":            "wechat.mini_program.app_secret",
	"WECHAT_MOBILE_APP_ID":                     "wechat.mobile_app.app_id",
	"WECHAT_MOBILE_APP_SECRET":                 "wechat.mobile_app.app_secret",
	"WECHAT_MOBILE_APP_DEVELOPMENT_MOCK_CODE":  "wechat.mobile_app.development_mock_code",
	"APP_WECHAT_APP_ID":                        "app_auth.wechat_app_id",
	"APP_WECHAT_APP_SECRET":                    "app_auth.wechat_app_secret",
	"WECHAT_OPEN_APP_ID":                       "app_auth.wechat_app_id",
	"WECHAT_OPEN_APP_SECRET":                   "app_auth.wechat_app_secret",
	"APP_AUTH_DEVELOPMENT_MOCK_LOGIN":          "app_auth.development_mock_login",
	"APP_AUTH_DEVELOPMENT_MOCK_WECHAT_CODE":    "app_auth.development_mock_wechat_code",
	"JWT_SECRET_KEY":                           "jwt.secret",
	"SUPABASE_URL":                             "external.supabase_url",
	"SUPABASE_SERVICE_ROLE_KEY":                "external.supabase_service_role_key",
	"TIANDITU_TK":                              "external.tianditu_tk",
	"OFOXAI_API_KEY":                           "external.ofoxai_api_key",
	"OFOXAI_BASE_URL":                          "external.ofoxai_base_url",
	"OFOX_BASE_URL":                            "external.ofoxai_base_url",
	"GEMINI35_API_KEY":                         "external.gemini35_api_key",
	"GEMINI35_BASE_URL":                        "external.gemini35_base_url",
	"GEMINI35_MODEL":                           "external.gemini35_model",
	"OPENLUX_API_KEY":                          "external.openlux_api_key",
	"OPENLUX_BASE_URL":                         "external.openlux_base_url",
	"A6_API_KEY":                               "external.a6_api_key",
	"A6_BASE_URL":                              "external.a6_base_url",
	"WANJIE_RELAY_ENABLED":                     "external.wanjie_relay_enabled",
	"OPENLUX_ORDINARY_GEMINI_TRAFFIC_PERCENT":  "external.openlux_ordinary_gemini_traffic_percent",
	"OPENLUX_PRECISION_GEMINI_TRAFFIC_PERCENT": "external.openlux_precision_gemini_traffic_percent",
	"LLM_PROVIDER":                             "external.llm_provider",
	"DEEPSEEK_API_KEY":                         "external.deepseek_api_key",
	"DEEPSEEK_BASE_URL":                        "external.deepseek_base_url",
	"DEEPSEEK_OFFICIAL_API_KEY":                "external.deepseek_official_api_key",
	"DEEPSEEK_OFFICIAL_BASE_URL":               "external.deepseek_official_base_url",
	"PET_CHAT_LLM_PROVIDER":                    "external.pet_chat_llm_provider",
	"PIXEL_AVATAR_API_KEY":                     "external.pixel_avatar_api_key",
	"PIXEL_AVATAR_BASE_URL":                    "external.pixel_avatar_base_url",
	"PIXEL_AVATAR_MODEL":                       "external.pixel_avatar_model",
	"DOUBAO_API_KEY":                           "external.doubao_api_key",
	"DOUBAO_WEB_SEARCH_API_KEY":                "external.doubao_web_search_api_key",
	"DOUBAO_BASE_URL":                          "external.doubao_base_url",
	"DASHSCOPE_API_KEY":                        "external.dashscope_api_key",
	"DASHSCOPE_BASE_URL":                       "external.dashscope_base_url",
	"QWEN38_ORDINARY_TRAFFIC_PERCENT":          "external.qwen38_ordinary_traffic_percent",
	"QWEN38_PRECISION_TRAFFIC_PERCENT":         "external.qwen38_precision_traffic_percent",
	"NUTRITION_EMBEDDING_ENABLED":              "external.nutrition_embedding_enabled",
	"NUTRITION_EMBEDDING_API_KEY":              "external.nutrition_embedding_api_key",
	"NUTRITION_EMBEDDING_BASE_URL":             "external.nutrition_embedding_base_url",
	"NUTRITION_EMBEDDING_MODEL":                "external.nutrition_embedding_model",
	"NUTRITION_EMBEDDING_DIMENSIONS":           "external.nutrition_embedding_dimensions",
	"WECHAT_PAY_APP_PAY_APP_ID":                "wechat.pay.app_pay_app_id",
	"WECHAT_PAY_APP_ID":                        "wechat.pay.app_id",
	"WECHAT_PAY_MCHID":                         "wechat.pay.mchid",
	"WECHAT_PAY_NOTIFY_URL":                    "wechat.pay.notify_url",
	"WECHAT_PAY_OPEN_API_NOTIFY_URL":           "wechat.pay.open_api_notify_url",
	"WECHAT_PAY_SERIAL_NO":                     "wechat.pay.serial_no",
	"WECHAT_PAY_API_V3_KEY":                    "wechat.pay.api_v3_key",
	"WECHAT_PAY_API_V2_KEY":                    "wechat.pay.api_v2_key",
	"WECHAT_PAY_PRIVATE_KEY":                   "wechat.pay.private_key",
	"WECHAT_PAY_PUBLIC_KEY":                    "wechat.pay.public_key",
	"WECHAT_PAY_PAPAY_SIGN_NOTIFY_URL":         "wechat.pay.papay_sign_notify_url",
	"WECHAT_PAY_PAPAY_PAY_NOTIFY_URL":          "wechat.pay.papay_pay_notify_url",
	"EXPIRY_SUBSCRIBE_TEMPLATE_ID":             "wechat.pay.expiry_subscribe_template_id",
	"ANALYSIS_SUBSCRIBE_TEMPLATE_ID":           "wechat.pay.analysis_subscribe_template_id",
	"WECHAT_XPAY_OFFER_ID":                     "wechat.xpay.offer_id",
	"WECHAT_XPAY_APP_KEY":                      "wechat.xpay.app_key",
	"WECHAT_XPAY_SANDBOX":                      "wechat.xpay.sandbox",
	"WECHAT_XPAY_MESSAGE_TOKEN":                "wechat.xpay.message_token",
	"WECHAT_CONTENT_SECURITY_MESSAGE_TOKEN":    "wechat.content_security.message_token",
	"WECHAT_CONTENT_SECURITY_ENCODING_AES_KEY": "wechat.content_security.encoding_aes_key",
	"COS_REGION":                               "storage.cos_region",
	"COS_SECRET_ID":                            "storage.cos_secret_id",
	"COS_SECRET_KEY":                           "storage.cos_secret_key",
	"COS_FOOD_IMAGES_BUCKET":                   "storage.food_images_bucket",
	"COS_HEALTH_REPORTS_BUCKET":                "storage.health_reports_bucket",
	"COS_USER_AVATARS_BUCKET":                  "storage.user_avatars_bucket",
	"COS_ICON_BUCKET":                          "storage.icon_bucket",
	"CDN_FOOD_IMAGES_BASE_URL":                 "storage.food_images_cdn_base_url",
	"CDN_USER_AVATARS_BASE_URL":                "storage.user_avatars_cdn_base_url",
	"CDN_HEALTH_REPORTS_BASE_URL":              "storage.health_reports_cdn_base_url",
	"CDN_ICON_BASE_URL":                        "storage.icon_cdn_base_url",
	"POSTGRESQL_HOST":                          "database.host",
	"POSTGRESQL_PORT":                          "database.port",
	"POSTGRESQL_USER":                          "database.user",
	"POSTGRESQL_PASSWORD":                      "database.password",
	"POSTGRESQL_DATABASE":                      "database.name",
	"POSTGRESQL_SSLMODE":                       "database.sslmode",
	"POSTGRESQL_SCHEMA":                        "database.schema",
	"WORKER_COUNT":                             "worker.count",
	"WORKER_POLL_INTERVAL_SECONDS":             "worker.poll_interval_seconds",
	"TASK_QUEUE_DRIVER":                        "task_queue.driver",
	"TASK_QUEUE_BUFFER_SIZE":                   "task_queue.buffer_size",
	"TASK_QUEUE_TOPIC":                         "task_queue.topic",
	"TASK_QUEUE_BROKERS":                       "task_queue.brokers",
	"TASK_QUEUE_CONSUMER_GROUP":                "task_queue.consumer_group",
	"TASK_QUEUE_MIN_PARTITIONS":                "task_queue.min_partitions",
	"OTEL_ENABLED":                             "otel.enabled",
	"OTEL_TRACES_ENABLED":                      "otel.traces_enabled",
	"OTEL_METRICS_ENABLED":                     "otel.metrics_enabled",
	"OTEL_COLLECTOR_ENDPOINT":                  "otel.collector_endpoint",
	"OTEL_INSECURE":                            "otel.insecure",
	"OTEL_METRIC_EXPORT_INTERVAL_SECONDS":      "otel.metric_export_interval_seconds",
	"FEISHU_FEEDBACK_WEBHOOK_URL":              "feishu.feedback_webhook_url",
	"FEISHU_FEEDBACK_WEBHOOK_SECRET":           "feishu.feedback_webhook_secret",
	"FEISHU_REPORT_WEBHOOK_URL":                "feishu.report_webhook_url",
	"FEISHU_REPORT_WEBHOOK_SECRET":             "feishu.report_webhook_secret",
	"FEEDBACK_BOT_ENABLED":                     "feedback_bot.enabled",
	"FEEDBACK_BOT_BASE_URL":                    "feedback_bot.base_url",
	"FEEDBACK_BOT_AUTH_TOKEN":                  "feedback_bot.auth_token",
	"FEEDBACK_BOT_PROJECT_KEY":                 "feedback_bot.project_key",
	"FEEDBACK_BOT_TIMEOUT_SECONDS":             "feedback_bot.timeout_seconds",
}

func applyConfigFileOnlyValues(v *viper.Viper, cfg *Config) error {
	if !v.IsSet("worker.count") {
		return fmt.Errorf("worker.count must be set in app-config.yaml or Apollo")
	}
	if cfg.Worker.Count < 0 {
		return fmt.Errorf("worker.count must be greater than or equal to 0")
	}
	workerCfg := defaultWorkerConfig()
	if v.IsSet("worker.id") {
		workerCfg.ID = cfg.Worker.ID
	}
	workerCfg.Count = cfg.Worker.Count
	if v.IsSet("worker.poll_interval_seconds") {
		workerCfg.PollIntervalSeconds = cfg.Worker.PollIntervalSeconds
	}
	cfg.Worker = workerCfg
	taskQueueCfg := defaultTaskQueueConfig()
	if v.IsSet("task_queue.driver") {
		taskQueueCfg.Driver = strings.TrimSpace(cfg.TaskQueue.Driver)
	}
	if v.IsSet("task_queue.buffer_size") {
		taskQueueCfg.BufferSize = cfg.TaskQueue.BufferSize
	}
	if v.IsSet("task_queue.topic") {
		taskQueueCfg.Topic = strings.TrimSpace(cfg.TaskQueue.Topic)
	}
	if v.IsSet("task_queue.brokers") {
		taskQueueCfg.Brokers = normalizeCSV(cfg.TaskQueue.Brokers)
	}
	if v.IsSet("task_queue.consumer_group") {
		taskQueueCfg.ConsumerGroup = strings.TrimSpace(cfg.TaskQueue.ConsumerGroup)
	}
	if v.IsSet("task_queue.min_partitions") {
		taskQueueCfg.MinPartitions = cfg.TaskQueue.MinPartitions
	}
	if taskQueueCfg.BufferSize <= 0 {
		return fmt.Errorf("task_queue.buffer_size must be greater than 0")
	}
	if taskQueueCfg.MinPartitions < 0 {
		return fmt.Errorf("task_queue.min_partitions must be greater than or equal to 0")
	}
	cfg.TaskQueue = taskQueueCfg
	return nil
}

func defaultWorkerConfig() WorkerConfig {
	return WorkerConfig{
		PollIntervalSeconds: 2.0,
	}
}

func defaultTaskQueueConfig() TaskQueueConfig {
	return TaskQueueConfig{
		Driver:        "memory",
		BufferSize:    1024,
		Topic:         "food-link-analysis-tasks",
		ConsumerGroup: "food-link-workers",
		MinPartitions: 12,
	}
}

func trimExternalConfig(cfg *ExternalConfig) {
	cfg.AppID = strings.TrimSpace(cfg.AppID)
	cfg.Secret = strings.TrimSpace(cfg.Secret)
	cfg.SupabaseURL = strings.TrimSpace(cfg.SupabaseURL)
	cfg.SupabaseKey = strings.TrimSpace(cfg.SupabaseKey)
	cfg.TiandituTK = strings.TrimSpace(cfg.TiandituTK)
	cfg.OfoxAIAPIKey = strings.TrimSpace(cfg.OfoxAIAPIKey)
	cfg.OfoxAIBaseURL = strings.TrimSpace(cfg.OfoxAIBaseURL)
	cfg.Gemini35APIKey = strings.TrimSpace(cfg.Gemini35APIKey)
	cfg.Gemini35BaseURL = strings.TrimSpace(cfg.Gemini35BaseURL)
	cfg.Gemini35Model = strings.TrimSpace(cfg.Gemini35Model)
	cfg.OpenLuxAPIKey = strings.TrimSpace(cfg.OpenLuxAPIKey)
	cfg.OpenLuxBaseURL = strings.TrimRight(strings.TrimSpace(cfg.OpenLuxBaseURL), "/")
	cfg.A6APIKey = strings.TrimSpace(cfg.A6APIKey)
	cfg.A6BaseURL = NormalizeA6BaseURL(cfg.A6BaseURL)
	cfg.LLMProvider = strings.TrimSpace(cfg.LLMProvider)
	cfg.DeepSeekAPIKey = strings.TrimSpace(cfg.DeepSeekAPIKey)
	cfg.DeepSeekBaseURL = strings.TrimSpace(cfg.DeepSeekBaseURL)
	cfg.DeepSeekOfficialAPIKey = strings.TrimSpace(cfg.DeepSeekOfficialAPIKey)
	cfg.DeepSeekOfficialBaseURL = strings.TrimRight(strings.TrimSpace(cfg.DeepSeekOfficialBaseURL), "/")
	cfg.PetChatLLMProvider = strings.ToLower(strings.TrimSpace(cfg.PetChatLLMProvider))
	cfg.PixelAvatarAPIKey = strings.TrimSpace(cfg.PixelAvatarAPIKey)
	cfg.PixelAvatarBaseURL = strings.TrimRight(strings.TrimSpace(cfg.PixelAvatarBaseURL), "/")
	cfg.PixelAvatarModel = strings.TrimSpace(cfg.PixelAvatarModel)
	cfg.DoubaoAPIKey = strings.TrimSpace(cfg.DoubaoAPIKey)
	cfg.DoubaoWebSearchAPIKey = strings.TrimSpace(cfg.DoubaoWebSearchAPIKey)
	cfg.DoubaoBaseURL = strings.TrimSpace(cfg.DoubaoBaseURL)
	cfg.DashScopeAPIKey = strings.TrimSpace(cfg.DashScopeAPIKey)
	cfg.DashScopeBaseURL = strings.TrimSpace(cfg.DashScopeBaseURL)
	cfg.NutritionEmbeddingAPIKey = strings.TrimSpace(cfg.NutritionEmbeddingAPIKey)
	cfg.NutritionEmbeddingBaseURL = strings.TrimRight(strings.TrimSpace(cfg.NutritionEmbeddingBaseURL), "/")
	cfg.NutritionEmbeddingModel = strings.TrimSpace(cfg.NutritionEmbeddingModel)
	// The legacy account endpoint is now read-only. Use the already configured
	// OpenLux endpoint/key as a pair; never forward the old embedding credential
	// to a host named by an upstream error. Explicit non-legacy providers win.
	if cfg.NutritionEmbeddingEnabled && cfg.NutritionEmbeddingBaseURL == "https://yunwu.ai/v1" &&
		cfg.OpenLuxBaseURL == "https://api.openlux.ai/v1" && cfg.OpenLuxAPIKey != "" {
		cfg.NutritionEmbeddingBaseURL = cfg.OpenLuxBaseURL
		cfg.NutritionEmbeddingAPIKey = cfg.OpenLuxAPIKey
		slog.Warn("旧营养向量通道已切换为配置中的 OpenLux 通道", "provider", "openlux", "model", cfg.NutritionEmbeddingModel)
	}
}

func applyPixelAvatarProcessEnvOverrides(cfg *ExternalConfig) {
	if cfg == nil {
		return
	}
	if value := strings.TrimSpace(os.Getenv("PIXEL_AVATAR_API_KEY")); value != "" {
		cfg.PixelAvatarAPIKey = value
	}
	if value := strings.TrimSpace(os.Getenv("PIXEL_AVATAR_BASE_URL")); value != "" {
		cfg.PixelAvatarBaseURL = value
	}
	if value := strings.TrimSpace(os.Getenv("PIXEL_AVATAR_MODEL")); value != "" {
		cfg.PixelAvatarModel = value
	}
}

func trimAppAuthConfig(cfg *AppAuthConfig) {
	cfg.WechatAppID = strings.TrimSpace(cfg.WechatAppID)
	cfg.WechatAppSecret = strings.TrimSpace(cfg.WechatAppSecret)
	cfg.DevelopmentMockWechatCode = strings.TrimSpace(cfg.DevelopmentMockWechatCode)
}

func trimWechatConfig(cfg *WechatConfig) {
	cfg.MiniProgram.AppID = strings.TrimSpace(cfg.MiniProgram.AppID)
	cfg.MiniProgram.AppSecret = strings.TrimSpace(cfg.MiniProgram.AppSecret)
	cfg.MobileApp.AppID = strings.TrimSpace(cfg.MobileApp.AppID)
	cfg.MobileApp.AppSecret = strings.TrimSpace(cfg.MobileApp.AppSecret)
	cfg.MobileApp.DevelopmentMockCode = strings.TrimSpace(cfg.MobileApp.DevelopmentMockCode)
	cfg.Pay.AppPayAppID = strings.TrimSpace(cfg.Pay.AppPayAppID)
	cfg.Pay.AppID = strings.TrimSpace(cfg.Pay.AppID)
	cfg.Pay.MchID = strings.TrimSpace(cfg.Pay.MchID)
	cfg.Pay.NotifyURL = strings.TrimSpace(cfg.Pay.NotifyURL)
	cfg.Pay.OpenAPINotifyURL = strings.TrimSpace(cfg.Pay.OpenAPINotifyURL)
	cfg.Pay.SerialNo = strings.TrimSpace(cfg.Pay.SerialNo)
	cfg.Pay.APIV3Key = strings.TrimSpace(cfg.Pay.APIV3Key)
	cfg.Pay.PrivateKey = strings.TrimSpace(cfg.Pay.PrivateKey)
	cfg.Pay.PublicKey = strings.TrimSpace(cfg.Pay.PublicKey)
	cfg.Pay.ExpirySubscribeTemplateID = strings.TrimSpace(cfg.Pay.ExpirySubscribeTemplateID)
	cfg.Pay.AnalysisSubscribeTemplateID = strings.TrimSpace(cfg.Pay.AnalysisSubscribeTemplateID)
	cfg.XPay.OfferID = strings.TrimSpace(cfg.XPay.OfferID)
	cfg.XPay.AppKey = strings.TrimSpace(cfg.XPay.AppKey)
	cfg.XPay.MessageToken = strings.TrimSpace(cfg.XPay.MessageToken)
}

func trimRedisConfig(cfg *RedisConfig) {
	cfg.Mode = strings.ToLower(strings.TrimSpace(cfg.Mode))
	cfg.URL = strings.TrimSpace(cfg.URL)
	cfg.Password = strings.TrimSpace(cfg.Password)
	cfg.KeyPrefix = strings.Trim(strings.TrimSpace(cfg.KeyPrefix), ":")
	if cfg.Mode == "" {
		cfg.Mode = "auto"
	}
}

func trimSMSConfig(cfg *SMSConfig) {
	cfg.TencentCloudSecretID = strings.TrimSpace(cfg.TencentCloudSecretID)
	cfg.TencentCloudSecretKey = strings.TrimSpace(cfg.TencentCloudSecretKey)
	cfg.TencentCloudRegion = strings.TrimSpace(cfg.TencentCloudRegion)
	cfg.TencentCloudSMSSDKAppID = strings.TrimSpace(cfg.TencentCloudSMSSDKAppID)
	cfg.TencentCloudSMSSignName = strings.TrimSpace(cfg.TencentCloudSMSSignName)
	cfg.TencentCloudSMSVerificationTplID = strings.TrimSpace(cfg.TencentCloudSMSVerificationTplID)
	cfg.MockCode = strings.TrimSpace(cfg.MockCode)
	if cfg.CodeTTLMinutes <= 0 {
		cfg.CodeTTLMinutes = 15
	}
	if cfg.ThrottleSeconds <= 0 {
		cfg.ThrottleSeconds = 30
	}
	if cfg.IPThrottleSeconds <= 0 {
		cfg.IPThrottleSeconds = cfg.ThrottleSeconds
	}
	if cfg.TencentCloudRegion == "" {
		cfg.TencentCloudRegion = "ap-guangzhou"
	}
	if cfg.MockCode == "" {
		cfg.MockCode = "123456"
	}
}

func trimFeedbackBotConfig(cfg *FeedbackBotConfig) {
	cfg.BaseURL = strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	cfg.AuthToken = strings.TrimSpace(cfg.AuthToken)
	cfg.ProjectKey = strings.TrimSpace(cfg.ProjectKey)
	if cfg.ProjectKey == "" {
		cfg.ProjectKey = "foodlink"
	}
	if cfg.TimeoutSeconds < 0 {
		cfg.TimeoutSeconds = 0
	}
}

func trimApolloConfig(cfg *ApolloConfig) {
	cfg.AppID = strings.TrimSpace(cfg.AppID)
	cfg.Cluster = strings.TrimSpace(cfg.Cluster)
	cfg.ConfigServerURL = strings.TrimRight(strings.TrimSpace(cfg.ConfigServerURL), "/")
	cfg.AccessKeySecret = strings.TrimSpace(cfg.AccessKeySecret)
	cfg.BackupConfigPath = strings.TrimSpace(cfg.BackupConfigPath)
	cfg.Label = strings.TrimSpace(cfg.Label)
	cfg.Namespaces = normalizeCSV(cfg.Namespaces)
	if len(cfg.Namespaces) == 0 {
		cfg.Namespaces = []string{"application"}
	}
}

func normalizeCSV(values []string) []string {
	out := []string{}
	for _, value := range values {
		for _, part := range strings.Split(value, ",") {
			part = strings.TrimSpace(part)
			if part != "" {
				out = append(out, part)
			}
		}
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func (c *Config) WechatMiniProgramAppID() string {
	if c == nil {
		return ""
	}
	return firstNonEmpty(c.Wechat.MiniProgram.AppID, c.External.AppID)
}

func (c *Config) WechatMiniProgramAppSecret() string {
	if c == nil {
		return ""
	}
	return firstNonEmpty(c.Wechat.MiniProgram.AppSecret, c.External.Secret)
}

func (c *Config) WechatMobileAppID() string {
	if c == nil {
		return ""
	}
	return firstNonEmpty(c.Wechat.MobileApp.AppID, c.AppAuth.WechatAppID)
}

func (c *Config) WechatMobileAppSecret() string {
	if c == nil {
		return ""
	}
	return firstNonEmpty(c.Wechat.MobileApp.AppSecret, c.AppAuth.WechatAppSecret)
}

func (c *Config) WechatMobileAppDevelopmentMockCode() string {
	if c == nil {
		return ""
	}
	return firstNonEmpty(c.Wechat.MobileApp.DevelopmentMockCode, c.AppAuth.DevelopmentMockWechatCode)
}

func (c *Config) ResolvedWechatPay() WechatPayConfig {
	if c == nil {
		return WechatPayConfig{}
	}
	pay := c.Wechat.Pay
	if pay.AppPayAppID == "" {
		pay.AppPayAppID = c.WechatPay.AppPayAppID
	}
	if pay.AppID == "" {
		pay.AppID = c.WechatPay.AppID
	}
	if pay.MchID == "" {
		pay.MchID = c.WechatPay.MchID
	}
	if pay.NotifyURL == "" {
		pay.NotifyURL = c.WechatPay.NotifyURL
	}
	if pay.OpenAPINotifyURL == "" {
		pay.OpenAPINotifyURL = c.WechatPay.OpenAPINotifyURL
	}
	if pay.SerialNo == "" {
		pay.SerialNo = c.WechatPay.SerialNo
	}
	if pay.APIV3Key == "" {
		pay.APIV3Key = c.WechatPay.APIV3Key
	}
	if pay.APIV2Key == "" {
		pay.APIV2Key = firstNonEmpty(c.WechatPay.APIV2Key, c.WechatPay.LegacyAPIV2Key)
	}
	if pay.PrivateKey == "" {
		pay.PrivateKey = c.WechatPay.PrivateKey
	}
	if pay.PublicKey == "" {
		pay.PublicKey = c.WechatPay.PublicKey
	}
	if pay.PapaySignNotifyURL == "" {
		pay.PapaySignNotifyURL = firstNonEmpty(c.WechatPay.PapaySignNotifyURL, c.WechatPay.LegacyPapaySignNotifyURL)
	}
	if pay.PapayPayNotifyURL == "" {
		pay.PapayPayNotifyURL = firstNonEmpty(c.WechatPay.PapayPayNotifyURL, c.WechatPay.LegacyPapayPayNotifyURL)
	}
	if pay.ExpirySubscribeTemplateID == "" {
		pay.ExpirySubscribeTemplateID = c.WechatPay.ExpirySubscribeTemplateID
	}
	if pay.AnalysisSubscribeTemplateID == "" {
		pay.AnalysisSubscribeTemplateID = c.WechatPay.AnalysisSubscribeTemplateID
	}
	return pay
}

func (c *Config) ListenAddr() string {
	return fmt.Sprintf("%s:%d", c.App.Host, c.App.Port)
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("push.enabled", false)
	v.SetDefault("push.expo_project_id", "454db191-c9ba-42f1-a486-f42535774c3b")
	v.SetDefault("push.expo_access_token", "")
	v.SetDefault("push.honor.enabled", false)
	v.SetDefault("push.honor.app_id", "")
	v.SetDefault("push.honor.client_id", "")
	v.SetDefault("push.honor.client_secret", "")
	v.SetDefault("app.name", "food_link-backend")
	v.SetDefault("app.env", "development")
	v.SetDefault("app.host", "0.0.0.0")
	v.SetDefault("app.port", 3010)
	v.SetDefault("log.level", "info")
	v.SetDefault("log.format", "json")
	v.SetDefault("log.output", "stdout")
	v.SetDefault("log.file_path", "logs/food-link-backend.log")
	v.SetDefault("database.driver", "postgres")
	v.SetDefault("database.port", 5432)
	v.SetDefault("database.sslmode", "disable")
	v.SetDefault("database.schema", "public")
	v.SetDefault("jwt.access_token_ttl_seconds", int64(36525*24*60*60))
	v.SetDefault("jwt.refresh_token_ttl_seconds", int64(36525*24*60*60))
	v.SetDefault("app_auth.development_mock_login", true)
	v.SetDefault("app_auth.development_mock_wechat_code", "expo-go-dev-wechat-code")
	v.SetDefault("wechat.mobile_app.development_mock_code", "expo-go-dev-wechat-code")
	v.SetDefault("redis.mode", "auto")
	v.SetDefault("redis.key_prefix", "food_link")
	v.SetDefault("sms.tencentcloud_region", "ap-guangzhou")
	v.SetDefault("sms.mock_enabled", false)
	v.SetDefault("sms.mock_code", "123456")
	v.SetDefault("sms.code_ttl_minutes", 15)
	v.SetDefault("sms.throttle_seconds", 30)
	v.SetDefault("sms.ip_throttle_seconds", 30)
	v.SetDefault("otel.enabled", false)
	v.SetDefault("otel.traces_enabled", true)
	v.SetDefault("otel.metrics_enabled", true)
	v.SetDefault("otel.insecure", true)
	v.SetDefault("otel.metric_export_interval_seconds", 15.0)
	v.SetDefault("worker.poll_interval_seconds", 2.0)
	v.SetDefault("task_queue.driver", "memory")
	v.SetDefault("task_queue.buffer_size", 1024)
	v.SetDefault("task_queue.topic", "food-link-analysis-tasks")
	v.SetDefault("task_queue.consumer_group", "food-link-workers")
	v.SetDefault("feedback_bot.enabled", false)
	v.SetDefault("feedback_bot.project_key", "foodlink")
	v.SetDefault("feedback_bot.timeout_seconds", 5)
	v.SetDefault("external.nutrition_embedding_enabled", false)
	v.SetDefault("external.qwen38_ordinary_traffic_percent", 0)
	v.SetDefault("external.qwen38_precision_traffic_percent", 20)
	v.SetDefault("external.openlux_base_url", "https://api.openlux.ai/v1")
	v.SetDefault("external.a6_base_url", DefaultA6BaseURL)
	v.SetDefault("external.wanjie_relay_enabled", true)
	v.SetDefault("external.vision_routing.balanced_routing_enabled", true)
	v.SetDefault("external.vision_routing.response_wait_seconds", 45)
	v.SetDefault("external.vision_routing.a6_shadow_percent", 10)
	v.SetDefault("external.vision_routing.shadow_max_concurrent", 2)
	v.SetDefault("external.vision_routing.shadow_timeout_seconds", 35)
	v.SetDefault("external.vision_routing.cost_routing_enabled", false)
	v.SetDefault("external.vision_routing.a6_approved_models", []string{})
	v.SetDefault("external.vision_routing.a6_independent_upstream", false)
	v.SetDefault("external.vision_routing.hedge_min_seconds", 3)
	v.SetDefault("external.vision_routing.hedge_max_seconds", 6)
	v.SetDefault("external.vision_routing.third_hedge_seconds", 10)
	v.SetDefault("external.vision_routing.overall_timeout_seconds", 35)
	v.SetDefault("external.vision_routing.circuit_failures", 3)
	v.SetDefault("external.vision_routing.circuit_cooldown_seconds", 60)
	v.SetDefault("external.vision_routing.uncertain_review_enabled", false)
	v.SetDefault("external.vision_routing.ordinary_image_model", "gemini-3-flash-preview")
	v.SetDefault("external.vision_routing.ordinary_hedge_seconds", 0)
	v.SetDefault("external.vision_routing.precision_flow", "legacy")
	v.SetDefault("external.vision_routing.precision_ordinary_model", "gemini-4-hydrogen")
	v.SetDefault("external.vision_routing.precision_ordinary_hedge_seconds", 45)
	v.SetDefault("external.openlux_ordinary_gemini_traffic_percent", 50)
	v.SetDefault("external.openlux_precision_gemini_traffic_percent", 50)
	v.SetDefault("external.nutrition_embedding_base_url", "https://yunwu.ai/v1")
	v.SetDefault("external.nutrition_embedding_model", "text-embedding-3-large")
	v.SetDefault("external.nutrition_embedding_dimensions", 1024)
	v.SetDefault("external.pixel_avatar_base_url", "https://maas-openapi.wanjiedata.com/api/v1")
	v.SetDefault("external.pixel_avatar_model", "gpt-image-2-pool")
	v.SetDefault("ai_usage_pricing.default_text_model", "deepseek-v4-pro")
	v.SetDefault("ai_usage_pricing.credits_per_cny", 25.0)
	v.SetDefault("ai_usage_pricing.usd_to_cny", 7.25)
	v.SetDefault("ai_usage_pricing.cost_multiplier", 3.0)
	v.SetDefault("ai_usage_pricing.minimum_credits", 1)
	v.SetDefault("ai_usage_pricing.maximum_credits_per_request", 20)
	v.SetDefault("ai_usage_pricing.input_usd_per_million_tokens", 0.435)
	v.SetDefault("ai_usage_pricing.output_usd_per_million_tokens", 0.87)
	v.SetDefault("ai_usage_pricing.cached_input_usd_per_million_tokens", 0.435)
	v.SetDefault("ai_usage_pricing.pricing_source", "default:pet-chat-2026-06")
	// Apollo bootstrap defaults keep apollo-config.yaml focused on values that
	// differ per deployment. Add fields to the YAML only when an environment
	// needs to override these.
	v.SetDefault("apollo.app_id", "food-link")
	v.SetDefault("apollo.cluster", "dev")
	v.SetDefault("apollo.namespaces", []string{"application"})
	v.SetDefault("apollo.enable_backup", true)
	v.SetDefault("apollo.backup_config_path", "logs/apollo-cache")
	v.SetDefault("apollo.must_start", true)
	v.SetDefault("apollo.sync_timeout_seconds", 5)
}

func bindLegacyEnv(v *viper.Viper) {
	_ = v.BindEnv("push.enabled", "PUSH_ENABLED")
	_ = v.BindEnv("push.expo_project_id", "PUSH_EXPO_PROJECT_ID")
	_ = v.BindEnv("push.expo_access_token", "PUSH_EXPO_ACCESS_TOKEN")
	_ = v.BindEnv("push.honor.enabled", "PUSH_HONOR_ENABLED")
	_ = v.BindEnv("push.honor.app_id", "PUSH_HONOR_APP_ID")
	_ = v.BindEnv("push.honor.client_id", "PUSH_HONOR_CLIENT_ID")
	_ = v.BindEnv("push.honor.client_secret", "PUSH_HONOR_CLIENT_SECRET")
	_ = v.BindEnv("app.port", "PORT")
	_ = v.BindEnv("app.diet_decision_version", "FOODLINK_DIET_DECISION_VERSION")
	_ = v.BindEnv("external.appid", "APPID")
	_ = v.BindEnv("external.secret", "SECRET")
	_ = v.BindEnv("wechat.mini_program.app_id", "WECHAT_MINI_PROGRAM_APP_ID", "WECHAT_MINIPROGRAM_APP_ID")
	_ = v.BindEnv("wechat.mini_program.app_secret", "WECHAT_MINI_PROGRAM_APP_SECRET", "WECHAT_MINIPROGRAM_APP_SECRET")
	_ = v.BindEnv("wechat.mobile_app.app_id", "WECHAT_MOBILE_APP_ID")
	_ = v.BindEnv("wechat.mobile_app.app_secret", "WECHAT_MOBILE_APP_SECRET")
	_ = v.BindEnv("wechat.mobile_app.development_mock_code", "WECHAT_MOBILE_APP_DEVELOPMENT_MOCK_CODE")
	_ = v.BindEnv("app_auth.wechat_app_id", "APP_WECHAT_APP_ID", "WECHAT_OPEN_APP_ID")
	_ = v.BindEnv("app_auth.wechat_app_secret", "APP_WECHAT_APP_SECRET", "WECHAT_OPEN_APP_SECRET")
	_ = v.BindEnv("app_auth.development_mock_login", "APP_AUTH_DEVELOPMENT_MOCK_LOGIN")
	_ = v.BindEnv("app_auth.development_mock_wechat_code", "APP_AUTH_DEVELOPMENT_MOCK_WECHAT_CODE")
	_ = v.BindEnv("jwt.secret", "JWT_SECRET_KEY")
	_ = v.BindEnv("external.supabase_url", "SUPABASE_URL")
	_ = v.BindEnv("external.supabase_service_role_key", "SUPABASE_SERVICE_ROLE_KEY")
	_ = v.BindEnv("external.tianditu_tk", "TIANDITU_TK")
	_ = v.BindEnv("external.ofoxai_api_key", "OFOXAI_API_KEY")
	_ = v.BindEnv("external.ofoxai_base_url", "OFOXAI_BASE_URL", "OFOX_BASE_URL")
	_ = v.BindEnv("external.gemini35_api_key", "GEMINI35_API_KEY")
	_ = v.BindEnv("external.gemini35_base_url", "GEMINI35_BASE_URL")
	_ = v.BindEnv("external.gemini35_model", "GEMINI35_MODEL")
	_ = v.BindEnv("external.openlux_api_key", "OPENLUX_API_KEY")
	_ = v.BindEnv("external.openlux_base_url", "OPENLUX_BASE_URL")
	_ = v.BindEnv("external.a6_api_key", "A6_API_KEY")
	_ = v.BindEnv("external.a6_base_url", "A6_BASE_URL")
	_ = v.BindEnv("external.openlux_ordinary_gemini_traffic_percent", "OPENLUX_ORDINARY_GEMINI_TRAFFIC_PERCENT")
	_ = v.BindEnv("external.openlux_precision_gemini_traffic_percent", "OPENLUX_PRECISION_GEMINI_TRAFFIC_PERCENT")
	_ = v.BindEnv("external.llm_provider", "LLM_PROVIDER")
	_ = v.BindEnv("external.deepseek_api_key", "DEEPSEEK_API_KEY")
	_ = v.BindEnv("external.deepseek_base_url", "DEEPSEEK_BASE_URL")
	_ = v.BindEnv("external.deepseek_official_api_key", "DEEPSEEK_OFFICIAL_API_KEY")
	_ = v.BindEnv("external.deepseek_official_base_url", "DEEPSEEK_OFFICIAL_BASE_URL")
	_ = v.BindEnv("external.pet_chat_llm_provider", "PET_CHAT_LLM_PROVIDER")
	_ = v.BindEnv("external.pixel_avatar_api_key", "PIXEL_AVATAR_API_KEY")
	_ = v.BindEnv("external.pixel_avatar_base_url", "PIXEL_AVATAR_BASE_URL")
	_ = v.BindEnv("external.pixel_avatar_model", "PIXEL_AVATAR_MODEL")
	_ = v.BindEnv("external.doubao_api_key", "DOUBAO_API_KEY")
	_ = v.BindEnv("external.doubao_web_search_api_key", "DOUBAO_WEB_SEARCH_API_KEY")
	_ = v.BindEnv("external.doubao_base_url", "DOUBAO_BASE_URL")
	_ = v.BindEnv("external.dashscope_api_key", "DASHSCOPE_API_KEY")
	_ = v.BindEnv("external.dashscope_base_url", "DASHSCOPE_BASE_URL")
	_ = v.BindEnv("external.qwen38_ordinary_traffic_percent", "QWEN38_ORDINARY_TRAFFIC_PERCENT")
	_ = v.BindEnv("external.qwen38_precision_traffic_percent", "QWEN38_PRECISION_TRAFFIC_PERCENT")
	_ = v.BindEnv("external.nutrition_embedding_enabled", "NUTRITION_EMBEDDING_ENABLED")
	_ = v.BindEnv("external.nutrition_embedding_api_key", "NUTRITION_EMBEDDING_API_KEY")
	_ = v.BindEnv("external.nutrition_embedding_base_url", "NUTRITION_EMBEDDING_BASE_URL")
	_ = v.BindEnv("external.nutrition_embedding_model", "NUTRITION_EMBEDDING_MODEL")
	_ = v.BindEnv("external.nutrition_embedding_dimensions", "NUTRITION_EMBEDDING_DIMENSIONS")
	_ = v.BindEnv("wechat.pay.app_pay_app_id", "WECHAT_PAY_APP_PAY_APP_ID")
	_ = v.BindEnv("wechat.pay.app_id", "WECHAT_PAY_APP_ID")
	_ = v.BindEnv("wechat.pay.mchid", "WECHAT_PAY_MCHID")
	_ = v.BindEnv("wechat.pay.notify_url", "WECHAT_PAY_NOTIFY_URL")
	_ = v.BindEnv("wechat.pay.open_api_notify_url", "WECHAT_PAY_OPEN_API_NOTIFY_URL")
	_ = v.BindEnv("wechat.pay.serial_no", "WECHAT_PAY_SERIAL_NO")
	_ = v.BindEnv("wechat.pay.api_v3_key", "WECHAT_PAY_API_V3_KEY")
	_ = v.BindEnv("wechat.pay.api_v2_key", "WECHAT_PAY_API_V2_KEY")
	_ = v.BindEnv("wechat.pay.private_key", "WECHAT_PAY_PRIVATE_KEY")
	_ = v.BindEnv("wechat.pay.public_key", "WECHAT_PAY_PUBLIC_KEY")
	_ = v.BindEnv("wechat.pay.papay_sign_notify_url", "WECHAT_PAY_PAPAY_SIGN_NOTIFY_URL")
	_ = v.BindEnv("wechat.pay.papay_pay_notify_url", "WECHAT_PAY_PAPAY_PAY_NOTIFY_URL")
	_ = v.BindEnv("wechat.pay.expiry_subscribe_template_id", "EXPIRY_SUBSCRIBE_TEMPLATE_ID")
	_ = v.BindEnv("wechat.pay.analysis_subscribe_template_id", "ANALYSIS_SUBSCRIBE_TEMPLATE_ID")
	_ = v.BindEnv("wechat.xpay.offer_id", "WECHAT_XPAY_OFFER_ID")
	_ = v.BindEnv("wechat.xpay.app_key", "WECHAT_XPAY_APP_KEY")
	_ = v.BindEnv("wechat.xpay.sandbox", "WECHAT_XPAY_SANDBOX")
	_ = v.BindEnv("wechat.xpay.message_token", "WECHAT_XPAY_MESSAGE_TOKEN")
	_ = v.BindEnv("wechat.content_security.message_token", "WECHAT_CONTENT_SECURITY_MESSAGE_TOKEN")
	_ = v.BindEnv("wechat.content_security.encoding_aes_key", "WECHAT_CONTENT_SECURITY_ENCODING_AES_KEY")
	_ = v.BindEnv("wechat_pay.app_pay_app_id", "WECHAT_PAY_APP_PAY_APP_ID")
	_ = v.BindEnv("wechat_pay.app_id", "WECHAT_PAY_APP_ID")
	_ = v.BindEnv("wechat_pay.mchid", "WECHAT_PAY_MCHID")
	_ = v.BindEnv("wechat_pay.notify_url", "WECHAT_PAY_NOTIFY_URL")
	_ = v.BindEnv("wechat_pay.open_api_notify_url", "WECHAT_PAY_OPEN_API_NOTIFY_URL")
	_ = v.BindEnv("wechat_pay.serial_no", "WECHAT_PAY_SERIAL_NO")
	_ = v.BindEnv("wechat_pay.api_v3_key", "WECHAT_PAY_API_V3_KEY")
	_ = v.BindEnv("wechat_pay.api_v2_key", "WECHAT_PAY_API_V2_KEY")
	_ = v.BindEnv("wechat_pay.private_key", "WECHAT_PAY_PRIVATE_KEY")
	_ = v.BindEnv("wechat_pay.public_key", "WECHAT_PAY_PUBLIC_KEY")
	_ = v.BindEnv("wechat_pay.papay_sign_notify_url", "WECHAT_PAY_PAPAY_SIGN_NOTIFY_URL")
	_ = v.BindEnv("wechat_pay.papay_pay_notify_url", "WECHAT_PAY_PAPAY_PAY_NOTIFY_URL")
	_ = v.BindEnv("wechat_pay.expiry_subscribe_template_id", "EXPIRY_SUBSCRIBE_TEMPLATE_ID")
	_ = v.BindEnv("wechat_pay.analysis_subscribe_template_id", "ANALYSIS_SUBSCRIBE_TEMPLATE_ID")
	_ = v.BindEnv("storage.cos_region", "COS_REGION")
	_ = v.BindEnv("storage.cos_secret_id", "COS_SECRET_ID")
	_ = v.BindEnv("storage.cos_secret_key", "COS_SECRET_KEY")
	_ = v.BindEnv("storage.food_images_bucket", "COS_FOOD_IMAGES_BUCKET")
	_ = v.BindEnv("storage.health_reports_bucket", "COS_HEALTH_REPORTS_BUCKET")
	_ = v.BindEnv("storage.user_avatars_bucket", "COS_USER_AVATARS_BUCKET")
	_ = v.BindEnv("storage.icon_bucket", "COS_ICON_BUCKET")
	_ = v.BindEnv("storage.food_images_cdn_base_url", "CDN_FOOD_IMAGES_BASE_URL")
	_ = v.BindEnv("storage.user_avatars_cdn_base_url", "CDN_USER_AVATARS_BASE_URL")
	_ = v.BindEnv("storage.health_reports_cdn_base_url", "CDN_HEALTH_REPORTS_BASE_URL")
	_ = v.BindEnv("storage.icon_cdn_base_url", "CDN_ICON_BASE_URL")
	_ = v.BindEnv("database.host", "POSTGRESQL_HOST")
	_ = v.BindEnv("database.port", "POSTGRESQL_PORT")
	_ = v.BindEnv("database.user", "POSTGRESQL_USER")
	_ = v.BindEnv("database.password", "POSTGRESQL_PASSWORD")
	_ = v.BindEnv("database.name", "POSTGRESQL_DATABASE")
	_ = v.BindEnv("feishu.feedback_webhook_url", "FEISHU_FEEDBACK_WEBHOOK_URL")
	_ = v.BindEnv("feishu.feedback_webhook_secret", "FEISHU_FEEDBACK_WEBHOOK_SECRET")
	_ = v.BindEnv("feishu.report_webhook_url", "FEISHU_REPORT_WEBHOOK_URL")
	_ = v.BindEnv("feishu.report_webhook_secret", "FEISHU_REPORT_WEBHOOK_SECRET")
	_ = v.BindEnv("feedback_bot.enabled", "FEEDBACK_BOT_ENABLED")
	_ = v.BindEnv("feedback_bot.base_url", "FEEDBACK_BOT_BASE_URL")
	_ = v.BindEnv("feedback_bot.auth_token", "FEEDBACK_BOT_AUTH_TOKEN")
	_ = v.BindEnv("feedback_bot.project_key", "FEEDBACK_BOT_PROJECT_KEY")
	_ = v.BindEnv("feedback_bot.timeout_seconds", "FEEDBACK_BOT_TIMEOUT_SECONDS")
}
