package handler

import (
	"crypto/rand"
	"encoding/base64"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/session"
	"plataformaweb/backend/database"
	"plataformaweb/backend/domain"
	"plataformaweb/backend/middleware"
	"plataformaweb/backend/repository"
	"plataformaweb/backend/service"
)

type AuthHandler struct {
	store   *session.Store
	service *service.AuthService
}

func NewAuthHandler(store *session.Store) *AuthHandler {
	var repo *repository.UsuarioRepository
	if database.DB != nil {
		repo = repository.NewUsuarioRepository(database.DB.Pool)
	}
	return &AuthHandler{store: store, service: service.NewAuthService(repo)}
}
func NewAuthHandlerWithService(store *session.Store, s *service.AuthService) *AuthHandler {
	return &AuthHandler{store: store, service: s}
}

type loginInput struct {
	Usuario  string `json:"usuario"`
	Password string `json:"password"`
}
type passwordInput struct {
	Password string `json:"password"`
}

func (h *AuthHandler) Login(c fiber.Ctx) error {
	var in loginInput
	if err := c.Bind().Body(&in); err != nil || len(in.Usuario) < 3 || len(in.Usuario) > 64 || len(in.Password) > 128 {
		return domain.NewBadRequestError("Solicitud de inicio de sesión inválida", nil)
	}
	u, err := h.service.Login(c.Context(), in.Usuario, in.Password)
	if err != nil {
		slog.Warn("login_failed", slog.String("ip", c.IP()))
		return err
	}
	s, err := h.store.Get(c)
	if err != nil {
		return domain.NewInternalError(err)
	}
	if err = s.Regenerate(); err != nil {
		return domain.NewInternalError(err)
	}
	csrf, err := newToken()
	if err != nil {
		return domain.NewInternalError(err)
	}
	s.Set("auth_user_id", u.ID.String())
	s.Set("auth_session_version", u.SessionVersion)
	s.Set("csrf_token", csrf)
	if err = s.Save(); err != nil {
		return domain.NewInternalError(err)
	}
	return c.JSON(fiber.Map{"usuario": publicUser(u), "csrf_token": csrf, "requiere_cambio_password": u.PasswordTemporal})
}
func (h *AuthHandler) Logout(c fiber.Ctx) error {
	s, err := h.store.Get(c)
	if err == nil {
		_ = s.Destroy()
	}
	slog.Info("logout", slog.String("ip", c.IP()))
	return c.SendStatus(fiber.StatusNoContent)
}
func (h *AuthHandler) Me(c fiber.Ctx) error {
	u, ok := c.Locals(middleware.UserLocalKey).(*domain.UsuarioAuth)
	if !ok {
		return domain.NewUnauthorizedError("Sesión no válida")
	}
	return c.JSON(fiber.Map{"usuario": publicUser(u)})
}
func (h *AuthHandler) ChangePassword(c fiber.Ctx) error {
	u, ok := c.Locals(middleware.UserLocalKey).(*domain.UsuarioAuth)
	if !ok {
		return domain.NewUnauthorizedError("Sesión no válida")
	}
	var in passwordInput
	if err := c.Bind().Body(&in); err != nil {
		return domain.NewBadRequestError("Solicitud inválida", nil)
	}
	if err := h.service.ChangePassword(c.Context(), u.ID, in.Password); err != nil {
		return err
	}
	// El cambio incrementa session_version en la base. Cerramos también la
	// sesión actual para que todas las sesiones anteriores queden invalidadas.
	if session, err := h.store.Get(c); err == nil {
		_ = session.Destroy()
	}
	return c.SendStatus(fiber.StatusNoContent)
}
func publicUser(u *domain.UsuarioAuth) fiber.Map {
	return fiber.Map{"id": u.ID, "nombre": u.Nombre, "usuario": u.Usuario, "roles": u.Roles, "permisos": u.Permisos, "password_temporal": u.PasswordTemporal}
}
func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
