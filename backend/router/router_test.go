package router

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/session"
	"github.com/gofiber/fiber/v3/middleware/static"

	"plataformaweb/backend/middleware"
)

func setupTestApp(appEnv string) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.GlobalErrorHandler,
	})

	app.Use(middleware.Security(appEnv))
	store := session.NewStore()
	SetupRoutes(app, store)

	// Static & SPA Fallback (idéntico a main.go)
	if _, err := os.Stat("frontend/dist"); err == nil {
		app.Use("/", static.New("frontend/dist"))
	}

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

	return app
}

func TestApiNotFoundJson(t *testing.T) {
	app := setupTestApp("development")

	paths := []string{"/api/v1/inexistente", "/api/otra-ruta"}
	for _, p := range paths {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("error en app.Test para %s: %v", p, err)
		}

		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("para %s esperaba status 404, obtuve %d", p, resp.StatusCode)
		}

		bodyBytes, _ := io.ReadAll(resp.Body)
		var body map[string]any
		if err := json.Unmarshal(bodyBytes, &body); err != nil {
			t.Fatalf("se esperaba respuesta JSON para %s, error: %v, cuerpo: %s", p, err, string(bodyBytes))
		}

		if body["code"] != "NOT_FOUND" {
			t.Errorf("para %s esperaba code 'NOT_FOUND', obtuve %v", p, body["code"])
		}
	}
}

func TestSpaFallback(t *testing.T) {
	// Crear dist temporal con index.html
	distDir := filepath.Join("frontend", "dist")
	if err := os.MkdirAll(distDir, 0755); err != nil {
		t.Fatalf("no se pudo crear dist temporal: %v", err)
	}
	defer os.RemoveAll(distDir)

	htmlContent := "<!DOCTYPE html><html><body>SPA Test Entry</body></html>"
	if err := os.WriteFile(filepath.Join(distDir, "index.html"), []byte(htmlContent), 0644); err != nil {
		t.Fatalf("no se pudo crear index.html temporal: %v", err)
	}

	app := setupTestApp("development")

	t.Run("Ruta no-API devuelve index.html", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/dashboard/profesor", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("error al probar ruta SPA: %v", err)
		}

		if resp.StatusCode != http.StatusOK {
			t.Errorf("esperaba status 200, obtuve %d", resp.StatusCode)
		}

		body, _ := io.ReadAll(resp.Body)
		if !strings.Contains(string(body), "SPA Test Entry") {
			t.Errorf("el contenido no incluye el HTML del SPA: %s", string(body))
		}
	})

	t.Run("Ruta /api inexistente devuelve 404 JSON y no index.html", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/no-existe", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("error al probar ruta API: %v", err)
		}

		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("esperaba status 404, obtuve %d", resp.StatusCode)
		}

		body, _ := io.ReadAll(resp.Body)
		if strings.Contains(string(body), "SPA Test Entry") {
			t.Errorf("la ruta /api NUNCA debe devolver index.html: %s", string(body))
		}

		var jsonResp map[string]any
		if err := json.Unmarshal(body, &jsonResp); err != nil {
			t.Errorf("la respuesta debió ser JSON: %v", err)
		}
	})
}

func TestSecurityHeadersDevVsProduction(t *testing.T) {
	t.Run("Headers en entorno de desarrollo", func(t *testing.T) {
		app := setupTestApp("development")
		req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("error en petición: %v", err)
		}

		coep := resp.Header.Get("Cross-Origin-Embedder-Policy")
		if coep != "unsafe-none" {
			t.Errorf("esperaba COEP 'unsafe-none', obtuve %q", coep)
		}

		xss := resp.Header.Get("X-XSS-Protection")
		if xss != "" {
			t.Errorf("esperaba X-XSS-Protection omitido (vacío), obtuve %q", xss)
		}

		csp := resp.Header.Get("Content-Security-Policy")
		if !strings.Contains(csp, "'unsafe-eval'") {
			t.Errorf("en desarrollo CSP debe permitir 'unsafe-eval' para Vite, obtuve: %s", csp)
		}
		if !strings.Contains(csp, "ws:") {
			t.Errorf("en desarrollo CSP debe permitir websockets 'ws:' para Vite, obtuve: %s", csp)
		}
	})

	t.Run("Headers en entorno de producción", func(t *testing.T) {
		app := setupTestApp("production")
		req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("error en petición: %v", err)
		}

		coep := resp.Header.Get("Cross-Origin-Embedder-Policy")
		if coep != "unsafe-none" {
			t.Errorf("esperaba COEP 'unsafe-none', obtuve %q", coep)
		}

		xss := resp.Header.Get("X-XSS-Protection")
		if xss != "" {
			t.Errorf("esperaba X-XSS-Protection omitido (vacío), obtuve %q", xss)
		}

		csp := resp.Header.Get("Content-Security-Policy")
		if strings.Contains(csp, "'unsafe-eval'") {
			t.Errorf("en producción CSP NO debe permitir 'unsafe-eval', obtuve: %s", csp)
		}
		if !strings.Contains(csp, "default-src 'self'") {
			t.Errorf("en producción CSP debe tener default-src 'self', obtuve: %s", csp)
		}
		if !strings.Contains(csp, "base-uri 'self'") || !strings.Contains(csp, "form-action 'self'") {
			t.Errorf("en producción CSP debe incluir base-uri 'self' y form-action 'self', obtuve: %s", csp)
		}
	})
}
