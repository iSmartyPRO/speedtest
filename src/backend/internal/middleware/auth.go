package middleware

import (
	"strings"

	"speedtest/internal/config"
	"speedtest/internal/domain"
	"speedtest/internal/repository"
	"speedtest/internal/service"

	"github.com/gofiber/fiber/v2"
)

const UserContextKey = "user"

func SecurityHeaders() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-Frame-Options", "DENY")
		c.Set("X-XSS-Protection", "1; mode=block")
		c.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline' 'unsafe-eval'; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src 'self' https://fonts.gstatic.com")
		return c.Next()
	}
}

func isSpeedTestProbe(path string) bool {
	switch path {
	case "/api/v1/speedtest/download", "/api/v1/speedtest/upload", "/api/v1/speedtest/ping":
		return true
	default:
		return false
	}
}

func RateLimit(cfg *config.Config, redis *repository.RedisRepository) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if isSpeedTestProbe(c.Path()) {
			return c.Next()
		}
		key := ClientIP(c) + ":" + c.Path()
		allowed, err := redis.RateLimit(c.Context(), key, cfg.RateLimitMax, cfg.RateLimitWindow)
		if err != nil || !allowed {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{"error": "rate limit exceeded"})
		}
		return c.Next()
	}
}

func AuthRequired(auth *service.AuthService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		token := extractToken(c)
		if token == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
		}
		user, err := auth.ValidateToken(c.Context(), token)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
		}
		c.Locals(UserContextKey, user)
		return c.Next()
	}
}

func OptionalAuth(auth *service.AuthService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		token := extractToken(c)
		if token != "" {
			if user, err := auth.ValidateToken(c.Context(), token); err == nil {
				c.Locals(UserContextKey, user)
			}
		}
		return c.Next()
	}
}

func RequireRole(roles ...domain.Role) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, ok := c.Locals(UserContextKey).(*domain.User)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
		}
		for _, role := range roles {
			if user.Role == role {
				return c.Next()
			}
		}
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "forbidden"})
	}
}

func RequireAdminView() fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, ok := c.Locals(UserContextKey).(*domain.User)
		if !ok || !user.Role.CanViewAdmin() {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "forbidden"})
		}
		return c.Next()
	}
}

func RequireUserManagement() fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, ok := c.Locals(UserContextKey).(*domain.User)
		if !ok || !user.Role.CanManageUsers() {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "forbidden"})
		}
		return c.Next()
	}
}

func extractToken(c *fiber.Ctx) string {
	auth := c.Get("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimPrefix(auth, "Bearer ")
	}
	return c.Cookies("access_token")
}

func GetUser(c *fiber.Ctx) *domain.User {
	user, _ := c.Locals(UserContextKey).(*domain.User)
	return user
}
