package service

import (
	"context"
	"fmt"
	"strings"

	"speedtest/internal/domain"
	"speedtest/internal/repository"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserUpdateInput struct {
	Email               string
	DisplayName         string
	FirstName           string
	LastName            string
	Phone               string
	Department          string
	Position            string
	Notes               string
	WhatsAppAuthEnabled *bool
	Role                domain.Role
	IsActive            *bool
	Password            string
}

type UserService struct {
	users *repository.UserRepository
	audit *repository.AuditRepository
}

func NewUserService(users *repository.UserRepository, audit *repository.AuditRepository) *UserService {
	return &UserService{users: users, audit: audit}
}

func (s *UserService) GetProfile(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return s.users.GetByID(ctx, id)
}

func (s *UserService) UpdateProfile(ctx context.Context, id uuid.UUID, displayName, firstName, lastName, phone string) (*domain.User, error) {
	user, err := s.users.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	user.DisplayName = displayName
	user.FirstName = firstName
	user.LastName = lastName
	user.Phone = NormalizePhone(phone)
	if err := s.users.Update(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) ListUsers(ctx context.Context, limit, offset int) ([]domain.User, error) {
	return s.users.List(ctx, limit, offset)
}

func (s *UserService) CreateUser(ctx context.Context, actor *domain.User, input UserUpdateInput, ip string) (*domain.User, error) {
	if input.Email == "" {
		return nil, fmt.Errorf("email required")
	}
	password := input.Password
	if password == "" {
		password = uuid.New().String()
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	displayName := input.DisplayName
	if displayName == "" {
		displayName = strings.TrimSpace(input.FirstName + " " + input.LastName)
	}
	user := &domain.User{
		Email:               input.Email,
		PasswordHash:        string(hash),
		DisplayName:         displayName,
		FirstName:           input.FirstName,
		LastName:            input.LastName,
		Phone:               NormalizePhone(input.Phone),
		Department:          input.Department,
		Position:            input.Position,
		Notes:               input.Notes,
		WhatsAppAuthEnabled: input.WhatsAppAuthEnabled != nil && *input.WhatsAppAuthEnabled,
		Role:                input.Role,
		IsActive:            true,
	}
	if input.IsActive != nil {
		user.IsActive = *input.IsActive
	}
	if user.Role == "" {
		user.Role = domain.RoleUser
	}
	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}
	_ = s.audit.Create(ctx, &domain.AuditLog{
		UserID:    &actor.ID,
		Action:    "user_create",
		Details:   "created user " + user.Email,
		IPAddress: ip,
	})
	return user, nil
}

func (s *UserService) UpdateUser(ctx context.Context, actor *domain.User, id uuid.UUID, input UserUpdateInput, ip string) (*domain.User, error) {
	user, err := s.users.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if input.Email != "" {
		user.Email = input.Email
	}
	if input.DisplayName != "" {
		user.DisplayName = input.DisplayName
	}
	user.FirstName = input.FirstName
	user.LastName = input.LastName
	user.Phone = NormalizePhone(input.Phone)
	user.Department = input.Department
	user.Position = input.Position
	user.Notes = input.Notes
	if input.WhatsAppAuthEnabled != nil {
		user.WhatsAppAuthEnabled = *input.WhatsAppAuthEnabled
	}
	if input.Role != "" {
		user.Role = input.Role
	}
	if input.IsActive != nil {
		user.IsActive = *input.IsActive
	}
	if err := s.users.Update(ctx, user); err != nil {
		return nil, err
	}
	if input.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		if err := s.users.UpdatePassword(ctx, id, string(hash)); err != nil {
			return nil, err
		}
	}
	_ = s.audit.Create(ctx, &domain.AuditLog{
		UserID:    &actor.ID,
		Action:    "user_update",
		Details:   "updated user " + user.Email,
		IPAddress: ip,
	})
	return user, nil
}

func (s *UserService) DeleteUser(ctx context.Context, actor *domain.User, id uuid.UUID, ip string) error {
	user, err := s.users.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if err := s.users.Delete(ctx, id); err != nil {
		return err
	}
	_ = s.audit.Create(ctx, &domain.AuditLog{
		UserID:    &actor.ID,
		Action:    "user_delete",
		Details:   "deleted user " + user.Email,
		IPAddress: ip,
	})
	return nil
}

type SpeedTestService struct {
	tests *repository.TestRepository
}

func NewSpeedTestService(tests *repository.TestRepository) *SpeedTestService {
	return &SpeedTestService{tests: tests}
}

func (s *SpeedTestService) SaveResult(ctx context.Context, result *domain.TestResult) error {
	return s.tests.Create(ctx, result)
}

func (s *SpeedTestService) GetHistory(ctx context.Context, userID uuid.UUID, limit, offset int) ([]domain.TestResult, error) {
	return s.tests.ListByUser(ctx, userID, limit, offset)
}

func (s *SpeedTestService) GetAllHistory(ctx context.Context, limit, offset int) ([]domain.TestResult, error) {
	return s.tests.ListAll(ctx, limit, offset)
}

func (s *SpeedTestService) ExportCSV(ctx context.Context, userID *uuid.UUID, limit int) (string, error) {
	var tests []domain.TestResult
	var err error
	if userID != nil {
		tests, err = s.tests.ListByUser(ctx, *userID, limit, 0)
	} else {
		tests, err = s.tests.ListAll(ctx, limit, 0)
	}
	if err != nil {
		return "", err
	}
	csv := "id,download_mbps,download_avg_mbps,download_min_mbps,download_max_mbps,download_median_mbps,download_stability," +
		"upload_mbps,upload_avg_mbps,upload_min_mbps,upload_max_mbps,upload_median_mbps,upload_stability," +
		"ping_ms,ping_min_ms,ping_max_ms,ping_median_ms,jitter_ms,packet_loss,client_ip,created_at\n"
	for _, t := range tests {
		csv += strings.Join([]string{
			t.ID.String(),
			fmt.Sprintf("%.2f", t.DownloadMbps),
			fmt.Sprintf("%.2f", t.DownloadAvgMbps),
			fmt.Sprintf("%.2f", t.DownloadMinMbps),
			fmt.Sprintf("%.2f", t.DownloadMaxMbps),
			fmt.Sprintf("%.2f", t.DownloadMedianMbps),
			fmt.Sprintf("%d", t.DownloadStability),
			fmt.Sprintf("%.2f", t.UploadMbps),
			fmt.Sprintf("%.2f", t.UploadAvgMbps),
			fmt.Sprintf("%.2f", t.UploadMinMbps),
			fmt.Sprintf("%.2f", t.UploadMaxMbps),
			fmt.Sprintf("%.2f", t.UploadMedianMbps),
			fmt.Sprintf("%d", t.UploadStability),
			fmt.Sprintf("%.2f", t.PingMs),
			fmt.Sprintf("%.2f", t.PingMinMs),
			fmt.Sprintf("%.2f", t.PingMaxMs),
			fmt.Sprintf("%.2f", t.PingMedianMs),
			fmt.Sprintf("%.2f", t.JitterMs),
			fmt.Sprintf("%.2f", t.PacketLoss),
			t.ClientIP,
			t.CreatedAt.Format("2006-01-02T15:04:05Z"),
		}, ",") + "\n"
	}
	return csv, nil
}

type AdminService struct {
	users    *repository.UserRepository
	tests    *repository.TestRepository
	settings *repository.SettingRepository
	audit    *repository.AuditRepository
}

func NewAdminService(users *repository.UserRepository, tests *repository.TestRepository, settings *repository.SettingRepository, audit *repository.AuditRepository) *AdminService {
	return &AdminService{users: users, tests: tests, settings: settings, audit: audit}
}

func (s *AdminService) Dashboard(ctx context.Context) (*domain.Statistics, error) {
	stats, err := s.tests.Statistics(ctx)
	if err != nil {
		return nil, err
	}
	userCount, err := s.users.Count(ctx)
	if err != nil {
		return nil, err
	}
	stats.TotalUsers = userCount
	return stats, nil
}

func (s *AdminService) GetSettings(ctx context.Context) ([]domain.Setting, error) {
	return s.settings.GetAll(ctx)
}

func (s *AdminService) UpdateSetting(ctx context.Context, actor *domain.User, key, value, description, ip string) error {
	if err := s.settings.Upsert(ctx, &domain.Setting{
		Key: key, Value: value, Description: description,
	}); err != nil {
		return err
	}
	_ = s.audit.Create(ctx, &domain.AuditLog{
		UserID:    &actor.ID,
		Action:    "setting_update",
		Details:   "updated setting " + key,
		IPAddress: ip,
	})
	return nil
}

func (s *AdminService) GetAuditLogs(ctx context.Context, limit, offset int) ([]domain.AuditLog, error) {
	return s.audit.List(ctx, limit, offset)
}

func (s *AdminService) ExportAuditCSV(ctx context.Context) (string, error) {
	return s.audit.ExportCSV(ctx)
}

func ParseClientInfo(ip, ipv6, ua string, geo *GeoIPService, ctx context.Context) domain.ClientInfo {
	browser, browserKey, osName, osKey := parseUserAgent(ua)
	info := domain.ClientInfo{
		IP:         ip,
		IPv6:       ipv6,
		UserAgent:  ua,
		Browser:    browser,
		BrowserKey: browserKey,
		OS:         osName,
		OSKey:      osKey,
	}
	if geo != nil && ip != "" {
		lookup := geo.Lookup(ctx, ip)
		info.CountryCode = lookup.CountryCode
		info.CountryName = lookup.CountryName
		info.ASN = lookup.ASN
		info.ISP = lookup.ISP
		info.Location = lookup.Location
		info.NetworkName = lookup.NetworkName
		info.NetworkIcon = lookup.NetworkIcon
		info.IsCustomNet = lookup.IsCustom
		if info.Location == "" && lookup.CountryName != "" {
			info.Location = lookup.CountryName
		}
	}
	return info
}

func parseUserAgent(ua string) (browser, browserKey, osName, osKey string) {
	uaLower := strings.ToLower(ua)
	switch {
	case strings.Contains(uaLower, "opr") || strings.Contains(uaLower, "opera"):
		browser, browserKey = "Opera", "opera"
	case strings.Contains(uaLower, "edg"):
		browser, browserKey = "Edge", "edge"
	case strings.Contains(uaLower, "firefox"):
		browser, browserKey = "Firefox", "firefox"
	case strings.Contains(uaLower, "samsungbrowser"):
		browser, browserKey = "Samsung Internet", "samsung"
	case strings.Contains(uaLower, "vivaldi"):
		browser, browserKey = "Vivaldi", "vivaldi"
	case strings.Contains(uaLower, "brave"):
		browser, browserKey = "Brave", "brave"
	case strings.Contains(uaLower, "yabrowser"):
		browser, browserKey = "Yandex", "yandex"
	case strings.Contains(uaLower, "chrome"):
		browser, browserKey = "Chrome", "chrome"
	case strings.Contains(uaLower, "safari"):
		browser, browserKey = "Safari", "safari"
	case strings.Contains(uaLower, "msie") || strings.Contains(uaLower, "trident"):
		browser, browserKey = "Internet Explorer", "ie"
	default:
		browser, browserKey = "Unknown", "unknown"
	}
	switch {
	case strings.Contains(uaLower, "windows"):
		osName, osKey = "Windows", "windows"
	case strings.Contains(uaLower, "android"):
		osName, osKey = "Android", "android"
	case strings.Contains(uaLower, "iphone") || strings.Contains(uaLower, "ipad") || strings.Contains(uaLower, "ipod"):
		osName, osKey = "iOS", "ios"
	case strings.Contains(uaLower, "mac os") || strings.Contains(uaLower, "macintosh"):
		osName, osKey = "macOS", "macos"
	case strings.Contains(uaLower, "cros"):
		osName, osKey = "Chrome OS", "chromeos"
	case strings.Contains(uaLower, "ubuntu"):
		osName, osKey = "Ubuntu", "ubuntu"
	case strings.Contains(uaLower, "fedora"):
		osName, osKey = "Fedora", "fedora"
	case strings.Contains(uaLower, "debian"):
		osName, osKey = "Debian", "debian"
	case strings.Contains(uaLower, "linux"):
		osName, osKey = "Linux", "linux"
	case strings.Contains(uaLower, "freebsd"):
		osName, osKey = "FreeBSD", "freebsd"
	default:
		osName, osKey = "Unknown", "unknown"
	}
	return browser, browserKey, osName, osKey
}
