package middleware

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
)

// RequestLogger registra de forma estructurada cada petición HTTP con slog
func RequestLogger() fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()
		path := c.Path()
		method := c.Method()
		reqID := c.Get(fiber.HeaderXRequestID)

		// Continuar cadena de handlers
		err := c.Next()

		latency := time.Since(start)
		status := c.Response().StatusCode()

		attrs := []slog.Attr{
			slog.String("request_id", reqID),
			slog.String("method", method),
			slog.String("path", path),
			slog.Int("status", status),
			slog.Duration("latency", latency),
			slog.String("ip", c.IP()),
		}

		if err != nil {
			attrs = append(attrs, slog.String("error", err.Error()))
			slog.LogAttrs(c.Context(), slog.LevelError, "HTTP request failed", attrs...)
		} else if status >= 500 {
			slog.LogAttrs(c.Context(), slog.LevelError, "HTTP request completed with server error", attrs...)
		} else if status >= 400 {
			slog.LogAttrs(c.Context(), slog.LevelWarn, "HTTP request completed with client error", attrs...)
		} else {
			slog.LogAttrs(c.Context(), slog.LevelInfo, "HTTP request completed", attrs...)
		}

		return err
	}
}
