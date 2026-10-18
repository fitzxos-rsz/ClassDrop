package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"

	"plataformaweb/backend/config"
	"plataformaweb/backend/handler"
	"plataformaweb/backend/middleware"
)

type RouterDependencies struct {
	Config        *config.Config
	HealthHandler *handler.HealthHandler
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

	// 1. Recover middleware
	app.Use(recover.New())

	// 2. Request ID para trazabilidad
	app.Use(requestid.New())

	// 3. Logger estructurado
	app.Use(middleware.RequestLogger())

	// 4. Cabeceras de seguridad
	app.Use(middleware.SecurityHeaders())

	// 5. CORS con credenciales para origen explícito
	app.Use(middleware.CORS(cfg))

	// 6. Rate limiter global
	app.Use(middleware.RateLimit(cfg))

	// Rutas API v1
	v1 := app.Group("/api/v1")
	v1.Get("/health", deps.HealthHandler.Check)

	return app
}
