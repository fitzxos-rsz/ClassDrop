package middleware

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func loginLimitKey(t *testing.T, body string) string {
	t.Helper()
	app := fiber.New()
	var key string
	app.Post("/", func(c fiber.Ctx) error {
		key = LoginRateLimitKey(c)
		return c.SendStatus(fiber.StatusNoContent)
	})
	req := httptest.NewRequest("POST", "/", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if _, err := app.Test(req); err != nil {
		t.Fatal(err)
	}
	return key
}

func TestLoginRateLimitKeySeparatesUsers(t *testing.T) {
	first := loginLimitKey(t, `{"usuario":"Profesora"}`)
	second := loginLimitKey(t, `{"usuario":"Secretaria"}`)
	if first == second {
		t.Fatalf("las cuentas distintas no deben compartir límite: %q", first)
	}
	if got := loginLimitKey(t, `{"usuario":" profesora "}`); got != first {
		t.Fatalf("la clave debe normalizar el usuario: got %q, want %q", got, first)
	}
}

func TestLoginRateLimitKeyUsesIPForInvalidPayload(t *testing.T) {
	if got := loginLimitKey(t, `no es json`); got == "" || strings.Contains(got, ":no es json") {
		t.Fatalf("la carga inválida debe limitarse únicamente por IP: %q", got)
	}
}
