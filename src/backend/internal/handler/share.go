package handler

import (
	"errors"

	"speedtest/internal/middleware"
	"speedtest/internal/repository"
	"speedtest/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func (h *Handlers) CreateShare(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return badRequest(c, "invalid result id")
	}
	user := middleware.GetUser(c)
	link, err := h.shares.CreateShare(c.Context(), id, user)
	if errors.Is(err, repository.ErrNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "result not found"})
	}
	if errors.Is(err, service.ErrShareForbidden) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "not allowed"})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create share link"})
	}
	return c.Status(fiber.StatusCreated).JSON(link)
}

func (h *Handlers) GetSharedResult(c *fiber.Ctx) error {
	token := c.Params("token")
	if token == "" {
		return badRequest(c, "token required")
	}
	shared, err := h.shares.GetShared(c.Context(), token)
	if errors.Is(err, repository.ErrNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "share link not found"})
	}
	if errors.Is(err, service.ErrShareExpired) {
		return c.Status(fiber.StatusGone).JSON(fiber.Map{"error": "share link expired"})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to load shared result"})
	}
	return c.JSON(shared)
}

func (h *Handlers) RevokeShare(c *fiber.Ctx) error {
	token := c.Params("token")
	if token == "" {
		return badRequest(c, "token required")
	}
	user := middleware.GetUser(c)
	if user == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}
	if err := h.shares.Revoke(c.Context(), token, user); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "share link not found"})
		}
		if errors.Is(err, service.ErrShareForbidden) {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "not allowed"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to revoke"})
	}
	return c.JSON(fiber.Map{"message": "share link revoked"})
}

func (h *Handlers) GetShareSettings(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"ttl_days": h.shares.TTLDays(c.Context()),
	})
}
