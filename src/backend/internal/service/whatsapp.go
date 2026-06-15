package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"speedtest/internal/domain"
)


type WhatsAppService struct {
	integrations *IntegrationService
	client       *http.Client
}

func NewWhatsAppService(integrations *IntegrationService) *WhatsAppService {
	return &WhatsAppService{
		integrations: integrations,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (s *WhatsAppService) IsConfigured(ctx context.Context) bool {
	cfg, err := s.integrations.GetWhatsApp(ctx)
	return err == nil && cfg.Enabled && cfg.APIKey != ""
}

func NormalizePhone(phone string) string {
	var digits strings.Builder
	for _, r := range phone {
		if r >= '0' && r <= '9' {
			digits.WriteRune(r)
		}
	}
	return digits.String()
}

func isHTTPSuccess(code int) bool {
	return code >= 200 && code < 300
}

func (s *WhatsAppService) SendMessage(ctx context.Context, to, message string) error {
	cfg, err := s.integrations.GetWhatsApp(ctx)
	if err != nil || !cfg.Enabled || cfg.APIKey == "" {
		return fmt.Errorf("whatsapp gateway not configured")
	}
	return s.sendWithConfig(ctx, cfg, to, message)
}

func (s *WhatsAppService) sendWithConfig(ctx context.Context, cfg domain.WhatsAppIntegration, to, message string) error {
	to = NormalizePhone(to)
	if to == "" {
		return fmt.Errorf("некорректный номер телефона")
	}
	body, err := json.Marshal(map[string]string{"to": to, "message": message})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.URL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", cfg.APIKey)

	res, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("ошибка соединения: %w", err)
	}
	defer res.Body.Close()

	respBody, _ := io.ReadAll(res.Body)
	if !isHTTPSuccess(res.StatusCode) {
		return fmt.Errorf("шлюз вернул %d: %s", res.StatusCode, strings.TrimSpace(string(respBody)))
	}
	var result struct {
		Success bool `json:"success"`
	}
	if err := json.Unmarshal(respBody, &result); err == nil && !result.Success {
		return fmt.Errorf("шлюз вернул success=false")
	}
	return nil
}

func (s *WhatsAppService) SendOTP(ctx context.Context, phone, code string) error {
	message := fmt.Sprintf("Код для входа в SpeedTest: %s\nДействителен 5 минут.", code)
	return s.SendMessage(ctx, phone, message)
}
