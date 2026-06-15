package service

import (
	"context"
	"encoding/json"
	"errors"
	"slices"

	"speedtest/internal/domain"
	"speedtest/internal/repository"
)

const keyLocalesConfig = "locales.config"

var supportedLocales = map[string]domain.LocaleInfo{
	"ru": {Code: "ru", Name: "Russian", NativeName: "Русский"},
	"en": {Code: "en", Name: "English", NativeName: "English"},
	"tr": {Code: "tr", Name: "Turkish", NativeName: "Türkçe"},
	"ky": {Code: "ky", Name: "Kyrgyz", NativeName: "Кыргызча"},
}

var defaultLocalesConfig = domain.LocalesConfig{
	Enabled:       []string{"ru", "en", "tr", "ky"},
	Order:         []string{"ru", "en", "tr", "ky"},
	DefaultMode:   "auto",
	DefaultLocale: "ru",
}

type LocalesService struct {
	settings *repository.SettingRepository
	audit    *repository.AuditRepository
}

func NewLocalesService(settings *repository.SettingRepository, audit *repository.AuditRepository) *LocalesService {
	return &LocalesService{settings: settings, audit: audit}
}

func (s *LocalesService) Get(ctx context.Context) (*domain.LocalesConfig, error) {
	raw, err := s.settings.Get(ctx, keyLocalesConfig)
	if err != nil || raw == "" {
		cfg := defaultLocalesConfig
		return &cfg, nil
	}
	var cfg domain.LocalesConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		cfg := defaultLocalesConfig
		return &cfg, nil
	}
	normalizeLocalesConfig(&cfg)
	return &cfg, nil
}

func (s *LocalesService) GetPublic(ctx context.Context) (*domain.LocalesPublic, error) {
	cfg, err := s.Get(ctx)
	if err != nil {
		return nil, err
	}
	return buildPublicLocales(cfg), nil
}

func (s *LocalesService) Update(ctx context.Context, actor *domain.User, input domain.LocalesConfig, ip string) error {
	normalizeLocalesConfig(&input)
	if err := validateLocalesConfig(&input); err != nil {
		return err
	}
	raw, err := json.Marshal(input)
	if err != nil {
		return err
	}
	if err := s.settings.Upsert(ctx, &domain.Setting{
		Key:   keyLocalesConfig,
		Value: string(raw),
	}); err != nil {
		return err
	}
	_ = s.audit.Create(ctx, &domain.AuditLog{
		UserID:    &actor.ID,
		Action:    "locales_update",
		Details:   "updated locale settings",
		IPAddress: ip,
	})
	return nil
}

func buildPublicLocales(cfg *domain.LocalesConfig) *domain.LocalesPublic {
	ordered := orderedEnabledLocales(cfg)
	locales := make([]domain.LocaleInfo, 0, len(ordered))
	for _, code := range ordered {
		if info, ok := supportedLocales[code]; ok {
			locales = append(locales, info)
		}
	}
	return &domain.LocalesPublic{
		Locales:       locales,
		DefaultMode:   cfg.DefaultMode,
		DefaultLocale: cfg.DefaultLocale,
	}
}

func orderedEnabledLocales(cfg *domain.LocalesConfig) []string {
	enabledSet := make(map[string]bool, len(cfg.Enabled))
	for _, code := range cfg.Enabled {
		enabledSet[code] = true
	}
	ordered := make([]string, 0, len(cfg.Enabled))
	for _, code := range cfg.Order {
		if enabledSet[code] {
			ordered = append(ordered, code)
			delete(enabledSet, code)
		}
	}
	for code := range enabledSet {
		ordered = append(ordered, code)
	}
	return ordered
}

func normalizeLocalesConfig(cfg *domain.LocalesConfig) {
	if len(cfg.Enabled) == 0 {
		cfg.Enabled = slices.Clone(defaultLocalesConfig.Enabled)
	}
	enabledSet := make(map[string]bool)
	filtered := make([]string, 0, len(cfg.Enabled))
	for _, code := range cfg.Enabled {
		if _, ok := supportedLocales[code]; !ok {
			continue
		}
		if enabledSet[code] {
			continue
		}
		enabledSet[code] = true
		filtered = append(filtered, code)
	}
	if len(filtered) == 0 {
		filtered = slices.Clone(defaultLocalesConfig.Enabled)
		enabledSet = make(map[string]bool)
		for _, code := range filtered {
			enabledSet[code] = true
		}
	}
	cfg.Enabled = filtered

	if len(cfg.Order) == 0 {
		cfg.Order = slices.Clone(filtered)
	} else {
		ordered := make([]string, 0, len(filtered))
		seen := make(map[string]bool)
		for _, code := range cfg.Order {
			if enabledSet[code] && !seen[code] {
				ordered = append(ordered, code)
				seen[code] = true
			}
		}
		for _, code := range filtered {
			if !seen[code] {
				ordered = append(ordered, code)
			}
		}
		cfg.Order = ordered
	}

	if cfg.DefaultMode != "fixed" {
		cfg.DefaultMode = "auto"
	}
	if _, ok := enabledSet[cfg.DefaultLocale]; !ok {
		cfg.DefaultLocale = cfg.Order[0]
	}
}

func validateLocalesConfig(cfg *domain.LocalesConfig) error {
	if len(cfg.Enabled) == 0 {
		return errors.New("at least one locale must be enabled")
	}
	for _, code := range cfg.Enabled {
		if _, ok := supportedLocales[code]; !ok {
			return errors.New("unsupported locale: " + code)
		}
	}
	if cfg.DefaultMode != "auto" && cfg.DefaultMode != "fixed" {
		return errors.New("default_mode must be auto or fixed")
	}
	if !slices.Contains(cfg.Enabled, cfg.DefaultLocale) {
		return errors.New("default_locale must be enabled")
	}
	return nil
}
