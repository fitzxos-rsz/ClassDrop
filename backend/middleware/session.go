package middleware

import (
	"sync"

	"github.com/gofiber/fiber/v3/middleware/session"
)

var (
	sessionStore *session.Store
	sessionOnce  sync.Once
)

// InitSessionStore inicializa la referencia global al store de sesiones
func InitSessionStore(store *session.Store) {
	sessionStore = store
}

// GetSessionStore retorna el store de sesiones configurado
func GetSessionStore() *session.Store {
	return sessionStore
}
