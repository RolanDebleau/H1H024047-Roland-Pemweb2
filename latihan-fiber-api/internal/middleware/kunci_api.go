package middleware

import (
	"github.com/gofiber/fiber/v3"

	"latihan-fiber-api/internal/config"
)

// KunciApi menolak permintaan yang tidak membawa header X-Api-Key
// dengan nilai yang sama seperti API_KEY pada berkas .env.
func KunciApi() fiber.Handler {
	kunci := config.Muat().ApiKey

	return func(c fiber.Ctx) error {
		if kunci == "" || c.Get("X-Api-Key") != kunci {
			return fiber.NewError(fiber.StatusUnauthorized, "API key tidak valid atau tidak dikirim")
		}

		return c.Next()
	}
}
