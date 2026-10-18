package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
)

type mockPinger struct {
	err error
}

func (m *mockPinger) Ping(ctx context.Context) error {
	return m.err
}

func TestHealthHandler(t *testing.T) {
	t.Run("All healthy returns 200", func(t *testing.T) {
		app := fiber.New()
		h := NewHealthHandler(&mockPinger{err: nil}, &mockPinger{err: nil})
		app.Get("/api/v1/health", h.Check)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Errorf("expected status 200, got %d", resp.StatusCode)
		}
	})

	t.Run("DB unhealthy returns 503", func(t *testing.T) {
		app := fiber.New()
		h := NewHealthHandler(&mockPinger{err: errors.New("db error")}, &mockPinger{err: nil})
		app.Get("/api/v1/health", h.Check)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Errorf("expected status 503, got %d", resp.StatusCode)
		}
	})
}
