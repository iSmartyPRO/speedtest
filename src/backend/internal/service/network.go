package service

import (
	"context"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"strings"

	"speedtest/internal/domain"
	"speedtest/internal/repository"

	"github.com/google/uuid"
)

type NetworkService struct {
	networks *repository.NetworkRepository
	geo      *repository.GeoDataRepository
	geoip    *GeoIPService
	iconsDir string
	audit    *repository.AuditRepository
}

func NewNetworkService(networks *repository.NetworkRepository, geo *repository.GeoDataRepository, geoip *GeoIPService, iconsDir string, audit *repository.AuditRepository) *NetworkService {
	return &NetworkService{networks: networks, geo: geo, geoip: geoip, iconsDir: iconsDir, audit: audit}
}

func (s *NetworkService) List(ctx context.Context, limit, offset int) ([]domain.IPNetwork, error) {
	return s.networks.List(ctx, limit, offset)
}

func (s *NetworkService) Get(ctx context.Context, id uuid.UUID) (*domain.IPNetwork, error) {
	return s.networks.GetByID(ctx, id)
}

func (s *NetworkService) Create(ctx context.Context, actor *domain.User, n *domain.IPNetwork, ip string) error {
	if err := validateCIDR(n.CIDR); err != nil {
		return err
	}
	if err := s.networks.Create(ctx, n); err != nil {
		return err
	}
	_ = s.geoip.ReloadNetworks(ctx)
	_ = s.audit.Create(ctx, &domain.AuditLog{
		UserID:    &actor.ID,
		Action:    "network_create",
		Details:   fmt.Sprintf("created network %s (%s)", n.Name, n.CIDR),
		IPAddress: ip,
	})
	return nil
}

func (s *NetworkService) Update(ctx context.Context, actor *domain.User, n *domain.IPNetwork, ip string) error {
	if err := validateCIDR(n.CIDR); err != nil {
		return err
	}
	if err := s.networks.Update(ctx, n); err != nil {
		return err
	}
	_ = s.geoip.ReloadNetworks(ctx)
	_ = s.audit.Create(ctx, &domain.AuditLog{
		UserID:    &actor.ID,
		Action:    "network_update",
		Details:   fmt.Sprintf("updated network %s (%s)", n.Name, n.CIDR),
		IPAddress: ip,
	})
	return nil
}

func (s *NetworkService) Delete(ctx context.Context, actor *domain.User, id uuid.UUID, ip string) error {
	n, err := s.networks.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if err := s.networks.Delete(ctx, id); err != nil {
		return err
	}
	_ = s.geoip.ReloadNetworks(ctx)
	_ = s.audit.Create(ctx, &domain.AuditLog{
		UserID:    &actor.ID,
		Action:    "network_delete",
		Details:   fmt.Sprintf("deleted network %s (%s)", n.Name, n.CIDR),
		IPAddress: ip,
	})
	return nil
}

func (s *NetworkService) SaveIcon(filename string, data []byte) (string, error) {
	if err := os.MkdirAll(s.iconsDir, 0755); err != nil {
		return "", err
	}
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".svg", ".png", ".jpg", ".jpeg", ".webp":
	default:
		return "", fmt.Errorf("unsupported icon format: %s", ext)
	}
	if len(data) > 512*1024 {
		return "", fmt.Errorf("icon too large (max 512KB)")
	}
	id := uuid.New().String()
	safeName := id + ext
	path := filepath.Join(s.iconsDir, safeName)
	if err := os.WriteFile(path, data, 0644); err != nil {
		return "", err
	}
	return "/api/v1/icons/" + safeName, nil
}

func (s *NetworkService) ListUploadedIcons() ([]string, error) {
	if err := os.MkdirAll(s.iconsDir, 0755); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(s.iconsDir)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		switch ext {
		case ".svg", ".png", ".jpg", ".jpeg", ".webp":
			paths = append(paths, "/api/v1/icons/"+e.Name())
		}
	}
	return paths, nil
}

func (s *NetworkService) GetGeoStats(ctx context.Context) (map[string]int, error) {
	return s.geoip.GetGeoStats(ctx)
}

func (s *NetworkService) ListGeoData(ctx context.Context, limit, offset int) ([]domain.IPGeoData, error) {
	return s.geo.List(ctx, limit, offset)
}

func validateCIDR(cidr string) error {
	if _, err := netip.ParsePrefix(cidr); err != nil {
		return fmt.Errorf("invalid CIDR: %s", cidr)
	}
	return nil
}
