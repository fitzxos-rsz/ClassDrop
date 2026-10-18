package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/session"
	"plataformaweb/backend/database"
	"plataformaweb/backend/handler"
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
