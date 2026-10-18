package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"plataformaweb/internal/config"
	"plataformaweb/internal/http"
	"plataformaweb/internal/http/handlers"
	"plataformaweb/internal/platform/db"
	"plataformaweb/internal/platform/logger"
	"plataformaweb/internal/platform/redis"
)

func main() {
	// 1. Cargar configuración desde variables de entorno
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error al cargar configuración: %v\n", err)
		os.Exit(1)
	}

	// 2. Inicializar logger estructurado
	appLogger := logger.Init(cfg.App.Env)
	appLogger.Info("Iniciando aplicación",
		slog.String("env", cfg.App.Env),
		slog.String("port", cfg.App.Port),
		slog.String("name", cfg.App.Name),
	)

	// 3. Conexión a base de datos PostgreSQL
	ctx := context.Background()
	postgres, err := db.NewPostgres(ctx, &cfg.DB)
	if err != nil {
		appLogger.Error("No se pudo conectar a PostgreSQL", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer postgres.Close()
	appLogger.Info("Conexión a PostgreSQL establecida exitosamente")

	// 4. Conexión a Redis
	redisClient, err := redis.NewClient(ctx, &cfg.Redis)
	if err != nil {
		appLogger.Error("No se pudo conectar a Redis", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer func() {
		if err := redisClient.Close(); err != nil {
			appLogger.Error("Error al cerrar conexión Redis", slog.String("error", err.Error()))
		}
	}()
	appLogger.Info("Conexión a Redis establecida exitosamente")

	// 5. Configurar manejadores HTTP
	healthHandler := handlers.NewHealthHandler(postgres, redisClient)

	// 6. Configurar aplicación Fiber v3
	app := http.SetupApp(http.RouterDependencies{
		Config:        cfg,
		HealthHandler: healthHandler,
	})

	// 7. Canal para captura de señales de apagado del sistema
	shutdownChan := make(chan os.Signal, 1)
	signal.Notify(shutdownChan, os.Interrupt, syscall.SIGTERM)

	// Goroutine para arranque del servidor HTTP
	serverErrChan := make(chan error, 1)
	go func() {
		addr := fmt.Sprintf(":%s", cfg.App.Port)
		appLogger.Info("Servidor HTTP escuchando", slog.String("addr", addr))
		if err := app.Listen(addr); err != nil {
			serverErrChan <- err
		}
	}()

	// 8. Esperar señal de apagado o error del servidor
	select {
	case err := <-serverErrChan:
		appLogger.Error("Error en servidor HTTP", slog.String("error", err.Error()))
		os.Exit(1)
	case sig := <-shutdownChan:
		appLogger.Info("Señal de apagado recibida, iniciando graceful shutdown", slog.String("signal", sig.String()))

		shutdownTimeout := 10 * time.Second
		if err := app.ShutdownWithTimeout(shutdownTimeout); err != nil {
			appLogger.Error("Error durante el apagado del servidor HTTP", slog.String("error", err.Error()))
		} else {
			appLogger.Info("Servidor HTTP detenido correctamente")
		}
	}

	appLogger.Info("Apagado completado exitosamente")
}
