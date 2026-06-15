package repository

import (
	"context"
	"errors"
	"time"

	"speedtest/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ShareRepository struct {
	pool *pgxpool.Pool
}

func NewShareRepository(pool *pgxpool.Pool) *ShareRepository {
	return &ShareRepository{pool: pool}
}

func (r *ShareRepository) Create(ctx context.Context, s *domain.ResultShare) error {
	s.ID = uuid.New()
	s.CreatedAt = time.Now()
	_, err := r.pool.Exec(ctx,
		`INSERT INTO result_shares (id, test_result_id, token, created_by, expires_at, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		s.ID, s.TestResultID, s.Token, s.CreatedBy, s.ExpiresAt, s.CreatedAt,
	)
	return err
}

func (r *ShareRepository) GetByToken(ctx context.Context, token string) (*domain.ResultShare, error) {
	s := &domain.ResultShare{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, test_result_id, token, created_by, expires_at, created_at
		 FROM result_shares WHERE token = $1`, token,
	).Scan(&s.ID, &s.TestResultID, &s.Token, &s.CreatedBy, &s.ExpiresAt, &s.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return s, err
}

func (r *ShareRepository) GetActiveByResultID(ctx context.Context, resultID uuid.UUID) (*domain.ResultShare, error) {
	s := &domain.ResultShare{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, test_result_id, token, created_by, expires_at, created_at
		 FROM result_shares
		 WHERE test_result_id = $1 AND expires_at > NOW()
		 ORDER BY created_at DESC LIMIT 1`, resultID,
	).Scan(&s.ID, &s.TestResultID, &s.Token, &s.CreatedBy, &s.ExpiresAt, &s.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return s, err
}

func (r *ShareRepository) DeleteByToken(ctx context.Context, token string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM result_shares WHERE token = $1`, token)
	return err
}
