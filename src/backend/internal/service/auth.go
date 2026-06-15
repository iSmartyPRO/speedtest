package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"speedtest/internal/config"
	"speedtest/internal/domain"
	"speedtest/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials     = errors.New("invalid credentials")
	ErrAccountDisabled        = errors.New("account disabled")
	ErrTooManyAttempts        = errors.New("too many login attempts")
	ErrInvalidToken           = errors.New("invalid token")
	ErrWhatsAppNotEnabled     = errors.New("whatsapp auth not enabled")
	ErrPasswordAuthNotEnabled = errors.New("password auth not enabled")
	ErrEmailOTPNotEnabled     = errors.New("email otp not enabled")
	ErrEmailNotFound          = errors.New("email not found")
	ErrEmailNotConfigured     = errors.New("email not configured")
	ErrPhoneNotFound          = errors.New("phone not found")
	ErrInvalidOTP             = errors.New("invalid otp")
	ErrInvalidMagicLink       = errors.New("invalid magic link")
	ErrWhatsAppNotConfigured  = errors.New("whatsapp not configured")
)

type AuthService struct {
	cfg          *config.Config
	users        *repository.UserRepository
	redis        *repository.RedisRepository
	audit        *repository.AuditRepository
	whatsapp     *WhatsAppService
	email        *EmailService
	integrations *IntegrationService
}

func NewAuthService(cfg *config.Config, users *repository.UserRepository, redis *repository.RedisRepository, audit *repository.AuditRepository, whatsapp *WhatsAppService, email *EmailService, integrations *IntegrationService) *AuthService {
	return &AuthService{cfg: cfg, users: users, redis: redis, audit: audit, whatsapp: whatsapp, email: email, integrations: integrations}
}

type claims struct {
	UserID uuid.UUID   `json:"user_id"`
	Email  string      `json:"email"`
	Role   domain.Role `json:"role"`
	jwt.RegisteredClaims
}

func (s *AuthService) Register(ctx context.Context, email, password, displayName string) (*domain.User, error) {
	authSettings, err := s.integrations.GetAuthSettings(ctx)
	if err != nil {
		return nil, err
	}
	if !authSettings.PasswordEnabled {
		return nil, ErrPasswordAuthNotEnabled
	}
	email = normalizeEmail(email)
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user := &domain.User{
		Email:        email,
		PasswordHash: string(hash),
		DisplayName:  displayName,
		Role:         domain.RoleUser,
		IsActive:     true,
	}
	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *AuthService) Login(ctx context.Context, email, password, ip string) (*domain.TokenPair, *domain.User, error) {
	authSettings, err := s.integrations.GetAuthSettings(ctx)
	if err != nil {
		return nil, nil, err
	}
	if !authSettings.PasswordEnabled {
		return nil, nil, ErrPasswordAuthNotEnabled
	}

	email = normalizeEmail(email)
	attempts, _ := s.redis.IncrementLoginAttempts(ctx, email, 15*time.Minute)
	if attempts > 5 {
		return nil, nil, ErrTooManyAttempts
	}

	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		return nil, nil, ErrInvalidCredentials
	}
	if !user.IsActive {
		return nil, nil, ErrAccountDisabled
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, nil, ErrInvalidCredentials
	}

	_ = s.redis.ResetLoginAttempts(ctx, email)
	tokens, err := s.generateTokens(user)
	if err != nil {
		return nil, nil, err
	}
	_ = s.redis.SetRefreshToken(ctx, user.ID.String(), tokens.RefreshToken, s.cfg.JWTRefreshTTL)
	_ = s.audit.Create(ctx, &domain.AuditLog{
		UserID:    &user.ID,
		Action:    "login",
		Details:   fmt.Sprintf("user %s logged in", user.Email),
		IPAddress: ip,
	})
	return tokens, user, nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*domain.TokenPair, error) {
	userID, err := s.redis.GetRefreshTokenUserID(ctx, refreshToken)
	if err != nil {
		return nil, ErrInvalidToken
	}
	id, err := uuid.Parse(userID)
	if err != nil {
		return nil, ErrInvalidToken
	}
	user, err := s.users.GetByID(ctx, id)
	if err != nil || !user.IsActive {
		return nil, ErrInvalidToken
	}
	_ = s.redis.DeleteRefreshToken(ctx, refreshToken)
	tokens, err := s.generateTokens(user)
	if err != nil {
		return nil, err
	}
	_ = s.redis.SetRefreshToken(ctx, user.ID.String(), tokens.RefreshToken, s.cfg.JWTRefreshTTL)
	return tokens, nil
}

func (s *AuthService) Logout(ctx context.Context, accessToken, refreshToken string) error {
	if refreshToken != "" {
		_ = s.redis.DeleteRefreshToken(ctx, refreshToken)
	}
	if accessToken != "" {
		_ = s.redis.BlacklistToken(ctx, accessToken, s.cfg.JWTAccessTTL)
	}
	return nil
}

func (s *AuthService) ValidateToken(ctx context.Context, tokenStr string) (*domain.User, error) {
	blacklisted, _ := s.redis.IsTokenBlacklisted(ctx, tokenStr)
	if blacklisted {
		return nil, ErrInvalidToken
	}
	c := &claims{}
	token, err := jwt.ParseWithClaims(tokenStr, c, func(t *jwt.Token) (interface{}, error) {
		return []byte(s.cfg.JWTSecret), nil
	})
	if err != nil || !token.Valid {
		return nil, ErrInvalidToken
	}
	return s.users.GetByID(ctx, c.UserID)
}

func (s *AuthService) ChangePassword(ctx context.Context, userID uuid.UUID, oldPass, newPass string) error {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPass)); err != nil {
		return ErrInvalidCredentials
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPass), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.users.UpdatePassword(ctx, userID, string(hash))
}

func (s *AuthService) RequestWhatsAppOTP(ctx context.Context, phone, ip string) error {
	methods, err := s.integrations.GetAuthMethods(ctx)
	if err != nil {
		return err
	}
	if !methods.WhatsApp {
		return ErrWhatsAppNotEnabled
	}
	if !s.whatsapp.IsConfigured(ctx) {
		return ErrWhatsAppNotConfigured
	}
	phone = NormalizePhone(phone)
	if len(phone) < 10 {
		return ErrPhoneNotFound
	}

	attempts, _ := s.redis.IncrementOTPAttempts(ctx, phone, 15*time.Minute)
	if attempts > 5 {
		return ErrTooManyAttempts
	}

	user, err := s.users.GetByPhone(ctx, phone)
	if err != nil {
		return ErrPhoneNotFound
	}
	if !user.IsActive {
		return ErrAccountDisabled
	}
	if !user.WhatsAppAuthEnabled {
		return ErrWhatsAppNotEnabled
	}

	code, err := generateOTP()
	if err != nil {
		return err
	}
	authSettings, _ := s.integrations.GetAuthSettings(ctx)
	otpTTL := time.Duration(authSettings.OTPTTLMinutes) * time.Minute
	if err := s.redis.SetOTP(ctx, phone, code, otpTTL); err != nil {
		return err
	}
	if err := s.whatsapp.SendOTP(ctx, phone, code); err != nil {
		_ = s.redis.DeleteOTP(ctx, phone)
		return err
	}
	_ = s.audit.Create(ctx, &domain.AuditLog{
		UserID:    &user.ID,
		Action:    "whatsapp_otp_request",
		Details:   fmt.Sprintf("OTP requested for phone %s", phone),
		IPAddress: ip,
	})
	return nil
}

func (s *AuthService) VerifyWhatsAppOTP(ctx context.Context, phone, code, ip string) (*domain.TokenPair, *domain.User, error) {
	methods, err := s.integrations.GetAuthMethods(ctx)
	if err != nil {
		return nil, nil, err
	}
	if !methods.WhatsApp {
		return nil, nil, ErrWhatsAppNotEnabled
	}

	phone = NormalizePhone(phone)
	if phone == "" || code == "" {
		return nil, nil, ErrInvalidOTP
	}

	attempts, _ := s.redis.IncrementOTPAttempts(ctx, phone, 15*time.Minute)
	if attempts > 10 {
		return nil, nil, ErrTooManyAttempts
	}

	stored, err := s.redis.GetOTP(ctx, phone)
	if err != nil || stored != code {
		return nil, nil, ErrInvalidOTP
	}

	user, err := s.users.GetByPhone(ctx, phone)
	if err != nil {
		return nil, nil, ErrInvalidOTP
	}
	if !user.IsActive || !user.WhatsAppAuthEnabled {
		return nil, nil, ErrAccountDisabled
	}

	_ = s.redis.DeleteOTP(ctx, phone)
	_ = s.redis.ResetOTPAttempts(ctx, phone)

	tokens, err := s.generateTokens(user)
	if err != nil {
		return nil, nil, err
	}
	_ = s.redis.SetRefreshToken(ctx, user.ID.String(), tokens.RefreshToken, s.cfg.JWTRefreshTTL)
	_ = s.audit.Create(ctx, &domain.AuditLog{
		UserID:    &user.ID,
		Action:    "whatsapp_login",
		Details:   fmt.Sprintf("user %s logged in via WhatsApp", user.Email),
		IPAddress: ip,
	})
	return tokens, user, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func (s *AuthService) RequestEmailOTP(ctx context.Context, emailAddr, ip string) error {
	methods, err := s.integrations.GetAuthMethods(ctx)
	if err != nil {
		return err
	}
	if !methods.EmailOTP {
		return ErrEmailOTPNotEnabled
	}
	if !s.email.IsConfigured(ctx) {
		return ErrEmailNotConfigured
	}

	emailAddr = normalizeEmail(emailAddr)
	if emailAddr == "" || !strings.Contains(emailAddr, "@") {
		return ErrEmailNotFound
	}

	attempts, _ := s.redis.IncrementEmailOTPAttempts(ctx, emailAddr, 15*time.Minute)
	if attempts > 5 {
		return ErrTooManyAttempts
	}

	user, err := s.users.GetByEmail(ctx, emailAddr)
	if err != nil {
		return ErrEmailNotFound
	}
	if !user.IsActive {
		return ErrAccountDisabled
	}

	authSettings, err := s.integrations.GetAuthSettings(ctx)
	if err != nil {
		return err
	}

	code, err := generateOTP()
	if err != nil {
		return err
	}

	magicToken := uuid.New().String()
	otpTTL := time.Duration(authSettings.OTPTTLMinutes) * time.Minute
	linkTTL := time.Duration(authSettings.MagicLinkTTLMinutes) * time.Minute

	if err := s.redis.SetEmailOTP(ctx, emailAddr, code, otpTTL); err != nil {
		return err
	}
	if err := s.redis.SetEmailMagicLink(ctx, magicToken, emailAddr, linkTTL); err != nil {
		_ = s.redis.DeleteEmailOTP(ctx, emailAddr)
		return err
	}

	magicLink := fmt.Sprintf("%s/auth/email-link?token=%s", authSettings.AppURL, magicToken)
	if err := s.email.SendAuthEmail(ctx, emailAddr, code, magicLink, authSettings.OTPTTLMinutes, authSettings.MagicLinkTTLMinutes); err != nil {
		_ = s.redis.DeleteEmailOTP(ctx, emailAddr)
		_ = s.redis.DeleteEmailMagicLink(ctx, magicToken)
		return err
	}

	_ = s.audit.Create(ctx, &domain.AuditLog{
		UserID:    &user.ID,
		Action:    "email_otp_request",
		Details:   fmt.Sprintf("OTP requested for email %s", emailAddr),
		IPAddress: ip,
	})
	return nil
}

func (s *AuthService) VerifyEmailOTP(ctx context.Context, emailAddr, code, ip string) (*domain.TokenPair, *domain.User, error) {
	methods, err := s.integrations.GetAuthMethods(ctx)
	if err != nil {
		return nil, nil, err
	}
	if !methods.EmailOTP {
		return nil, nil, ErrEmailOTPNotEnabled
	}

	emailAddr = normalizeEmail(emailAddr)
	if emailAddr == "" || code == "" {
		return nil, nil, ErrInvalidOTP
	}

	attempts, _ := s.redis.IncrementEmailOTPAttempts(ctx, emailAddr, 15*time.Minute)
	if attempts > 10 {
		return nil, nil, ErrTooManyAttempts
	}

	stored, err := s.redis.GetEmailOTP(ctx, emailAddr)
	if err != nil || stored != code {
		return nil, nil, ErrInvalidOTP
	}

	user, err := s.users.GetByEmail(ctx, emailAddr)
	if err != nil {
		return nil, nil, ErrInvalidOTP
	}
	if !user.IsActive {
		return nil, nil, ErrAccountDisabled
	}

	_ = s.redis.DeleteEmailOTP(ctx, emailAddr)
	_ = s.redis.ResetEmailOTPAttempts(ctx, emailAddr)

	return s.completeEmailLogin(ctx, user, "email_otp_login", ip)
}

func (s *AuthService) VerifyEmailMagicLink(ctx context.Context, token, ip string) (*domain.TokenPair, *domain.User, error) {
	methods, err := s.integrations.GetAuthMethods(ctx)
	if err != nil {
		return nil, nil, err
	}
	if !methods.EmailOTP {
		return nil, nil, ErrEmailOTPNotEnabled
	}

	if token == "" {
		return nil, nil, ErrInvalidMagicLink
	}

	emailAddr, err := s.redis.GetEmailMagicLink(ctx, token)
	if err != nil {
		return nil, nil, ErrInvalidMagicLink
	}

	user, err := s.users.GetByEmail(ctx, emailAddr)
	if err != nil {
		return nil, nil, ErrInvalidMagicLink
	}
	if !user.IsActive {
		return nil, nil, ErrAccountDisabled
	}

	_ = s.redis.DeleteEmailMagicLink(ctx, token)
	_ = s.redis.DeleteEmailOTP(ctx, emailAddr)
	_ = s.redis.ResetEmailOTPAttempts(ctx, emailAddr)

	return s.completeEmailLogin(ctx, user, "email_magic_link_login", ip)
}

func (s *AuthService) completeEmailLogin(ctx context.Context, user *domain.User, action, ip string) (*domain.TokenPair, *domain.User, error) {
	tokens, err := s.generateTokens(user)
	if err != nil {
		return nil, nil, err
	}
	_ = s.redis.SetRefreshToken(ctx, user.ID.String(), tokens.RefreshToken, s.cfg.JWTRefreshTTL)
	_ = s.audit.Create(ctx, &domain.AuditLog{
		UserID:    &user.ID,
		Action:    action,
		Details:   fmt.Sprintf("user %s logged in via email", user.Email),
		IPAddress: ip,
	})
	return tokens, user, nil
}

func generateOTP() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func (s *AuthService) EnsureAdmin(ctx context.Context) error {
	_, err := s.users.GetByEmail(ctx, s.cfg.AdminEmail)
	if err == nil {
		return nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(s.cfg.AdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.users.Create(ctx, &domain.User{
		Email:        s.cfg.AdminEmail,
		PasswordHash: string(hash),
		DisplayName:  "Administrator",
		Role:         domain.RoleAdmin,
		IsActive:     true,
	})
}

func (s *AuthService) generateTokens(user *domain.User) (*domain.TokenPair, error) {
	now := time.Now()
	accessClaims := &claims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(s.cfg.JWTAccessTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			Subject:   user.ID.String(),
		},
	}
	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString([]byte(s.cfg.JWTSecret))
	if err != nil {
		return nil, err
	}
	refreshToken := uuid.New().String()
	return &domain.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.cfg.JWTAccessTTL.Seconds()),
	}, nil
}
