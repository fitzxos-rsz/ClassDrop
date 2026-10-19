package middleware

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/session"
	"github.com/google/uuid"
	"plataformaweb/backend/domain"
	"plataformaweb/backend/service"
)

const UserLocalKey = "auth_user"
const sessionUserID = "auth_user_id"
const sessionVersion = "auth_session_version"

var authService *service.AuthService

func InitAuthService(s *service.AuthService) { authService = s }

func Validate(c fiber.Ctx) error {
	if authService == nil {
		return domain.NewUnauthorizedError("Sesión no válida")
	}
	store := GetSessionStore()
	if store == nil {
		return domain.NewUnauthorizedError("Sesión no válida")
	}
	s, err := store.Get(c)
	if err != nil {
		return domain.NewUnauthorizedError("Sesión no válida")
	}
	rawID, ok := s.Get(sessionUserID).(string)
	rawVersion, okVersion := s.Get(sessionVersion).(int64)
	id, parseErr := uuid.Parse(rawID)
	if !ok || !okVersion || parseErr != nil {
		_ = s.Destroy()
		return domain.NewUnauthorizedError("Sesión no válida")
	}
	u, err := authService.Current(c.Context(), id)
	if err != nil || u == nil || !u.Activo || u.SessionVersion != rawVersion {
		_ = s.Destroy()
		return domain.NewUnauthorizedError("Sesión no válida")
	}
	c.Locals(UserLocalKey, u)
	return c.Next()
}

func SessionFor(c fiber.Ctx) (*session.Session, error) { return GetSessionStore().Get(c) }
