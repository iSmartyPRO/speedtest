package service

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/smtp"
	"strings"
	"time"

	"speedtest/internal/domain"
)

var (
	ErrIntegrationUnknown = errors.New("unknown integration type")
	ErrIntegrationTarget  = errors.New("target required")
)

func (s *IntegrationService) mergeForTest(ctx context.Context, input domain.IntegrationsConfig) domain.IntegrationsConfig {
	waKey := input.WhatsApp.APIKey
	if waKey == "" || waKey == SecretMask {
		waKey = s.resolveSecret(ctx, keyWhatsAppAPIKey, s.cfg.WhatsAppGWAPIKey)
	}
	if input.WhatsApp.URL == "" {
		input.WhatsApp.URL = s.resolve(ctx, keyWhatsAppURL, s.cfg.WhatsAppGWURL)
	}
	input.WhatsApp.APIKey = waKey

	smtpPass := input.SMTP.Password
	if smtpPass == "" || smtpPass == SecretMask {
		smtpPass = s.resolveSecret(ctx, keySMTPPassword, "")
	}
	if input.SMTP.Host == "" {
		input.SMTP.Host = s.resolve(ctx, keySMTPHost, "")
	}
	if input.SMTP.Port == "" {
		input.SMTP.Port = s.resolve(ctx, keySMTPPort, "587")
	}
	if input.SMTP.Username == "" {
		input.SMTP.Username = s.resolve(ctx, keySMTPUsername, "")
	}
	if input.SMTP.From == "" {
		input.SMTP.From = s.resolve(ctx, keySMTPFrom, "")
	}
	input.SMTP.Password = smtpPass

	tgToken := input.Telegram.BotToken
	if tgToken == "" || tgToken == SecretMask {
		tgToken = s.resolveSecret(ctx, keyTelegramBotToken, "")
	}
	if input.Telegram.ChatID == "" {
		input.Telegram.ChatID = s.resolve(ctx, keyTelegramChatID, "")
	}
	input.Telegram.BotToken = tgToken

	return input
}

func (s *IntegrationService) Test(ctx context.Context, req domain.IntegrationTestRequest) (*domain.IntegrationTestResult, error) {
	cfg := s.mergeForTest(ctx, req.Config)

	switch req.Type {
	case "whatsapp":
		return s.testWhatsApp(ctx, cfg.WhatsApp, req.Target)
	case "smtp":
		return s.testSMTP(cfg.SMTP, req.Target)
	case "telegram":
		return s.testTelegram(cfg.Telegram)
	default:
		return nil, ErrIntegrationUnknown
	}
}

func (s *IntegrationService) testWhatsApp(ctx context.Context, cfg domain.WhatsAppIntegration, target string) (*domain.IntegrationTestResult, error) {
	if cfg.URL == "" || cfg.APIKey == "" {
		return failResult("укажите URL API и API-ключ WhatsApp Gateway")
	}
	phone := NormalizePhone(target)
	if phone == "" {
		return nil, ErrIntegrationTarget
	}

	svc := &WhatsAppService{integrations: s, client: &http.Client{Timeout: 30 * time.Second}}
	msg := "SpeedTest Web — тестовое сообщение. Интеграция WhatsApp Gateway работает."
	if err := svc.sendWithConfig(ctx, cfg, phone, msg); err != nil {
		return failResult(err.Error())
	}
	return okResult(fmt.Sprintf("Сообщение отправлено на +%s", phone))
}

func (s *IntegrationService) testSMTP(cfg domain.SMTPIntegration, target string) (*domain.IntegrationTestResult, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return nil, ErrIntegrationTarget
	}
	if cfg.Host == "" {
		return failResult("укажите SMTP хост")
	}
	if cfg.From == "" {
		return failResult("укажите адрес отправителя (From)")
	}

	port := cfg.Port
	if port == "" {
		port = "587"
	}
	subject := "SpeedTest Web — тест SMTP"
	body := "Это тестовое сообщение от SpeedTest Web.\nЕсли вы его получили — настройки SMTP корректны."

	if err := sendTestEmail(cfg, port, target, subject, body); err != nil {
		return failResult(err.Error())
	}
	return okResult(fmt.Sprintf("Письмо отправлено на %s", target))
}

func sendTestEmail(cfg domain.SMTPIntegration, port, to, subject, body string) error {
	addr := net.JoinHostPort(cfg.Host, port)
	msg := buildEmail(cfg.From, to, subject, body)
	return sendRawEmail(cfg, port, addr, to, msg)
}

func sendRawEmail(cfg domain.SMTPIntegration, port, addr, to, msg string) error {
	if addr == "" {
		addr = net.JoinHostPort(cfg.Host, port)
	}

	var auth smtp.Auth
	if cfg.Username != "" {
		auth = smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.Host)
	}

	if port == "465" {
		return sendSMTPTLS(addr, cfg.Host, auth, cfg.From, to, msg)
	}
	return sendSMTPStartTLS(addr, cfg.Host, auth, cfg.From, to, msg, cfg.TLS)
}

func buildEmail(from, to, subject, body string) string {
	return fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		from, to, subject, body)
}

func sendSMTPTLS(addr, host string, auth smtp.Auth, from, to string, msg string) error {
	tlsConfig := &tls.Config{ServerName: host}
	conn, err := tls.Dial("tcp", addr, tlsConfig)
	if err != nil {
		return fmt.Errorf("TLS соединение: %w", err)
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer client.Close()

	if auth != nil {
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("авторизация: %w", err)
		}
	}
	return sendMailData(client, from, to, msg)
}

func sendSMTPStartTLS(addr, host string, auth smtp.Auth, from, to string, msg string, useTLS bool) error {
	client, err := smtp.Dial(addr)
	if err != nil {
		return fmt.Errorf("соединение с сервером: %w", err)
	}
	defer client.Close()

	if useTLS {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(&tls.Config{ServerName: host}); err != nil {
				return fmt.Errorf("STARTTLS: %w", err)
			}
		}
	}
	if auth != nil {
		if ok, _ := client.Extension("AUTH"); ok {
			if err := client.Auth(auth); err != nil {
				return fmt.Errorf("авторизация: %w", err)
			}
		}
	}
	return sendMailData(client, from, to, msg)
}

func sendMailData(client *smtp.Client, from, to, msg string) error {
	if err := client.Mail(from); err != nil {
		return fmt.Errorf("MAIL FROM: %w", err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("RCPT TO: %w", err)
	}
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("DATA: %w", err)
	}
	if _, err := w.Write([]byte(msg)); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("отправка: %w", err)
	}
	return client.Quit()
}

func (s *IntegrationService) testTelegram(cfg domain.TelegramIntegration) (*domain.IntegrationTestResult, error) {
	if cfg.BotToken == "" {
		return failResult("укажите Bot Token")
	}
	if cfg.ChatID == "" {
		return failResult("укажите Chat ID")
	}

	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", cfg.BotToken)
	payload, _ := json.Marshal(map[string]string{
		"chat_id": cfg.ChatID,
		"text":    "✅ SpeedTest Web — тест Telegram интеграции\nНастройки работают корректно.",
	})

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return failResult(err.Error())
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 15 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return failResult(fmt.Sprintf("ошибка соединения: %v", err))
	}
	defer res.Body.Close()

	respBody, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK {
		return failResult(fmt.Sprintf("Telegram API %d: %s", res.StatusCode, truncate(string(respBody), 200)))
	}

	var tgResp struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}
	_ = json.Unmarshal(respBody, &tgResp)
	if !tgResp.OK {
		desc := tgResp.Description
		if desc == "" {
			desc = string(respBody)
		}
		return failResult(desc)
	}
	return okResult("Сообщение отправлено в Telegram")
}

func okResult(msg string) (*domain.IntegrationTestResult, error) {
	return &domain.IntegrationTestResult{Success: true, Message: msg}, nil
}

func failResult(msg string) (*domain.IntegrationTestResult, error) {
	return &domain.IntegrationTestResult{Success: false, Message: msg}, nil
}

func truncate(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}
