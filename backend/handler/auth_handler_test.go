package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/session"
	"github.com/google/uuid"
	"plataformaweb/backend/domain"
	"plataformaweb/backend/middleware"
	"plataformaweb/backend/service"
)

type authRepoStub struct{ user *domain.UsuarioAuth }

func (s *authRepoStub) FindAuthByUsername(_ context.Context, _ string) (*domain.UsuarioAuth, error) {
	return s.user, nil
}
func (s *authRepoStub) FindAuthByID(_ context.Context, _ uuid.UUID) (*domain.UsuarioAuth, error) {
	return s.user, nil
}
func (s *authRepoStub) UpdatePassword(_ context.Context, _ uuid.UUID, hash string) error {
	s.user.PasswordHash = hash
	s.user.PasswordTemporal = false
	return nil
}

func TestLoginMeLogoutFlow(t *testing.T) {
	hash, err := service.HashPassword("contraseña de prueba segura")
	if err != nil {
		t.Fatal(err)
	}
	repo := &authRepoStub{user: &domain.UsuarioAuth{ID: uuid.New(), Nombre: "Ana", Usuario: "ana", Email: "ana@uni.test", PasswordHash: hash, PasswordTemporal: true, Activo: true, SessionVersion: 1, Roles: []string{"Profesor"}, Permisos: []string{"crear_reserva"}}}
	store := session.NewStore(session.Config{CookieHTTPOnly: true, CookieSameSite: "Lax"})
	middleware.InitSessionStore(store)
	auth := service.NewAuthService(repo)
	middleware.InitAuthService(auth)
	h := NewAuthHandlerWithService(store, auth)
	app := fiber.New(fiber.Config{ErrorHandler: middleware.GlobalErrorHandler})
	app.Post("/login", h.Login)
	app.Get("/me", middleware.Validate, h.Me)
	app.Post("/logout", middleware.CSRF, h.Logout)
	login := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"usuario":"ana","password":"contraseña de prueba segura"}`))
	login.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(login)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("login failed: %v %v", err, resp)
	}
	cookie := resp.Cookies()[0]
	if cookie.HttpOnly != true {
		t.Fatal("session cookie must be HttpOnly")
	}
	me := httptest.NewRequest(http.MethodGet, "/me", nil)
	me.AddCookie(cookie)
	meResp, err := app.Test(me)
	if err != nil || meResp.StatusCode != http.StatusOK {
		t.Fatalf("me failed: %v", err)
	}
	bad := httptest.NewRequest(http.MethodPost, "/logout", nil)
	bad.AddCookie(cookie)
	badResp, _ := app.Test(bad)
	if badResp.StatusCode != http.StatusForbidden {
		t.Fatalf("logout without csrf = %d", badResp.StatusCode)
	}
}
