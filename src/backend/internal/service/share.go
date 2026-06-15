package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strconv"
	"time"

	"speedtest/internal/domain"
	"speedtest/internal/repository"

	"github.com/google/uuid"
)

var ErrShareExpired = errors.New("share link expired")
var ErrShareForbidden = errors.New("not allowed to share this result")

type ShareService struct {
	shares   *repository.ShareRepository
	tests    *repository.TestRepository
	settings *repository.SettingRepository
}

func NewShareService(shares *repository.ShareRepository, tests *repository.TestRepository, settings *repository.SettingRepository) *ShareService {
	return &ShareService{shares: shares, tests: tests, settings: settings}
}

func (s *ShareService) TTLDays(ctx context.Context) int {
	val, err := s.settings.Get(ctx, domain.SettingShareTTLDays)
	if err != nil {
		return domain.DefaultShareTTLDays
	}
	days, err := strconv.Atoi(val)
	if err != nil || days < 1 || days > 365 {
		return domain.DefaultShareTTLDays
	}
	return days
}

func (s *ShareService) CreateShare(ctx context.Context, resultID uuid.UUID, user *domain.User) (*domain.ShareLink, error) {
	result, err := s.tests.GetByID(ctx, resultID)
	if err != nil {
		return nil, err
	}
	if user != nil {
		if !user.Role.IsAdmin() && (result.UserID == nil || *result.UserID != user.ID) {
			return nil, ErrShareForbidden
		}
	}

	if existing, err := s.shares.GetActiveByResultID(ctx, resultID); err == nil {
		return &domain.ShareLink{
			Token:        existing.Token,
			ExpiresAt:    existing.ExpiresAt,
			TestResultID: existing.TestResultID,
		}, nil
	}

	token, err := generateToken()
	if err != nil {
		return nil, err
	}

	ttl := s.TTLDays(ctx)
	expiresAt := time.Now().Add(time.Duration(ttl) * 24 * time.Hour)

	share := &domain.ResultShare{
		TestResultID: resultID,
		Token:        token,
		ExpiresAt:    expiresAt,
	}
	if user != nil {
		share.CreatedBy = &user.ID
	}
	if err := s.shares.Create(ctx, share); err != nil {
		return nil, err
	}

	return &domain.ShareLink{
		Token:        token,
		ExpiresAt:    expiresAt,
		TestResultID: resultID,
	}, nil
}

func (s *ShareService) GetShared(ctx context.Context, token string) (*domain.SharedResult, error) {
	share, err := s.shares.GetByToken(ctx, token)
	if err != nil {
		return nil, err
	}
	if time.Now().After(share.ExpiresAt) {
		return nil, ErrShareExpired
	}

	result, err := s.tests.GetByID(ctx, share.TestResultID)
	if err != nil {
		return nil, err
	}

	sanitizeSharedResult(result)

	return &domain.SharedResult{
		Result:    *result,
		ExpiresAt: share.ExpiresAt,
		SharedAt:  share.CreatedAt,
	}, nil
}

func (s *ShareService) Revoke(ctx context.Context, token string, user *domain.User) error {
	share, err := s.shares.GetByToken(ctx, token)
	if err != nil {
		return err
	}
	if user != nil && !user.Role.IsAdmin() {
		if share.CreatedBy == nil || *share.CreatedBy != user.ID {
			return ErrShareForbidden
		}
	}
	return s.shares.DeleteByToken(ctx, token)
}

func sanitizeSharedResult(r *domain.TestResult) {
	r.UserID = nil
	r.ClientIP = ""
	r.ClientIPv6 = ""
	r.UserAgent = ""
	r.ASN = ""
	r.ISP = ""
}

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
