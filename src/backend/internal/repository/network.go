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

type NetworkRepository struct {
	pool *pgxpool.Pool
}

func NewNetworkRepository(pool *pgxpool.Pool) *NetworkRepository {
	return &NetworkRepository{pool: pool}
}

func (r *NetworkRepository) Create(ctx context.Context, n *domain.IPNetwork) error {
	n.ID = uuid.New()
	now := time.Now()
	n.CreatedAt = now
	n.UpdatedAt = now
	_, err := r.pool.Exec(ctx,
		`INSERT INTO ip_networks (id, name, cidr, description, country_code, asn, isp, location, icon_path, is_active, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		n.ID, n.Name, n.CIDR, n.Description, n.CountryCode, n.ASN, n.ISP, n.Location, n.IconPath, n.IsActive, n.CreatedAt, n.UpdatedAt,
	)
	return err
}

func (r *NetworkRepository) Update(ctx context.Context, n *domain.IPNetwork) error {
	n.UpdatedAt = time.Now()
	_, err := r.pool.Exec(ctx,
		`UPDATE ip_networks SET name=$2, cidr=$3, description=$4, country_code=$5, asn=$6, isp=$7, location=$8, icon_path=$9, is_active=$10, updated_at=$11
		 WHERE id=$1`,
		n.ID, n.Name, n.CIDR, n.Description, n.CountryCode, n.ASN, n.ISP, n.Location, n.IconPath, n.IsActive, n.UpdatedAt,
	)
	return err
}

func (r *NetworkRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM ip_networks WHERE id=$1`, id)
	return err
}

func (r *NetworkRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.IPNetwork, error) {
	n := &domain.IPNetwork{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, cidr, description, country_code, asn, isp, location, icon_path, is_active, created_at, updated_at
		 FROM ip_networks WHERE id=$1`, id,
	).Scan(&n.ID, &n.Name, &n.CIDR, &n.Description, &n.CountryCode, &n.ASN, &n.ISP, &n.Location, &n.IconPath, &n.IsActive, &n.CreatedAt, &n.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return n, err
}

func (r *NetworkRepository) List(ctx context.Context, limit, offset int) ([]domain.IPNetwork, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, cidr, description, country_code, asn, isp, location, icon_path, is_active, created_at, updated_at
		 FROM ip_networks ORDER BY name ASC LIMIT $1 OFFSET $2`, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanNetworks(rows)
}

func (r *NetworkRepository) ListActive(ctx context.Context) ([]domain.IPNetwork, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, cidr, description, country_code, asn, isp, location, icon_path, is_active, created_at, updated_at
		 FROM ip_networks WHERE is_active=true ORDER BY name ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanNetworks(rows)
}

func scanNetworks(rows pgx.Rows) ([]domain.IPNetwork, error) {
	nets := make([]domain.IPNetwork, 0)
	for rows.Next() {
		var n domain.IPNetwork
		if err := rows.Scan(&n.ID, &n.Name, &n.CIDR, &n.Description, &n.CountryCode, &n.ASN, &n.ISP, &n.Location, &n.IconPath, &n.IsActive, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		nets = append(nets, n)
	}
	return nets, rows.Err()
}

type GeoDataRepository struct {
	pool *pgxpool.Pool
}

func NewGeoDataRepository(pool *pgxpool.Pool) *GeoDataRepository {
	return &GeoDataRepository{pool: pool}
}

func (r *GeoDataRepository) Upsert(ctx context.Context, g *domain.IPGeoData) error {
	now := time.Now()
	_, err := r.pool.Exec(ctx,
		`INSERT INTO ip_geodata (ip_address, country_code, country_name, city, asn, isp, source, lookup_count, first_seen, last_seen)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, 1, $8, $8)
		 ON CONFLICT (ip_address) DO UPDATE SET
		   country_code = CASE WHEN EXCLUDED.country_code != '' THEN EXCLUDED.country_code ELSE ip_geodata.country_code END,
		   country_name = CASE WHEN EXCLUDED.country_name != '' THEN EXCLUDED.country_name ELSE ip_geodata.country_name END,
		   asn = CASE WHEN EXCLUDED.asn != '' THEN EXCLUDED.asn ELSE ip_geodata.asn END,
		   isp = CASE WHEN EXCLUDED.isp != '' THEN EXCLUDED.isp ELSE ip_geodata.isp END,
		   source = EXCLUDED.source,
		   lookup_count = ip_geodata.lookup_count + 1,
		   last_seen = EXCLUDED.last_seen`,
		g.IPAddress, g.CountryCode, g.CountryName, g.City, g.ASN, g.ISP, g.Source, now,
	)
	return err
}

func (r *GeoDataRepository) Get(ctx context.Context, ip string) (*domain.IPGeoData, error) {
	g := &domain.IPGeoData{}
	err := r.pool.QueryRow(ctx,
		`SELECT ip_address, country_code, country_name, city, asn, isp, source, lookup_count, first_seen, last_seen
		 FROM ip_geodata WHERE ip_address=$1`, ip,
	).Scan(&g.IPAddress, &g.CountryCode, &g.CountryName, &g.City, &g.ASN, &g.ISP, &g.Source, &g.LookupCount, &g.FirstSeen, &g.LastSeen)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return g, err
}

func (r *GeoDataRepository) CountByCountry(ctx context.Context) (map[string]int, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT country_code, COUNT(*) FROM ip_geodata WHERE country_code != '' GROUP BY country_code ORDER BY COUNT(*) DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make(map[string]int)
	for rows.Next() {
		var code string
		var count int
		if err := rows.Scan(&code, &count); err != nil {
			return nil, err
		}
		result[code] = count
	}
	return result, rows.Err()
}

func (r *GeoDataRepository) List(ctx context.Context, limit, offset int) ([]domain.IPGeoData, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT ip_address, country_code, country_name, city, asn, isp, source, lookup_count, first_seen, last_seen
		 FROM ip_geodata ORDER BY last_seen DESC LIMIT $1 OFFSET $2`, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]domain.IPGeoData, 0)
	for rows.Next() {
		var g domain.IPGeoData
		if err := rows.Scan(&g.IPAddress, &g.CountryCode, &g.CountryName, &g.City, &g.ASN, &g.ISP, &g.Source, &g.LookupCount, &g.FirstSeen, &g.LastSeen); err != nil {
			return nil, err
		}
		items = append(items, g)
	}
	return items, rows.Err()
}
