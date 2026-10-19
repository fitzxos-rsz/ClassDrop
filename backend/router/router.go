package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/session"
	"plataformaweb/backend/config"
	"plataformaweb/backend/database"
	"plataformaweb/backend/handler"
	"plataformaweb/backend/middleware"
	"plataformaweb/backend/repository"
	"plataformaweb/backend/service"
	"time"
)

// SetupRoutes registra las rutas de la aplicación
func SetupRoutes(app *fiber.App, s *session.Store) {
	// Grupo base de la API REST v1
	api := app.Group("/api/v1")

	// 1. Health check (ruta pública)
	var redisPinger handler.Pinger
	if database.Redis != nil {
		redisPinger = database.Redis
	}
	healthHandler := handler.NewHealthHandler(database.DB, redisPinger)
	api.Get("/health", healthHandler.Check)

	// Login se limita por IP además del límite global para dificultar fuerza bruta.
	var users *repository.UsuarioRepository
	if database.DB != nil {
		users = repository.NewUsuarioRepository(database.DB.Pool)
	}
	authService := service.NewAuthService(users)
	middleware.InitAuthService(authService)
	authHandler := handler.NewAuthHandlerWithService(s, authService)
	auth := api.Group("/auth")
	max := 5
	expiration := 15 * time.Minute
	if config.Env != nil {
		max = config.Env.App.LoginRateLimitMax
		expiration = config.Env.App.LoginRateLimitWindow
	}
	auth.Post("/login", limiter.New(limiter.Config{
		Max: max, Expiration: expiration, KeyGenerator: func(c fiber.Ctx) string { return c.IP() },
		LimitReached: func(c fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{"code": "TOO_MANY_REQUESTS", "message": "Demasiados intentos. Intente más tarde"})
		},
	}), authHandler.Login)
	auth.Post("/logout", middleware.CSRF, authHandler.Logout)
	auth.Get("/me", middleware.Validate, authHandler.Me)
	auth.Post("/cambiar-password", middleware.Validate, middleware.CSRF, authHandler.ChangePassword)

	// Estructura preparada para futuros grupos por recurso (Prompt 3+):
	//
	// auth := api.Group("/auth")
	// authHandler := handler.NewAuthHandler(s)
	// auth.Post("/login", authHandler.Login)
	// auth.Post("/logout", authHandler.Logout)
	//
	// equipos := api.Group("/equipos")
	// equipoHandler := handler.NewEquipoHandler()
	// equipos.Post("/", middleware.Validate, middleware.RequirePermission("gestionar_equipos"), equipoHandler.Create)
	// equipos.Get("/", middleware.Validate, equipoHandler.GetAll)
	// equipos.Get("/:id", middleware.Validate, equipoHandler.GetByID)
	// equipos.Put("/:id", middleware.Validate, middleware.RequirePermission("gestionar_equipos"), equipoHandler.Update)
	// equipos.Delete("/:id", middleware.Validate, middleware.RequirePermission("gestionar_equipos"), equipoHandler.Delete)
}
