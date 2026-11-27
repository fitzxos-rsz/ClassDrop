package main

import (
	"context"
	"log"
	"os"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/compress"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/etag"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/gofiber/fiber/v3/middleware/session"
	"github.com/gofiber/fiber/v3/middleware/static"
	redisstorage "github.com/gofiber/storage/redis/v3"

	"plataformaweb/backend/config"
	"plataformaweb/backend/database"
	"plataformaweb/backend/middleware"
	"plataformaweb/backend/router"
)

func main() {
	// 1. Cargar variables de entorno y validar configuración global (config.Env)
	if _, err := config.LoadConfig(); err != nil {
		log.Fatalf("Error cargando configuración: %v", err)
	}

	// 2. Conectar a PostgreSQL (pool con pgxpool)
	database.ConnectDB()
	if err := database.BootstrapSuperAdmin(context.Background(), database.DB.Pool, config.Env.App.BootstrapUsername, config.Env.App.BootstrapPassword); err != nil {
		log.Fatalf("Error preparando la cuenta SuperAdministrador: %v", err)
	}

	// 3. Almacenamiento Redis para sesiones con gofiber/storage/redis/v3
	redisStorage := redisstorage.New(redisstorage.Config{
		Host:     config.Env.Redis.Host,
		Port:     config.Env.Redis.Port,
		Password: config.Env.Redis.Password,
		Database: config.Env.Redis.DB,
		Reset:    false,
	})

	// Reutilizar la misma conexión para health checks y eventos SSE.
	database.Redis = &database.StoragePinger{
		GetClient: redisStorage.Conn,
	}
	database.RedisPubSub = redisStorage.Conn()

	// Store de sesiones con IdleTimeout y AbsoluteTimeout desde variables de entorno
	store := session.NewStore(session.Config{
		IdleTimeout:     config.Env.App.SessionIdleTimeout,
		AbsoluteTimeout: config.Env.App.SessionAbsoluteTimeout,
		Storage:         redisStorage,
		CookieHTTPOnly:  true,
		CookieSameSite:  "Lax",
		CookieSecure:    config.Env.App.SessionCookieSecure,
	})

	// 4. Inicializar acceso al store de sesiones en el paquete middleware
	middleware.InitSessionStore(store)

	// 5. Instanciar Fiber Web Server con manejador de errores uniforme
	app := fiber.New(fiber.Config{
		AppName:      config.Env.App.Name,
		BodyLimit:    config.Env.App.BodyLimit,
		ReadTimeout:  config.Env.App.ReadTimeout,
		WriteTimeout: config.Env.App.WriteTimeout,
		ErrorHandler: middleware.GlobalErrorHandler,
	})

	// 6. Middlewares globales (registrados antes de SetupRoutes para proteger todas las rutas)
	// Cabeceras de seguridad: devSecurity o productionSecurity según APP_ENV
	app.Use(middleware.Security(config.Env.App.Env))
	app.Use(cors.New(cors.Config{
		AllowOrigins:     []string{config.Env.App.CORSOrigin},
		AllowMethods:     []string{"GET", "POST", "PATCH", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "X-CSRF-Token", "X-Request-ID"},
		AllowCredentials: true,
	}))

	// Request ID para trazabilidad
	app.Use(requestid.New())

	// Logger estructurado
	app.Use(middleware.RequestLogger())

	// Compresión de respuestas
	app.Use(compress.New(compress.Config{Next: func(c fiber.Ctx) bool {
		// La compresión puede bufferizar Server-Sent Events y retrasar los avisos.
		return c.Path() == "/api/v1/notificaciones/secretaria"
	}}))

	// ETag para optimización de caché
	app.Use(etag.New())

	// Límite global de peticiones (rate limiting)
	app.Use(middleware.RateLimit(config.Env))

	// 7. Configuración de rutas (rutas /api/v1)
	router.SetupRoutes(app, store)

	// 8. Servir archivos estáticos del frontend Vite si existe dist
	if _, err := os.Stat("frontend/dist"); err == nil {
		app.Use("/", static.New("frontend/dist"))
	}

	// SPA fallback: nunca responde a rutas /api (devuelve 404 JSON)
	app.Get("*", func(c fiber.Ctx) error {
		if strings.HasPrefix(c.Path(), "/api") {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"code":    "NOT_FOUND",
				"message": "Recurso no encontrado",
			})
		}
		if _, err := os.Stat("frontend/dist/index.html"); err == nil {
			return c.SendFile("frontend/dist/index.html")
		}
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"code":    "NOT_FOUND",
			"message": "Recurso no encontrado",
		})
	})

	// 9. Iniciar servidor en el puerto configurado
	log.Printf("Iniciando servidor en %s (entorno: %s)", config.Env.Port, config.Env.App.Env)
	if err := app.Listen(config.Env.Port); err != nil {
		log.Fatalf("Error iniciando servidor: %v", err)
	}
}
