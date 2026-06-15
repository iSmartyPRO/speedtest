package service

import (
	"context"
	"strconv"

	"speedtest/internal/config"
	"speedtest/internal/domain"
	"speedtest/internal/repository"
)

const SecretMask = "••••••••"

const (
	keyWhatsAppEnabled     = "integration.whatsapp.enabled"
	keyWhatsAppAuthEnabled = "integration.whatsapp.auth_enabled"
	keyWhatsAppURL         = "integration.whatsapp.url"
	keyWhatsAppAPIKey      = "integration.whatsapp.api_key"

	keySMTPEnabled     = "integration.smtp.enabled"
	keySMTPAuthEnabled = "integration.smtp.auth_enabled"
	keySMTPHost        = "integration.smtp.host"
	keySMTPPort        = "integration.smtp.port"
	keySMTPUsername    = "integration.smtp.username"
	keySMTPPassword    = "integration.smtp.password"
	keySMTPFrom        = "integration.smtp.from"
	keySMTPTLS         = "integration.smtp.tls"

	keyTelegramEnabled     = "integration.telegram.enabled"
	keyTelegramAuthEnabled = "integration.telegram.auth_enabled"
	keyTelegramBotToken    = "integration.telegram.bot_token"
	keyTelegramChatID      = "integration.telegram.chat_id"
)

type IntegrationService struct {
	cfg      *config.Config
	settings *repository.SettingRepository
	audit    *repository.AuditRepository
}

func NewIntegrationService(cfg *config.Config, settings *repository.SettingRepository, audit *repository.AuditRepository) *IntegrationService {
	return &IntegrationService{cfg: cfg, settings: settings, audit: audit}
}

func (s *IntegrationService) Get(ctx context.Context) (*domain.IntegrationsConfig, error) {
	waKey := s.resolveSecret(ctx, keyWhatsAppAPIKey, s.cfg.WhatsAppGWAPIKey)
	smtpPass := s.resolveSecret(ctx, keySMTPPassword, "")
	tgToken := s.resolveSecret(ctx, keyTelegramBotToken, "")

	return &domain.IntegrationsConfig{
		WhatsApp: domain.WhatsAppIntegration{
			Enabled:     s.resolveBool(ctx, keyWhatsAppEnabled, s.cfg.WhatsAppGWAPIKey != ""),
			AuthEnabled: s.resolveBool(ctx, keyWhatsAppAuthEnabled, false),
			URL:         s.resolve(ctx, keyWhatsAppURL, s.cfg.WhatsAppGWURL),
			APIKey:      maskSecret(waKey),
		},
		SMTP: domain.SMTPIntegration{
			Enabled:     s.resolveBool(ctx, keySMTPEnabled, false),
			AuthEnabled: s.resolveBool(ctx, keySMTPAuthEnabled, false),
			Host:        s.resolve(ctx, keySMTPHost, ""),
			Port:        s.resolve(ctx, keySMTPPort, "587"),
			Username:    s.resolve(ctx, keySMTPUsername, ""),
			Password:    maskSecret(smtpPass),
			From:        s.resolve(ctx, keySMTPFrom, ""),
			TLS:         s.resolveBool(ctx, keySMTPTLS, true),
		},
		Telegram: domain.TelegramIntegration{
			Enabled:     s.resolveBool(ctx, keyTelegramEnabled, false),
			AuthEnabled: s.resolveBool(ctx, keyTelegramAuthEnabled, false),
			BotToken:    maskSecret(tgToken),
			ChatID:      s.resolve(ctx, keyTelegramChatID, ""),
		},
	}, nil
}

func (s *IntegrationService) GetAuthMethods(ctx context.Context) (*domain.AuthMethods, error) {
	cfg, err := s.Get(ctx)
	if err != nil {
		return nil, err
	}
	authSettings, err := s.GetAuthSettings(ctx)
	if err != nil {
		return nil, err
	}
	return &domain.AuthMethods{
		Password: authSettings.PasswordEnabled,
		EmailOTP: cfg.SMTP.AuthEnabled && cfg.SMTP.Enabled,
		WhatsApp: cfg.WhatsApp.AuthEnabled && cfg.WhatsApp.Enabled,
	}, nil
}

func (s *IntegrationService) GetSMTP(ctx context.Context) (domain.SMTPIntegration, error) {
	cfg, err := s.Get(ctx)
	if err != nil {
		return domain.SMTPIntegration{}, err
	}
	smtp := cfg.SMTP
	smtp.Password = s.resolveSecret(ctx, keySMTPPassword, "")
	return smtp, nil
}

func (s *IntegrationService) GetWhatsApp(ctx context.Context) (domain.WhatsAppIntegration, error) {
	cfg, err := s.Get(ctx)
	if err != nil {
		return domain.WhatsAppIntegration{}, err
	}
	wa := cfg.WhatsApp
	wa.APIKey = s.resolveSecret(ctx, keyWhatsAppAPIKey, s.cfg.WhatsAppGWAPIKey)
	return wa, nil
}

func (s *IntegrationService) Update(ctx context.Context, actor *domain.User, input domain.IntegrationsConfig, ip string) error {
	if err := s.updateBool(ctx, keyWhatsAppEnabled, "WhatsApp Gateway включён", input.WhatsApp.Enabled); err != nil {
		return err
	}
	if err := s.updateBool(ctx, keyWhatsAppAuthEnabled, "Авторизация через WhatsApp", input.WhatsApp.AuthEnabled); err != nil {
		return err
	}
	if err := s.updateString(ctx, keyWhatsAppURL, "URL WhatsApp Gateway", input.WhatsApp.URL); err != nil {
		return err
	}
	if err := s.updateSecret(ctx, keyWhatsAppAPIKey, "API-ключ WhatsApp Gateway", input.WhatsApp.APIKey); err != nil {
		return err
	}

	if err := s.updateBool(ctx, keySMTPEnabled, "Почтовый сервер включён", input.SMTP.Enabled); err != nil {
		return err
	}
	if err := s.updateBool(ctx, keySMTPAuthEnabled, "Авторизация по коду и ссылке на E-mail", input.SMTP.AuthEnabled); err != nil {
		return err
	}
	if err := s.updateString(ctx, keySMTPHost, "SMTP хост", input.SMTP.Host); err != nil {
		return err
	}
	if err := s.updateString(ctx, keySMTPPort, "SMTP порт", input.SMTP.Port); err != nil {
		return err
	}
	if err := s.updateString(ctx, keySMTPUsername, "SMTP пользователь", input.SMTP.Username); err != nil {
		return err
	}
	if err := s.updateSecret(ctx, keySMTPPassword, "SMTP пароль", input.SMTP.Password); err != nil {
		return err
	}
	if err := s.updateString(ctx, keySMTPFrom, "SMTP отправитель", input.SMTP.From); err != nil {
		return err
	}
	if err := s.updateBool(ctx, keySMTPTLS, "SMTP TLS", input.SMTP.TLS); err != nil {
		return err
	}

	if err := s.updateBool(ctx, keyTelegramEnabled, "Telegram бот включён", input.Telegram.Enabled); err != nil {
		return err
	}
	if err := s.updateBool(ctx, keyTelegramAuthEnabled, "Авторизация через Telegram", input.Telegram.AuthEnabled); err != nil {
		return err
	}
	if err := s.updateSecret(ctx, keyTelegramBotToken, "Telegram bot token", input.Telegram.BotToken); err != nil {
		return err
	}
	if err := s.updateString(ctx, keyTelegramChatID, "Telegram chat ID", input.Telegram.ChatID); err != nil {
		return err
	}

	_ = s.audit.Create(ctx, &domain.AuditLog{
		UserID:    &actor.ID,
		Action:    "integrations_update",
		Details:   "updated integration settings",
		IPAddress: ip,
	})
	return nil
}

func (s *IntegrationService) resolve(ctx context.Context, key, fallback string) string {
	val, err := s.settings.Get(ctx, key)
	if err == nil && val != "" {
		return val
	}
	return fallback
}

func (s *IntegrationService) resolveSecret(ctx context.Context, key, fallback string) string {
	val, err := s.settings.Get(ctx, key)
	if err == nil && val != "" {
		return val
	}
	return fallback
}

func (s *IntegrationService) resolveBool(ctx context.Context, key string, fallback bool) bool {
	val, err := s.settings.Get(ctx, key)
	if err != nil {
		return fallback
	}
	if val == "" {
		return fallback
	}
	b, err := strconv.ParseBool(val)
	if err != nil {
		return fallback
	}
	return b
}

func (s *IntegrationService) updateString(ctx context.Context, key, description, value string) error {
	return s.settings.Upsert(ctx, &domain.Setting{
		Key: key, Value: value, Description: description,
	})
}

func (s *IntegrationService) updateBool(ctx context.Context, key, description string, value bool) error {
	return s.settings.Upsert(ctx, &domain.Setting{
		Key: key, Value: strconv.FormatBool(value), Description: description,
	})
}

func (s *IntegrationService) updateSecret(ctx context.Context, key, description, value string) error {
	if value == "" || value == SecretMask {
		return nil
	}
	return s.settings.Upsert(ctx, &domain.Setting{
		Key: key, Value: value, Description: description,
	})
}

func maskSecret(value string) string {
	if value == "" {
		return ""
	}
	return SecretMask
}
