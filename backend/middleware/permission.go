package middleware

import (
	"github.com/gofiber/fiber/v3"
	"plataformaweb/backend/domain"
)

func RequirePermission(name string) fiber.Handler {
	return func(c fiber.Ctx) error {
		u, ok := c.Locals(UserLocalKey).(*domain.UsuarioAuth)
		if !ok {
			return domain.NewUnauthorizedError("Sesión no válida")
		}
		for _, p := range u.Permisos {
			if p == name {
				return c.Next()
			}
		}
		return domain.NewForbiddenError("No tiene permiso para realizar esta acción")
	}
}
