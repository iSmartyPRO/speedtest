package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	ServerPort      string
	StaticDir       string
	DatabaseURL     string
	RedisURL        string
	JWTSecret      string
	JWTAccessTTL   time.Duration
	JWTRefreshTTL  time.Duration
	AdminEmail     string
	AdminPassword  string
	AllowedOrigins string
	RateLimitMax   int
	RateLimitWindow time.Duration
	IperfHost      string
	IperfPort      string
	GeoIPDBPath       string
	IconsDir          string
	WhatsAppGWURL     string
	WhatsAppGWAPIKey  string
}

func Load() *Config {
	return &Config{
		ServerPort:      getEnv("SERVER_PORT", "8080"),
		StaticDir:       getEnv("STATIC_DIR", "./web"),
		DatabaseURL:     getEnv("DATABASE_URL", "postgres://speedtest:speedtest@postgres:5432/speedtest?sslmode=disable"),
		RedisURL:        getEnv("REDIS_URL", "redis://127.0.0.1:6379/0"),
		JWTSecret:       getEnv("JWT_SECRET", "change-me-in-production"),
		JWTAccessTTL:    getDuration("JWT_ACCESS_TTL", 15*time.Minute),
		JWTRefreshTTL:   getDuration("JWT_REFRESH_TTL", 7*24*time.Hour),
		AdminEmail:      getEnv("ADMIN_EMAIL", "admin@speedtest.local"),
		AdminPassword:   getEnv("ADMIN_PASSWORD", "admin123"),
		AllowedOrigins:  getEnv("ALLOWED_ORIGINS", "http://localhost"),
		RateLimitMax:    getInt("RATE_LIMIT_MAX", 100),
		RateLimitWindow: getDuration("RATE_LIMIT_WINDOW", time.Minute),
		IperfHost:       getEnv("IPERF_HOST", "127.0.0.1"),
		IperfPort:       getEnv("IPERF_PORT", "5201"),
		GeoIPDBPath:     getEnv("GEOIP_DB_PATH", "/app/data/geoip/GeoLite2-Country.mmdb"),
		IconsDir:         getEnv("ICONS_DIR", "/data/icons"),
		WhatsAppGWURL:      getEnv("WHATSAPP_GW_URL", ""),
		WhatsAppGWAPIKey:   getEnv("WHATSAPP_GW_API_KEY", ""),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func getDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
