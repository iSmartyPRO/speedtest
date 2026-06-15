package handler

import (
	"net"
	"os"
	"path/filepath"
	"strings"

	"speedtest/internal/domain"
	"speedtest/internal/middleware"
	"speedtest/internal/repository"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func extractIPv6(c *fiber.Ctx) string {
	for _, h := range []string{"X-Forwarded-For", "X-Real-IP"} {
		for _, part := range strings.Split(c.Get(h), ",") {
			ip := strings.TrimSpace(part)
			if parsed := net.ParseIP(ip); parsed != nil && parsed.To4() == nil {
				return ip
			}
		}
	}
	if ip := net.ParseIP(c.IP()); ip != nil && ip.To4() == nil {
		return c.IP()
	}
	return ""
}

func (h *Handlers) ListNetworks(c *fiber.Ctx) error {
	limit, offset := pagination(c)
	nets, err := h.networks.List(c.Context(), limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list networks"})
	}
	return c.JSON(nets)
}

func (h *Handlers) CreateNetwork(c *fiber.Ctx) error {
	actor := middleware.GetUser(c)
	var req domain.IPNetwork
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if req.Name == "" || req.CIDR == "" {
		return badRequest(c, "name and cidr required")
	}
	if err := h.networks.Create(c.Context(), actor, &req, middleware.ClientIP(c)); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(req)
}

func (h *Handlers) UpdateNetwork(c *fiber.Ctx) error {
	actor := middleware.GetUser(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return badRequest(c, "invalid network id")
	}
	var req domain.IPNetwork
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	req.ID = id
	if err := h.networks.Update(c.Context(), actor, &req, middleware.ClientIP(c)); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(req)
}

func (h *Handlers) DeleteNetwork(c *fiber.Ctx) error {
	actor := middleware.GetUser(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return badRequest(c, "invalid network id")
	}
	if err := h.networks.Delete(c.Context(), actor, id, middleware.ClientIP(c)); err != nil {
		if err == repository.ErrNotFound {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "network not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "delete failed"})
	}
	return c.JSON(fiber.Map{"message": "network deleted"})
}

func (h *Handlers) UploadNetworkIcon(c *fiber.Ctx) error {
	file, err := c.FormFile("icon")
	if err != nil {
		return badRequest(c, "icon file required")
	}
	f, err := file.Open()
	if err != nil {
		return badRequest(c, "failed to read icon")
	}
	defer f.Close()
	data := make([]byte, file.Size)
	if _, err := f.Read(data); err != nil {
		return badRequest(c, "failed to read icon data")
	}
	path, err := h.networks.SaveIcon(file.Filename, data)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"icon_path": path})
}

func (h *Handlers) ListNetworkIcons(c *fiber.Ctx) error {
	uploaded, err := h.networks.ListUploadedIcons()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list icons"})
	}
	if uploaded == nil {
		uploaded = []string{}
	}
	return c.JSON(fiber.Map{"uploaded": uploaded})
}

func (h *Handlers) ListGeoData(c *fiber.Ctx) error {
	limit, offset := pagination(c)
	data, err := h.networks.ListGeoData(c.Context(), limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch geodata"})
	}
	return c.JSON(data)
}

func (h *Handlers) GeoStats(c *fiber.Ctx) error {
	stats, err := h.networks.GetGeoStats(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch stats"})
	}
	return c.JSON(stats)
}

func (h *Handlers) ServeIcon(c *fiber.Ctx) error {
	filename := filepath.Base(c.Params("filename"))
	if filename == "" || strings.Contains(filename, "..") {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid filename"})
	}
	path := filepath.Join(h.iconsDir, filename)
	data, err := os.ReadFile(path)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "icon not found"})
	}
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".svg":
		c.Set("Content-Type", "image/svg+xml")
	case ".png":
		c.Set("Content-Type", "image/png")
	case ".jpg", ".jpeg":
		c.Set("Content-Type", "image/jpeg")
	case ".webp":
		c.Set("Content-Type", "image/webp")
	}
	c.Set("Cache-Control", "public, max-age=86400")
	return c.Send(data)
}
