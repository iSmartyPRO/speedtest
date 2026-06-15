package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return pool, nil
}

func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	queries := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			email VARCHAR(255) UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			display_name VARCHAR(255) NOT NULL DEFAULT '',
			role VARCHAR(50) NOT NULL DEFAULT 'user',
			is_active BOOLEAN NOT NULL DEFAULT true,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS test_results (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			user_id UUID REFERENCES users(id) ON DELETE SET NULL,
			download_mbps DOUBLE PRECISION NOT NULL DEFAULT 0,
			upload_mbps DOUBLE PRECISION NOT NULL DEFAULT 0,
			ping_ms DOUBLE PRECISION NOT NULL DEFAULT 0,
			jitter_ms DOUBLE PRECISION NOT NULL DEFAULT 0,
			packet_loss DOUBLE PRECISION NOT NULL DEFAULT 0,
			client_ip VARCHAR(45) NOT NULL DEFAULT '',
			client_ipv6 VARCHAR(45) NOT NULL DEFAULT '',
			user_agent TEXT NOT NULL DEFAULT '',
			browser VARCHAR(255) NOT NULL DEFAULT '',
			os VARCHAR(255) NOT NULL DEFAULT '',
			asn VARCHAR(100) NOT NULL DEFAULT '',
			isp VARCHAR(255) NOT NULL DEFAULT '',
			location VARCHAR(255) NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_test_results_user_id ON test_results(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_test_results_created_at ON test_results(created_at DESC)`,
		`CREATE TABLE IF NOT EXISTS settings (
			key VARCHAR(100) PRIMARY KEY,
			value TEXT NOT NULL DEFAULT '',
			description TEXT NOT NULL DEFAULT '',
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS audit_logs (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			user_id UUID REFERENCES users(id) ON DELETE SET NULL,
			action VARCHAR(100) NOT NULL,
			details TEXT NOT NULL DEFAULT '',
			ip_address VARCHAR(45) NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs(created_at DESC)`,
		`ALTER TABLE test_results ADD COLUMN IF NOT EXISTS download_avg_mbps DOUBLE PRECISION NOT NULL DEFAULT 0`,
		`ALTER TABLE test_results ADD COLUMN IF NOT EXISTS download_min_mbps DOUBLE PRECISION NOT NULL DEFAULT 0`,
		`ALTER TABLE test_results ADD COLUMN IF NOT EXISTS download_max_mbps DOUBLE PRECISION NOT NULL DEFAULT 0`,
		`ALTER TABLE test_results ADD COLUMN IF NOT EXISTS download_median_mbps DOUBLE PRECISION NOT NULL DEFAULT 0`,
		`ALTER TABLE test_results ADD COLUMN IF NOT EXISTS download_stability INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE test_results ADD COLUMN IF NOT EXISTS upload_avg_mbps DOUBLE PRECISION NOT NULL DEFAULT 0`,
		`ALTER TABLE test_results ADD COLUMN IF NOT EXISTS upload_min_mbps DOUBLE PRECISION NOT NULL DEFAULT 0`,
		`ALTER TABLE test_results ADD COLUMN IF NOT EXISTS upload_max_mbps DOUBLE PRECISION NOT NULL DEFAULT 0`,
		`ALTER TABLE test_results ADD COLUMN IF NOT EXISTS upload_median_mbps DOUBLE PRECISION NOT NULL DEFAULT 0`,
		`ALTER TABLE test_results ADD COLUMN IF NOT EXISTS upload_stability INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE test_results ADD COLUMN IF NOT EXISTS ping_min_ms DOUBLE PRECISION NOT NULL DEFAULT 0`,
		`ALTER TABLE test_results ADD COLUMN IF NOT EXISTS ping_max_ms DOUBLE PRECISION NOT NULL DEFAULT 0`,
		`ALTER TABLE test_results ADD COLUMN IF NOT EXISTS ping_median_ms DOUBLE PRECISION NOT NULL DEFAULT 0`,
		`CREATE TABLE IF NOT EXISTS ip_networks (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			name VARCHAR(255) NOT NULL,
			cidr VARCHAR(50) NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			country_code VARCHAR(2) NOT NULL DEFAULT '',
			asn VARCHAR(100) NOT NULL DEFAULT '',
			isp VARCHAR(255) NOT NULL DEFAULT '',
			location VARCHAR(255) NOT NULL DEFAULT '',
			icon_path VARCHAR(500) NOT NULL DEFAULT '',
			is_active BOOLEAN NOT NULL DEFAULT true,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_ip_networks_cidr ON ip_networks(cidr)`,
		`CREATE TABLE IF NOT EXISTS ip_geodata (
			ip_address VARCHAR(45) PRIMARY KEY,
			country_code VARCHAR(2) NOT NULL DEFAULT '',
			country_name VARCHAR(100) NOT NULL DEFAULT '',
			city VARCHAR(100) NOT NULL DEFAULT '',
			asn VARCHAR(100) NOT NULL DEFAULT '',
			isp VARCHAR(255) NOT NULL DEFAULT '',
			network_id UUID REFERENCES ip_networks(id) ON DELETE SET NULL,
			source VARCHAR(50) NOT NULL DEFAULT 'geoip',
			lookup_count INTEGER NOT NULL DEFAULT 1,
			first_seen TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			last_seen TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_ip_geodata_country ON ip_geodata(country_code)`,
		`CREATE INDEX IF NOT EXISTS idx_ip_geodata_last_seen ON ip_geodata(last_seen DESC)`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS first_name VARCHAR(255) NOT NULL DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS last_name VARCHAR(255) NOT NULL DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS phone VARCHAR(20) NOT NULL DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS department VARCHAR(255) NOT NULL DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS position VARCHAR(255) NOT NULL DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS notes TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS whatsapp_auth_enabled BOOLEAN NOT NULL DEFAULT false`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_users_phone ON users(phone) WHERE phone <> ''`,
		`CREATE TABLE IF NOT EXISTS result_shares (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			test_result_id UUID NOT NULL REFERENCES test_results(id) ON DELETE CASCADE,
			token VARCHAR(64) UNIQUE NOT NULL,
			created_by UUID REFERENCES users(id) ON DELETE SET NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_result_shares_token ON result_shares(token)`,
		`CREATE INDEX IF NOT EXISTS idx_result_shares_result ON result_shares(test_result_id)`,
		`CREATE INDEX IF NOT EXISTS idx_result_shares_expires ON result_shares(expires_at)`,
		`INSERT INTO settings (key, value, description, updated_at)
		 VALUES ('share.ttl_days', '10', 'Срок действия ссылки «Поделиться» (дней)', NOW())
		 ON CONFLICT (key) DO NOTHING`,
	}
	for _, q := range queries {
		if _, err := pool.Exec(ctx, q); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}
	return nil
}
