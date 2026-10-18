package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/helmet"
)

// DevSecurity configura cabeceras de seguridad para desarrollo permitiendo lo requerido por Vite (WebSockets y eval)
func DevSecurity() fiber.Handler {
	csp := strings.Join([]string{
		"default-src 'self' http: https: ws: wss: data: blob:",
		"script-src 'self' 'unsafe-inline' 'unsafe-eval' http: https:",
		"style-src 'self' 'unsafe-inline' https:",
		"img-src 'self' data: blob: https:",
		"font-src 'self' https: data:",
		"connect-src 'self' http: https: ws: wss:",
		"frame-ancestors 'self'",
	}, "; ")

	h := helmet.New(helmet.Config{
		CrossOriginResourcePolicy: "cross-origin",
		CrossOriginEmbedderPolicy: "unsafe-none",
		CrossOriginOpenerPolicy:   "same-origin",
		XFrameOptions:             "SAMEORIGIN",
		ContentTypeNosniff:        "nosniff",
		ReferrerPolicy:            "strict-origin-when-cross-origin",
		ContentSecurityPolicy:     csp,
	})

	return func(c fiber.Ctx) error {
		if err := h(c); err != nil {
			return err
		}
		// Omitir explícitamente X-XSS-Protection por estar obsoleto (RFC / OWASP)
		c.Response().Header.Del(fiber.HeaderXXSSProtection)
		return nil
	}
}

// ProductionSecurity aplica CSP estricta (sin unsafe-eval, con base-uri y form-action 'self')
func ProductionSecurity() fiber.Handler {
	csp := strings.Join([]string{
		"default-src 'self'",
		"script-src 'self'",
		"style-src 'self' 'unsafe-inline' https:",
		"img-src 'self' data: https:",
		"font-src 'self' https: data:",
		"connect-src 'self' https: wss:",
		"frame-ancestors 'self'",
		"base-uri 'self'",
		"form-action 'self'",
	}, "; ")

	h := helmet.New(helmet.Config{
		CrossOriginResourcePolicy: "same-origin",
		CrossOriginEmbedderPolicy: "unsafe-none",
		CrossOriginOpenerPolicy:   "same-origin",
		XFrameOptions:             "SAMEORIGIN",
		ContentTypeNosniff:        "nosniff",
		ReferrerPolicy:            "strict-origin-when-cross-origin",
		ContentSecurityPolicy:     csp,
	})

	return func(c fiber.Ctx) error {
		if err := h(c); err != nil {
			return err
		}
		// Omitir explícitamente X-XSS-Protection por estar obsoleto (RFC / OWASP)
		c.Response().Header.Del(fiber.HeaderXXSSProtection)
		return nil
	}
}

// Security selecciona dinámicamente las cabeceras de seguridad según APP_ENV
func Security(appEnv string) fiber.Handler {
	if strings.ToLower(appEnv) == "production" {
		return ProductionSecurity()
	}
	return DevSecurity()
}
