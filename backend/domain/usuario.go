package domain

import "github.com/google/uuid"

// UsuarioAuth es la proyección mínima segura de un usuario autenticado.
type UsuarioAuth struct {
	ID               uuid.UUID `json:"id"`
	Nombre           string    `json:"nombre"`
	Usuario          string    `json:"usuario"`
	Email            string    `json:"email"`
	PasswordHash     string    `json:"-"`
	PasswordTemporal bool      `json:"password_temporal"`
	Activo           bool      `json:"activo"`
	SessionVersion   int64     `json:"-"`
	Roles            []string  `json:"roles"`
	Permisos         []string  `json:"permisos"`
}
