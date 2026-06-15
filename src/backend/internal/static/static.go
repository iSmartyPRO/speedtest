package static

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v2"
)

func Register(app *fiber.App, dir string) {
	if dir == "" {
		return
	}
	if _, err := os.Stat(dir); err != nil {
		return
	}

	app.Get("/*", func(c *fiber.Ctx) error {
		path := c.Path()
		if strings.HasPrefix(path, "/api/") {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "not found"})
		}

		if path == "/" {
			return c.SendFile(filepath.Join(dir, "index.html"))
		}

		clean := filepath.Clean(strings.TrimPrefix(path, "/"))
		full := filepath.Join(dir, clean)
		if !strings.HasPrefix(full, filepath.Clean(dir)) {
			return c.SendFile(filepath.Join(dir, "index.html"))
		}
		if info, err := os.Stat(full); err == nil && !info.IsDir() {
			return c.SendFile(full)
		}
		if strings.HasPrefix(path, "/icons/") || strings.HasPrefix(path, "/assets/") {
			return c.Status(fiber.StatusNotFound).SendString("not found")
		}
		return c.SendFile(filepath.Join(dir, "index.html"))
	})
}
