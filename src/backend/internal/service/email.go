package service

import (
	"context"
	"fmt"
	"strings"

	"speedtest/internal/domain"
)

type EmailService struct {
	integrations *IntegrationService
}

func NewEmailService(integrations *IntegrationService) *EmailService {
	return &EmailService{integrations: integrations}
}

func (s *EmailService) IsConfigured(ctx context.Context) bool {
	cfg, err := s.integrations.GetSMTP(ctx)
	return err == nil && cfg.Enabled && cfg.Host != "" && cfg.From != ""
}

func (s *EmailService) GetSMTP(ctx context.Context) (domain.SMTPIntegration, error) {
	return s.integrations.GetSMTP(ctx)
}

func (s *EmailService) SendAuthEmail(ctx context.Context, to, code, magicLink string, otpTTL, linkTTL int) error {
	cfg, err := s.integrations.GetSMTP(ctx)
	if err != nil || !cfg.Enabled || cfg.Host == "" || cfg.From == "" {
		return fmt.Errorf("smtp not configured")
	}

	authSettings, _ := s.integrations.GetAuthSettings(ctx)
	appURL := authSettings.AppURL

	subject := "Код для входа в SpeedTest"
	html := buildAuthEmailHTML(code, magicLink, otpTTL, linkTTL, appURL)
	text := fmt.Sprintf(
		"Код для входа в SpeedTest: %s\n\nИли перейдите по ссылке:\n%s\n\nКод действителен %d мин. Ссылка — %d мин.",
		code, magicLink, otpTTL, linkTTL,
	)

	port := cfg.Port
	if port == "" {
		port = "587"
	}
	return sendHTMLEmail(cfg, port, to, subject, text, html)
}

func buildAuthEmailHTML(code, magicLink string, otpTTL, linkTTL int, appURL string) string {
	digits := strings.Split(code, "")
	codeCells := ""
	for i, d := range digits {
		spacer := ""
		if i < len(digits)-1 {
			spacer = `<td width="10" style="width:10px;font-size:0;line-height:0;">&nbsp;</td>`
		}
		codeCells += fmt.Sprintf(
			`<td class="code-digit" width="48" height="56" align="center" valign="middle" style="width:48px;height:56px;background-color:#f1f5f9;border:1px solid #e2e8f0;border-radius:10px;font-size:30px;font-weight:700;color:#0f172a;font-family:'SF Mono',SFMono-Regular,Consolas,'Liberation Mono',Menlo,monospace;line-height:56px;mso-line-height-rule:exactly;">%s</td>%s`,
			d, spacer,
		)
	}

	logoURL := ""
	if appURL != "" {
		logoURL = appURL + "/logo.svg"
	}
	logoBlock := `<div style="width:52px;height:52px;margin:0 auto 20px;background:linear-gradient(135deg,#0ea5e9 0%,#6366f1 100%);border-radius:50%;text-align:center;line-height:52px;font-size:26px;">⚡</div>`
	if logoURL != "" {
		logoBlock = fmt.Sprintf(`<img src="%s" width="52" height="52" alt="SpeedTest" style="display:block;margin:0 auto 20px;border:0;border-radius:12px;" />`, logoURL)
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="ru" xmlns:v="urn:schemas-microsoft-com:vml" xmlns:o="urn:schemas-microsoft-com:office:office">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="color-scheme" content="light dark">
<meta name="supported-color-schemes" content="light dark">
<title>Код для входа в SpeedTest</title>
<!--[if mso]><noscript><xml><o:OfficeDocumentSettings><o:PixelsPerInch>96</o:PixelsPerInch></o:OfficeDocumentSettings></xml></noscript><![endif]-->
<style>
:root{color-scheme:light dark;supported-color-schemes:light dark;}
body{margin:0;padding:0;-webkit-text-size-adjust:100%%;text-size-adjust:100%%;}
a{color:#0ea5e9;}
@media(prefers-color-scheme:dark){
.email-bg{background-color:#0b1120!important;}
.email-card{background-color:#151d2e!important;border-color:#2a3548!important;}
.email-title{color:#f8fafc!important;}
.email-text{color:#94a3b8!important;}
.email-muted{color:#64748b!important;}
.email-footer{background-color:#0d1424!important;border-color:#2a3548!important;}
.email-footer-text{color:#64748b!important;}
.code-digit{background-color:#1e293b!important;border-color:#334155!important;color:#38bdf8!important;}
.btn-cell{background-color:#0ea5e9!important;background-image:none!important;}
.btn-link{color:#ffffff!important;}
.badge{background-color:#1e293b!important;color:#94a3b8!important;}
}
@media(prefers-color-scheme:light){
.email-bg{background-color:#f0f4f8!important;}
.email-card{background-color:#ffffff!important;border-color:#e2e8f0!important;}
.email-title{color:#0f172a!important;}
.email-text{color:#475569!important;}
.email-muted{color:#64748b!important;}
.email-footer{background-color:#f8fafc!important;border-color:#e2e8f0!important;}
.email-footer-text{color:#94a3b8!important;}
.code-digit{background-color:#f1f5f9!important;border-color:#e2e8f0!important;color:#0f172a!important;}
.btn-cell{background-color:#0ea5e9!important;}
.btn-link{color:#ffffff!important;}
.badge{background-color:#f1f5f9!important;color:#475569!important;}
}
</style>
</head>
<body class="email-bg" style="margin:0;padding:0;background-color:#f0f4f8;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,'Helvetica Neue',Arial,sans-serif;">
<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" class="email-bg" style="background-color:#f0f4f8;">
<tr><td align="center" style="padding:40px 16px;">
<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" class="email-card" style="max-width:520px;background-color:#ffffff;border:1px solid #e2e8f0;border-radius:20px;overflow:hidden;box-shadow:0 4px 24px rgba(15,23,42,0.08);">
<tr><td style="padding:40px 36px 28px;text-align:center;">
%s
<h1 class="email-title" style="margin:0 0 10px;font-size:24px;font-weight:700;color:#0f172a;letter-spacing:-0.02em;">Вход в SpeedTest</h1>
<p class="email-text" style="margin:0;font-size:15px;color:#475569;line-height:1.6;">Используйте код ниже или нажмите кнопку<br>для автоматического входа в аккаунт</p>
</td></tr>
<tr><td style="padding:8px 36px 28px;">
<table role="presentation" cellpadding="0" cellspacing="0" border="0" align="center"><tr>%s</tr></table>
</td></tr>
<tr><td style="padding:0 36px 36px;text-align:center;">
<!--[if mso]>
<v:roundrect xmlns:v="urn:schemas-microsoft-com:vml" xmlns:w="urn:schemas-microsoft-com:office:word" href="%s" style="height:52px;v-text-anchor:middle;width:280px;" arcsize="20%%" strokecolor="#0ea5e9" fillcolor="#0ea5e9">
<w:anchorlock/><center style="color:#ffffff;font-family:sans-serif;font-size:16px;font-weight:bold;">Войти автоматически</center>
</v:roundrect>
<![endif]-->
<!--[if !mso]><!-->
<table role="presentation" cellpadding="0" cellspacing="0" border="0" align="center" style="margin:0 auto;">
<tr>
<td class="btn-cell" align="center" bgcolor="#0ea5e9" style="border-radius:12px;background-color:#0ea5e9;background-image:linear-gradient(135deg,#0ea5e9 0%%,#6366f1 100%%);box-shadow:0 8px 24px rgba(14,165,233,0.35);">
<a href="%s" class="btn-link" target="_blank" style="display:inline-block;padding:16px 44px;font-size:16px;font-weight:700;color:#ffffff;text-decoration:none;border-radius:12px;line-height:1.2;mso-padding-alt:0;">Войти автоматически</a>
</td>
</tr>
</table>
<!--<![endif]-->
<table role="presentation" cellpadding="0" cellspacing="0" border="0" align="center" style="margin:20px auto 0;">
<tr>
<td class="badge" style="padding:8px 14px;background-color:#f1f5f9;border-radius:8px;font-size:12px;color:#475569;line-height:1.4;">
Код&nbsp;—&nbsp;<strong>%d&nbsp;мин.</strong>&nbsp;&nbsp;·&nbsp;&nbsp;Ссылка&nbsp;—&nbsp;<strong>%d&nbsp;мин.</strong>
</td>
</tr>
</table>
<p class="email-muted" style="margin:16px 0 0;font-size:12px;color:#64748b;line-height:1.5;">Если кнопка не работает, скопируйте ссылку:<br>
<a href="%s" style="color:#0ea5e9;word-break:break-all;">%s</a></p>
</td></tr>
<tr><td class="email-footer" style="padding:20px 36px;background-color:#f8fafc;border-top:1px solid #e2e8f0;">
<p class="email-footer-text" style="margin:0;font-size:11px;color:#94a3b8;text-align:center;line-height:1.6;">
Если вы не запрашивали вход — проигнорируйте это письмо.<br>
Никому не сообщайте код и не переходите по ссылке.
</p>
</td></tr>
</table>
<p style="margin:24px 0 0;font-size:11px;color:#94a3b8;text-align:center;">SpeedTest Web</p>
</td></tr>
</table>
</body>
</html>`, logoBlock, codeCells, magicLink, magicLink, otpTTL, linkTTL, magicLink, magicLink)
}

func sendHTMLEmail(cfg domain.SMTPIntegration, port, to, subject, textBody, htmlBody string) error {
	boundary := "speedtest-auth-boundary"
	msg := fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: multipart/alternative; boundary=%s\r\n\r\n--%s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s\r\n--%s\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s\r\n--%s--",
		cfg.From, to, subject, boundary, boundary, textBody, boundary, htmlBody, boundary,
	)
	return sendRawEmail(cfg, port, "", to, msg)
}
