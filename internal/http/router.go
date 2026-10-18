package http

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/helmet"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"

	"plataformaweb/internal/config"
	"plataformaweb/internal/http/handlers"
	"plataformaweb/internal/http/middleware"
)

type RouterDependencies struct {
	Config        *config.Config
	HealthHandler *handlers.HealthHandler
}

func SetupApp(deps RouterDependencies) *fiber.App {
	cfg := deps.Config

	app := fiber.New(fiber.Config{
		AppName:      cfg.App.Name,
		BodyLimit:    cfg.App.BodyLimit,
		ReadTimeout:  cfg.App.ReadTimeout,
		WriteTimeout: cfg.App.WriteTimeout,
		ErrorHandler: middleware.GlobalErrorHandler,
	})

	// 1. Recover middleware para atrapar panics
	app.Use(recover.New())

	// 2. Request ID para correlación de logs
	app.Use(requestid.New())

	// 3. Logger estructurado con slog
	app.Use(middleware.RequestLogger())

	// 4. Cabeceras de seguridad con Helmet
	app.Use(helmet.New())

	// 5. CORS con credenciales para origen explícito (OWASP)
	app.Use(cors.New(cors.Config{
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
	}))

	// 6. Rate limiter global
	app.Use(limiter.New(limiter.Config{
		Max:        cfg.App.RateLimitMax,
		Expiration: cfg.App.RateLimitExpiration,
		LimitReached: func(c fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"code":    "TOO_MANY_REQUESTS",
				"message": "Demasiadas peticiones. Por favor intente más tarde",
			})
		},
	}))

	// Rutas API v1
	v1 := app.Group("/api/v1")
	v1.Get("/health", deps.HealthHandler.Check)

	return app
}
