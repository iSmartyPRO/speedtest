package service

import (
	"context"
	"strconv"
	"strings"

	"speedtest/internal/domain"
)

const (
	keyAuthPasswordEnabled     = "auth.password_enabled"
	keyAuthOTPTTLMinutes       = "auth.otp_ttl_minutes"
	keyAuthMagicLinkTTLMinutes = "auth.magic_link_ttl_minutes"
	keyAuthAppURL              = "auth.app_url"

	defaultOTPTTLMinutes       = 5
	defaultMagicLinkTTLMinutes = 5
)

func (s *IntegrationService) GetAuthSettings(ctx context.Context) (*domain.AuthSettings, error) {
	return &domain.AuthSettings{
		PasswordEnabled:     s.resolveBool(ctx, keyAuthPasswordEnabled, true),
		OTPTTLMinutes:       s.resolveInt(ctx, keyAuthOTPTTLMinutes, defaultOTPTTLMinutes),
		MagicLinkTTLMinutes: s.resolveInt(ctx, keyAuthMagicLinkTTLMinutes, defaultMagicLinkTTLMinutes),
		AppURL:              s.resolveAppURL(ctx),
	}, nil
}

func (s *IntegrationService) UpdateAuthSettings(ctx context.Context, actor *domain.User, input domain.AuthSettings, ip string) error {
	if err := s.updateBool(ctx, keyAuthPasswordEnabled, "Авторизация по паролю", input.PasswordEnabled); err != nil {
		return err
	}
	if err := s.updateInt(ctx, keyAuthOTPTTLMinutes, "Срок действия OTP-кода (мин)", input.OTPTTLMinutes); err != nil {
		return err
	}
	if err := s.updateInt(ctx, keyAuthMagicLinkTTLMinutes, "Срок действия ссылки входа (мин)", input.MagicLinkTTLMinutes); err != nil {
		return err
	}
	if input.AppURL != "" {
		if err := s.updateString(ctx, keyAuthAppURL, "Базовый URL приложения", strings.TrimRight(input.AppURL, "/")); err != nil {
			return err
		}
	}

	_ = s.audit.Create(ctx, &domain.AuditLog{
		UserID:    &actor.ID,
		Action:    "auth_settings_update",
		Details:   "updated auth settings",
		IPAddress: ip,
	})
	return nil
}

func (s *IntegrationService) resolveAppURL(ctx context.Context) string {
	if url := s.resolve(ctx, keyAuthAppURL, ""); url != "" {
		return strings.TrimRight(url, "/")
	}
	origins := strings.Split(s.cfg.AllowedOrigins, ",")
	for _, o := range origins {
		o = strings.TrimSpace(o)
		if o != "" {
			return strings.TrimRight(o, "/")
		}
	}
	return "http://localhost"
}

func (s *IntegrationService) resolveInt(ctx context.Context, key string, fallback int) int {
	val, err := s.settings.Get(ctx, key)
	if err != nil || val == "" {
		return fallback
	}
	n, err := strconv.Atoi(val)
	if err != nil || n < 1 {
		return fallback
	}
	return n
}

func (s *IntegrationService) updateInt(ctx context.Context, key, description string, value int) error {
	if value < 1 {
		value = 1
	}
	return s.settings.Upsert(ctx, &domain.Setting{
		Key: key, Value: strconv.Itoa(value), Description: description,
	})
}