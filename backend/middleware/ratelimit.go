package middleware

import (
	"encoding/json"
	"strings"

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

// LoginRateLimitKey limita intentos fallidos por origen y cuenta objetivo. Así,
// varios usuarios legítimos detrás del mismo proxy no comparten un único cupo.
// La contraseña nunca forma parte de la clave ni se registra.
func LoginRateLimitKey(c fiber.Ctx) string {
	var input struct {
		Usuario string `json:"usuario"`
	}
	if err := json.Unmarshal(c.Body(), &input); err != nil {
		return c.IP()
	}
	usuario := strings.ToLower(strings.TrimSpace(input.Usuario))
	if usuario == "" {
		return c.IP()
	}
	return c.IP() + ":" + usuario
}
