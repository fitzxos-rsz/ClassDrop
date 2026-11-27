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

	usuarios := api.Group("/usuarios", middleware.Validate, middleware.RequirePermission("gestionar_cuentas"))
	usuarioHandler := handler.NewUsuarioHandler()
	usuarios.Post("/", middleware.CSRF, usuarioHandler.Create)
	usuarios.Get("/", usuarioHandler.List)
	usuarios.Patch("/:id", middleware.CSRF, usuarioHandler.Update)
	usuarios.Patch("/:id/activo", middleware.CSRF, usuarioHandler.Active)
	usuarios.Post("/:id/restablecer-password", middleware.CSRF, usuarioHandler.Reset)
	usuarios.Patch("/:id/password", middleware.CSRF, usuarioHandler.Password)
	usuarios.Put("/:id/roles", middleware.CSRF, usuarioHandler.Roles)
	roles := api.Group("/roles", middleware.Validate)
	rolHandler := handler.NewRolHandler()
	roles.Get("/", middleware.RequirePermission("gestionar_cuentas"), rolHandler.List)
	roles.Post("/", middleware.RequirePermission("gestionar_usuarios"), middleware.CSRF, rolHandler.Create)
	roles.Put("/:id", middleware.RequirePermission("gestionar_usuarios"), middleware.CSRF, rolHandler.Update)
	historial := handler.NewHistorialHandler()
	api.Get("/equipos/:id/historial", middleware.Validate, middleware.RequirePermission("ver_historial"), historial.GetAll)
	inventario := handler.NewInventarioHandler()
	ubicaciones := api.Group("/ubicaciones", middleware.Validate)
	ubicaciones.Get("/", inventario.ListUbicaciones)
	ubicaciones.Post("/", middleware.RequirePermission("gestionar_equipos"), middleware.CSRF, inventario.CreateUbicacion)
	equipos := api.Group("/equipos", middleware.Validate)
	equipos.Get("/", inventario.Catalogo)
	equipos.Get("/por-codigo/:codigo", inventario.PorCodigo)
	equipos.Get("/:id/qr.png", inventario.QR)
	equipos.Post("/", middleware.RequirePermission("gestionar_equipos"), middleware.CSRF, inventario.CreateEquipo)
	equipos.Patch("/:id", middleware.RequirePermission("gestionar_equipos"), middleware.CSRF, inventario.UpdateEquipo)
	equipos.Patch("/:id/estado", middleware.RequirePermission("gestionar_equipos"), middleware.CSRF, inventario.CambiarEstado)
	kits := api.Group("/kits", middleware.Validate, middleware.RequirePermission("gestionar_equipos"))
	kits.Post("/", middleware.CSRF, inventario.CreateKit)
	reservas := api.Group("/reservas", middleware.Validate)
	reservaHandler := handler.NewReservaHandler()
	reservas.Post("/", middleware.RequirePermission("crear_reserva"), middleware.CSRF, reservaHandler.Create)
	reservas.Get("/mias", reservaHandler.Mias)
	reservas.Get("/", middleware.RequirePermission("gestionar_reservas"), reservaHandler.List)
	reservas.Delete("/:id", middleware.CSRF, reservaHandler.Cancel)
	equipos.Get("/:id/disponibilidad", reservaHandler.Disponibilidad)
	prestamos := api.Group("/prestamos", middleware.Validate)
	gracia := 15
	if config.Env != nil {
		gracia = config.Env.App.VencimientoGraciaMin
	}
	var prestamoService *service.PrestamoService
	if database.DB != nil {
		prestamoRepo := repository.NewPrestamoRepository(database.DB.Pool)
		prestamoService = service.NewPrestamoService(prestamoRepo, gracia, service.NewNotificadorSecretaria(database.RedisPubSub))
	}
	prestamoHandler := handler.NewPrestamoHandler(prestamoService)
	prestamos.Get("/mios", prestamoHandler.Mios)
	prestamos.Get("/", middleware.RequirePermission("ver_pendientes"), prestamoHandler.List)
	prestamos.Get("/:id", prestamoHandler.GetByID)
	prestamos.Get("/:id/historial", prestamoHandler.Historial)
	prestamos.Post("/escanear", middleware.CSRF, prestamoHandler.Escanear)
	prestamos.Patch("/:id/ubicacion", middleware.CSRF, prestamoHandler.Ubicacion)
	prestamos.Post("/:id/devolver", middleware.CSRF, prestamoHandler.Devolver)
	prestamos.Post("/:id/confirmar-devolucion", middleware.RequirePermission("confirmar_devolucion"), middleware.CSRF, prestamoHandler.Confirmar)
	prestamos.Post("/:id/cierre-forzado", middleware.RequirePermission("cierre_forzado"), middleware.CSRF, prestamoHandler.CierreForzado)
	pendientes := handler.NewPendienteHandler()
	api.Get("/pendientes", middleware.Validate, middleware.RequirePermission("ver_pendientes"), pendientes.List)
	api.Get("/pendientes/resumen", middleware.Validate, middleware.RequirePermission("ver_pendientes"), pendientes.Summary)
	notificaciones := handler.NewNotificacionHandler(service.NewNotificadorSecretaria(database.RedisPubSub))
	api.Get("/notificaciones/secretaria", middleware.Validate, middleware.RequirePermission("ver_pendientes"), notificaciones.Secretaria)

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
