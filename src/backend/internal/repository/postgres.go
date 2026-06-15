package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"speedtest/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

const userColumns = `id, email, password_hash, display_name, first_name, last_name, phone,
 department, position, notes, whatsapp_auth_enabled, role, is_active, created_at, updated_at`

func scanUser(row pgx.Row) (*domain.User, error) {
	u := &domain.User{}
	err := row.Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.FirstName, &u.LastName, &u.Phone,
		&u.Department, &u.Position, &u.Notes, &u.WhatsAppAuthEnabled, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return u, err
}

func (r *UserRepository) Create(ctx context.Context, u *domain.User) error {
	u.ID = uuid.New()
	now := time.Now()
	u.CreatedAt = now
	u.UpdatedAt = now
	_, err := r.pool.Exec(ctx,
		`INSERT INTO users (`+userColumns+`)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`,
		u.ID, u.Email, u.PasswordHash, u.DisplayName, u.FirstName, u.LastName, u.Phone,
		u.Department, u.Position, u.Notes, u.WhatsAppAuthEnabled, u.Role, u.IsActive, u.CreatedAt, u.UpdatedAt,
	)
	return err
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	return scanUser(r.pool.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE lower(email) = lower($1)`, email,
	))
}

func (r *UserRepository) GetByPhone(ctx context.Context, phone string) (*domain.User, error) {
	return scanUser(r.pool.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE phone = $1`, phone,
	))
}

func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return scanUser(r.pool.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE id = $1`, id,
	))
}

func (r *UserRepository) List(ctx context.Context, limit, offset int) ([]domain.User, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+userColumns+` FROM users ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []domain.User
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(
			&u.ID, &u.Email, &u.PasswordHash, &u.DisplayName, &u.FirstName, &u.LastName, &u.Phone,
			&u.Department, &u.Position, &u.Notes, &u.WhatsAppAuthEnabled, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt,
		); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *UserRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&count)
	return count, err
}

func (r *UserRepository) Update(ctx context.Context, u *domain.User) error {
	u.UpdatedAt = time.Now()
	_, err := r.pool.Exec(ctx,
		`UPDATE users SET email=$2, display_name=$3, first_name=$4, last_name=$5, phone=$6,
		 department=$7, position=$8, notes=$9, whatsapp_auth_enabled=$10, role=$11, is_active=$12, updated_at=$13
		 WHERE id=$1`,
		u.ID, u.Email, u.DisplayName, u.FirstName, u.LastName, u.Phone,
		u.Department, u.Position, u.Notes, u.WhatsAppAuthEnabled, u.Role, u.IsActive, u.UpdatedAt,
	)
	return err
}

func (r *UserRepository) UpdatePassword(ctx context.Context, id uuid.UUID, hash string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE users SET password_hash=$2, updated_at=$3 WHERE id=$1`,
		id, hash, time.Now(),
	)
	return err
}

func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	return err
}

type TestRepository struct {
	pool *pgxpool.Pool
}

func NewTestRepository(pool *pgxpool.Pool) *TestRepository {
	return &TestRepository{pool: pool}
}

const testResultColumns = `id, user_id, download_mbps, upload_mbps, ping_ms, jitter_ms, packet_loss,
 download_avg_mbps, download_min_mbps, download_max_mbps, download_median_mbps, download_stability,
 upload_avg_mbps, upload_min_mbps, upload_max_mbps, upload_median_mbps, upload_stability,
 ping_min_ms, ping_max_ms, ping_median_ms,
 client_ip, client_ipv6, user_agent, browser, os, asn, isp, location, created_at`

func (r *TestRepository) Create(ctx context.Context, t *domain.TestResult) error {
	t.ID = uuid.New()
	t.CreatedAt = time.Now()
	_, err := r.pool.Exec(ctx,
		`INSERT INTO test_results (`+testResultColumns+`)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28,$29)`,
		t.ID, t.UserID, t.DownloadMbps, t.UploadMbps, t.PingMs, t.JitterMs, t.PacketLoss,
		t.DownloadAvgMbps, t.DownloadMinMbps, t.DownloadMaxMbps, t.DownloadMedianMbps, t.DownloadStability,
		t.UploadAvgMbps, t.UploadMinMbps, t.UploadMaxMbps, t.UploadMedianMbps, t.UploadStability,
		t.PingMinMs, t.PingMaxMs, t.PingMedianMs,
		t.ClientIP, t.ClientIPv6, t.UserAgent, t.Browser, t.OS, t.ASN, t.ISP, t.Location, t.CreatedAt,
	)
	return err
}

func (r *TestRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.TestResult, error) {
	t := &domain.TestResult{}
	err := r.pool.QueryRow(ctx,
		`SELECT `+testResultColumns+` FROM test_results WHERE id = $1`, id,
	).Scan(
		&t.ID, &t.UserID, &t.DownloadMbps, &t.UploadMbps, &t.PingMs, &t.JitterMs, &t.PacketLoss,
		&t.DownloadAvgMbps, &t.DownloadMinMbps, &t.DownloadMaxMbps, &t.DownloadMedianMbps, &t.DownloadStability,
		&t.UploadAvgMbps, &t.UploadMinMbps, &t.UploadMaxMbps, &t.UploadMedianMbps, &t.UploadStability,
		&t.PingMinMs, &t.PingMaxMs, &t.PingMedianMs,
		&t.ClientIP, &t.ClientIPv6, &t.UserAgent, &t.Browser, &t.OS, &t.ASN, &t.ISP, &t.Location, &t.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return t, err
}

func (r *TestRepository) ListByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]domain.TestResult, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+testResultColumns+` FROM test_results WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		userID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTests(rows)
}

func (r *TestRepository) ListAll(ctx context.Context, limit, offset int) ([]domain.TestResult, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+testResultColumns+` FROM test_results ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTests(rows)
}

func scanTests(rows pgx.Rows) ([]domain.TestResult, error) {
	var tests []domain.TestResult
	for rows.Next() {
		var t domain.TestResult
		if err := rows.Scan(
			&t.ID, &t.UserID, &t.DownloadMbps, &t.UploadMbps, &t.PingMs, &t.JitterMs, &t.PacketLoss,
			&t.DownloadAvgMbps, &t.DownloadMinMbps, &t.DownloadMaxMbps, &t.DownloadMedianMbps, &t.DownloadStability,
			&t.UploadAvgMbps, &t.UploadMinMbps, &t.UploadMaxMbps, &t.UploadMedianMbps, &t.UploadStability,
			&t.PingMinMs, &t.PingMaxMs, &t.PingMedianMs,
			&t.ClientIP, &t.ClientIPv6, &t.UserAgent, &t.Browser, &t.OS, &t.ASN, &t.ISP, &t.Location, &t.CreatedAt,
		); err != nil {
			return nil, err
		}
		tests = append(tests, t)
	}
	return tests, rows.Err()
}

func (r *TestRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM test_results`).Scan(&count)
	return count, err
}

func (r *TestRepository) Statistics(ctx context.Context) (*domain.Statistics, error) {
	s := &domain.Statistics{}
	err := r.pool.QueryRow(ctx, `
		SELECT
			COUNT(*),
			COALESCE(AVG(download_mbps), 0),
			COALESCE(AVG(upload_mbps), 0),
			COALESCE(AVG(ping_ms), 0),
			COUNT(*) FILTER (WHERE created_at >= CURRENT_DATE)
		FROM test_results`,
	).Scan(&s.TotalTests, &s.AvgDownloadMbps, &s.AvgUploadMbps, &s.AvgPingMs, &s.TestsToday)
	return s, err
}

type SettingRepository struct {
	pool *pgxpool.Pool
}

func NewSettingRepository(pool *pgxpool.Pool) *SettingRepository {
	return &SettingRepository{pool: pool}
}

func (r *SettingRepository) Get(ctx context.Context, key string) (string, error) {
	var value string
	err := r.pool.QueryRow(ctx, `SELECT value FROM settings WHERE key = $1`, key).Scan(&value)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return value, err
}

func (r *SettingRepository) GetAll(ctx context.Context) ([]domain.Setting, error) {
	rows, err := r.pool.Query(ctx, `SELECT key, value, description, updated_at FROM settings ORDER BY key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var settings []domain.Setting
	for rows.Next() {
		var s domain.Setting
		if err := rows.Scan(&s.Key, &s.Value, &s.Description, &s.UpdatedAt); err != nil {
			return nil, err
		}
		settings = append(settings, s)
	}
	return settings, rows.Err()
}

func (r *SettingRepository) Upsert(ctx context.Context, s *domain.Setting) error {
	s.UpdatedAt = time.Now()
	_, err := r.pool.Exec(ctx,
		`INSERT INTO settings (key, value, description, updated_at) VALUES ($1,$2,$3,$4)
		 ON CONFLICT (key) DO UPDATE SET value=$2, description=$3, updated_at=$4`,
		s.Key, s.Value, s.Description, s.UpdatedAt,
	)
	return err
}

type AuditRepository struct {
	pool *pgxpool.Pool
}

func NewAuditRepository(pool *pgxpool.Pool) *AuditRepository {
	return &AuditRepository{pool: pool}
}

func (r *AuditRepository) Create(ctx context.Context, log *domain.AuditLog) error {
	log.ID = uuid.New()
	log.CreatedAt = time.Now()
	_, err := r.pool.Exec(ctx,
		`INSERT INTO audit_logs (id, user_id, action, details, ip_address, created_at) VALUES ($1,$2,$3,$4,$5,$6)`,
		log.ID, log.UserID, log.Action, log.Details, log.IPAddress, log.CreatedAt,
	)
	return err
}

func (r *AuditRepository) List(ctx context.Context, limit, offset int) ([]domain.AuditLog, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, user_id, action, details, ip_address, created_at
		 FROM audit_logs ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var logs []domain.AuditLog
	for rows.Next() {
		var l domain.AuditLog
		if err := rows.Scan(&l.ID, &l.UserID, &l.Action, &l.Details, &l.IPAddress, &l.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	return logs, rows.Err()
}

func (r *AuditRepository) ExportCSV(ctx context.Context) (string, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT action, details, ip_address, created_at FROM audit_logs ORDER BY created_at DESC LIMIT 10000`,
	)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	csv := "action,details,ip_address,created_at\n"
	for rows.Next() {
		var action, details, ip string
		var createdAt time.Time
		if err := rows.Scan(&action, &details, &ip, &createdAt); err != nil {
			return "", err
		}
		csv += fmt.Sprintf("%q,%q,%q,%s\n", action, details, ip, createdAt.Format(time.RFC3339))
	}
	return csv, rows.Err()
}
