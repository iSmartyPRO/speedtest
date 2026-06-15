package handler

import (
	"speedtest/internal/domain"
	"speedtest/internal/middleware"

	"github.com/gofiber/fiber/v2"
)

func (h *Handlers) GetLocales(c *fiber.Ctx) error {
	cfg, err := h.locales.GetPublic(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch locales"})
	}
	return c.JSON(cfg)
}

func (h *Handlers) GetLocalesSettings(c *fiber.Ctx) error {
	cfg, err := h.locales.Get(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch locales"})
	}
	return c.JSON(cfg)
}

func (h *Handlers) UpdateLocalesSettings(c *fiber.Ctx) error {
	user := middleware.GetUser(c)
	var req domain.LocalesConfig
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if err := h.locales.Update(c.Context(), user, req, middleware.ClientIP(c)); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	cfg, _ := h.locales.Get(c.Context())
	return c.JSON(cfg)
}
