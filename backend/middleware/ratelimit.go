package middleware

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"plataformaweb/backend/config"
)

// RateLimit devuelve el middleware de limitación global de peticiones
func RateLimit(cfg *config.Config) fiber.Handler {
	if cfg == nil {
		cfg = config.Env
	}
	return limiter.New(limiter.Config{
		Max:        cfg.App.RateLimitMax,
		Expiration: cfg.App.RateLimitExpiration,
		LimitReached: func(c fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"code":    "TOO_MANY_REQUESTS",
				"message": "Demasiadas peticiones. Por favor intente más tarde",
			})
		},
	})
}
