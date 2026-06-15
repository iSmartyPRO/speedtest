package domain

import (
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleAdmin    Role = "administrator"
	RoleOperator Role = "operator"
	RoleViewer   Role = "viewer"
	RoleUser     Role = "user"
)

type User struct {
	ID                  uuid.UUID `json:"id"`
	Email               string    `json:"email"`
	PasswordHash        string    `json:"-"`
	DisplayName         string    `json:"display_name"`
	FirstName           string    `json:"first_name"`
	LastName            string    `json:"last_name"`
	Phone               string    `json:"phone"`
	Department          string    `json:"department"`
	Position            string    `json:"position"`
	Notes               string    `json:"notes"`
	WhatsAppAuthEnabled bool      `json:"whatsapp_auth_enabled"`
	Role                Role      `json:"role"`
	IsActive            bool      `json:"is_active"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type TestResult struct {
	ID           uuid.UUID  `json:"id"`
	UserID       *uuid.UUID `json:"user_id,omitempty"`
	DownloadMbps float64    `json:"download_mbps"`
	UploadMbps   float64    `json:"upload_mbps"`
	PingMs       float64    `json:"ping_ms"`
	JitterMs     float64    `json:"jitter_ms"`
	PacketLoss   float64    `json:"packet_loss"`
	DownloadAvgMbps    float64 `json:"download_avg_mbps,omitempty"`
	DownloadMinMbps    float64 `json:"download_min_mbps,omitempty"`
	DownloadMaxMbps    float64 `json:"download_max_mbps,omitempty"`
	DownloadMedianMbps float64 `json:"download_median_mbps,omitempty"`
	DownloadStability  int     `json:"download_stability,omitempty"`
	UploadAvgMbps      float64 `json:"upload_avg_mbps,omitempty"`
	UploadMinMbps      float64 `json:"upload_min_mbps,omitempty"`
	UploadMaxMbps      float64 `json:"upload_max_mbps,omitempty"`
	UploadMedianMbps   float64 `json:"upload_median_mbps,omitempty"`
	UploadStability    int     `json:"upload_stability,omitempty"`
	PingMinMs          float64 `json:"ping_min_ms,omitempty"`
	PingMaxMs          float64 `json:"ping_max_ms,omitempty"`
	PingMedianMs         float64 `json:"ping_median_ms,omitempty"`
	ClientIP     string    `json:"client_ip"`
	ClientIPv6   string    `json:"client_ipv6,omitempty"`
	UserAgent    string    `json:"user_agent"`
	Browser      string    `json:"browser"`
	OS           string    `json:"os"`
	ASN          string    `json:"asn,omitempty"`
	ISP          string    `json:"isp,omitempty"`
	Location     string    `json:"location,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

type Setting struct {
	Key         string    `json:"key"`
	Value       string    `json:"value"`
	Description string    `json:"description,omitempty"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type WhatsAppIntegration struct {
	Enabled     bool   `json:"enabled"`
	AuthEnabled bool   `json:"auth_enabled"`
	URL         string `json:"url"`
	APIKey      string `json:"api_key"`
}

type SMTPIntegration struct {
	Enabled     bool   `json:"enabled"`
	AuthEnabled bool   `json:"auth_enabled"`
	Host        string `json:"host"`
	Port        string `json:"port"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	From        string `json:"from"`
	TLS         bool   `json:"tls"`
}

type TelegramIntegration struct {
	Enabled     bool   `json:"enabled"`
	AuthEnabled bool   `json:"auth_enabled"`
	BotToken    string `json:"bot_token"`
	ChatID      string `json:"chat_id"`
}

type AuthMethods struct {
	Password bool `json:"password"`
	EmailOTP bool `json:"email_otp"`
	WhatsApp bool `json:"whatsapp"`
}

type AuthSettings struct {
	PasswordEnabled     bool   `json:"password_enabled"`
	OTPTTLMinutes       int    `json:"otp_ttl_minutes"`
	MagicLinkTTLMinutes int    `json:"magic_link_ttl_minutes"`
	AppURL              string `json:"app_url"`
}

type IntegrationsConfig struct {
	WhatsApp WhatsAppIntegration `json:"whatsapp"`
	SMTP     SMTPIntegration     `json:"smtp"`
	Telegram TelegramIntegration `json:"telegram"`
}

type IntegrationTestRequest struct {
	Type   string             `json:"type"`
	Config IntegrationsConfig `json:"config"`
	Target string             `json:"target,omitempty"`
}

type IntegrationTestResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type LocaleInfo struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	NativeName string `json:"native_name"`
}

type LocalesConfig struct {
	Enabled       []string `json:"enabled"`
	Order         []string `json:"order"`
	DefaultMode   string   `json:"default_mode"`
	DefaultLocale string   `json:"default_locale"`
}

type LocalesPublic struct {
	Locales       []LocaleInfo `json:"locales"`
	DefaultMode   string       `json:"default_mode"`
	DefaultLocale string       `json:"default_locale"`
}

type AuditLog struct {
	ID        uuid.UUID  `json:"id"`
	UserID    *uuid.UUID `json:"user_id,omitempty"`
	Action    string     `json:"action"`
	Details   string     `json:"details"`
	IPAddress string     `json:"ip_address"`
	CreatedAt time.Time  `json:"created_at"`
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

type ClientInfo struct {
	IP           string `json:"ip"`
	IPv6         string `json:"ipv6,omitempty"`
	UserAgent    string `json:"user_agent"`
	Browser      string `json:"browser"`
	BrowserKey   string `json:"browser_key"`
	OS           string `json:"os"`
	OSKey        string `json:"os_key"`
	ASN          string `json:"asn,omitempty"`
	ISP          string `json:"isp,omitempty"`
	Location     string `json:"location,omitempty"`
	CountryCode  string `json:"country_code,omitempty"`
	CountryName  string `json:"country_name,omitempty"`
	NetworkName  string `json:"network_name,omitempty"`
	NetworkIcon  string `json:"network_icon,omitempty"`
	IsCustomNet  bool   `json:"is_custom_network,omitempty"`
}

type IPNetwork struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	CIDR        string    `json:"cidr"`
	Description string    `json:"description,omitempty"`
	CountryCode string    `json:"country_code,omitempty"`
	ASN         string    `json:"asn,omitempty"`
	ISP         string    `json:"isp,omitempty"`
	Location    string    `json:"location,omitempty"`
	IconPath    string    `json:"icon_path,omitempty"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type IPGeoData struct {
	IPAddress   string     `json:"ip_address"`
	CountryCode string     `json:"country_code,omitempty"`
	CountryName string     `json:"country_name,omitempty"`
	City        string     `json:"city,omitempty"`
	ASN         string     `json:"asn,omitempty"`
	ISP         string     `json:"isp,omitempty"`
	NetworkID   *uuid.UUID `json:"network_id,omitempty"`
	Source      string     `json:"source"`
	LookupCount int        `json:"lookup_count"`
	FirstSeen   time.Time  `json:"first_seen"`
	LastSeen    time.Time  `json:"last_seen"`
}

type Statistics struct {
	TotalTests      int64   `json:"total_tests"`
	TotalUsers      int64   `json:"total_users"`
	AvgDownloadMbps float64 `json:"avg_download_mbps"`
	AvgUploadMbps   float64 `json:"avg_upload_mbps"`
	AvgPingMs       float64 `json:"avg_ping_ms"`
	TestsToday      int64   `json:"tests_today"`
}

type ResultShare struct {
	ID           uuid.UUID  `json:"id"`
	TestResultID uuid.UUID  `json:"test_result_id"`
	Token        string     `json:"token"`
	CreatedBy    *uuid.UUID `json:"created_by,omitempty"`
	ExpiresAt    time.Time  `json:"expires_at"`
	CreatedAt    time.Time  `json:"created_at"`
}

type ShareLink struct {
	Token        string    `json:"token"`
	ExpiresAt    time.Time `json:"expires_at"`
	TestResultID uuid.UUID `json:"test_result_id"`
}

type SharedResult struct {
	Result    TestResult `json:"result"`
	ExpiresAt time.Time  `json:"expires_at"`
	SharedAt  time.Time  `json:"shared_at"`
}

const (
	SettingShareTTLDays = "share.ttl_days"
	DefaultShareTTLDays = 10
)

func (r Role) CanManageUsers() bool {
	return r == RoleAdmin || r == RoleOperator
}

func (r Role) CanViewAdmin() bool {
	return r == RoleAdmin || r == RoleOperator || r == RoleViewer
}

func (r Role) IsAdmin() bool {
	return r == RoleAdmin
}
