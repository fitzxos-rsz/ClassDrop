package middleware

import (
	"crypto/subtle"
	"github.com/gofiber/fiber/v3"
	"plataformaweb/backend/domain"
)

const csrfSessionKey = "csrf_token"

func CSRF(c fiber.Ctx) error {
	s, err := SessionFor(c)
	if err != nil {
		return domain.NewUnauthorizedError("Sesión no válida")
	}
	token, ok := s.Get(csrfSessionKey).(string)
	provided := c.Get("X-CSRF-Token")
	if !ok || token == "" || subtle.ConstantTimeCompare([]byte(token), []byte(provided)) != 1 {
		return domain.NewForbiddenError("Token CSRF inválido")
	}
	return c.Next()
}
