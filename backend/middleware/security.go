package middleware

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/helmet"
	"plataformaweb/backend/config"
)

// SecurityHeaders devuelve el middleware de cabeceras de seguridad basado en Helmet
func SecurityHeaders() fiber.Handler {
	return helmet.New()
}

// CORS devuelve el middleware de CORS endurecido con credenciales para origen explícito
func CORS(cfg *config.Config) fiber.Handler {
	return cors.New(cors.Config{
		AllowOrigins:     []string{cfg.App.CORSOrigin},
		AllowCredentials: true,
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Accept",
			"Authorization",
			"X-Request-ID",
		},
		AllowMethods: []string{
			fiber.MethodGet,
			fiber.MethodPost,
			fiber.MethodPut,
			fiber.MethodPatch,
			fiber.MethodDelete,
			fiber.MethodOptions,
		},
		MaxAge: int(12 * time.Hour / time.Second),
	})
}
