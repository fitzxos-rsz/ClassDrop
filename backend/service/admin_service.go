package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"plataformaweb/backend/domain"
	"strings"
)

type AdminRepository interface {
	CreateUser(context.Context, string, string, string, string) (uuid.UUID, error)
	SetUserActive(context.Context, uuid.UUID, bool) error
	SetPasswordTemporary(context.Context, uuid.UUID, string) error
	SetPassword(context.Context, uuid.UUID, string) error
	SetUserRoles(context.Context, uuid.UUID, []uuid.UUID) error
	CreateRole(context.Context, string, []uuid.UUID) (uuid.UUID, error)
	SetRole(context.Context, uuid.UUID, string, []uuid.UUID) error
}
type AdminService struct{ repo AdminRepository }

func NewAdminService(r AdminRepository) *AdminService { return &AdminService{r} }
func temporaryPassword() (string, error) {
	b := make([]byte, 18)
	if _, e := rand.Read(b); e != nil {
		return "", e
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
func (s *AdminService) CreateUser(ctx context.Context, n, u, e, password string) (uuid.UUID, string, error) {
	u = strings.ToLower(strings.TrimSpace(u))
	if strings.TrimSpace(n) == "" || len(u) < 3 || len(u) > 64 {
		return uuid.Nil, "", domain.NewBadRequestError("Nombre y usuario de 3 a 64 caracteres son requeridos", nil)
	}
	if e == "" {
		e = u + "@cuenta.local"
	}
	if !strings.Contains(e, "@") {
		return uuid.Nil, "", domain.NewBadRequestError("Correo inválido", nil)
	}
	if err := validatePassword(password); err != nil {
		return uuid.Nil, "", err
	}
	h, er := HashPassword(password)
	if er != nil {
		return uuid.Nil, "", er
	}
	id, er := s.repo.CreateUser(ctx, strings.TrimSpace(n), u, strings.ToLower(strings.TrimSpace(e)), h)
	return id, "", UserConflictError(er)
}
func (s *AdminService) SetActive(ctx context.Context, actor, target uuid.UUID, active bool) error {
	if !active && actor == target {
		return domain.NewForbiddenError("No puede desactivarse a sí mismo")
	}
	return UserConflictError(s.repo.SetUserActive(ctx, target, active))
}
func (s *AdminService) Reset(ctx context.Context, id uuid.UUID) (string, error) {
	p, e := temporaryPassword()
	if e != nil {
		return "", e
	}
	h, e := HashPassword(p)
	if e != nil {
		return "", e
	}
	return p, s.repo.SetPasswordTemporary(ctx, id, h)
}
func (s *AdminService) SetPassword(ctx context.Context, id uuid.UUID, password string) error {
	if err := validatePassword(password); err != nil {
		return err
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	return s.repo.SetPassword(ctx, id, hash)
}
func (s *AdminService) SetRoles(ctx context.Context, id uuid.UUID, roles []uuid.UUID) error {
	return UserConflictError(s.repo.SetUserRoles(ctx, id, roles))
}
func (s *AdminService) CreateRole(ctx context.Context, name string, perms []uuid.UUID) (uuid.UUID, error) {
	if len(strings.TrimSpace(name)) < 3 {
		return uuid.Nil, domain.NewBadRequestError("El nombre del rol debe tener al menos 3 caracteres", nil)
	}
	return s.repo.CreateRole(ctx, strings.TrimSpace(name), perms)
}
func (s *AdminService) SetRole(ctx context.Context, id uuid.UUID, name string, perms []uuid.UUID) error {
	return s.repo.SetRole(ctx, id, strings.TrimSpace(name), perms)
}

var _ = fmt.Sprint

// UserConflictError traduce las restricciones únicas de PostgreSQL a mensajes seguros para la interfaz.
func UserConflictError(err error) error {
	if err == nil {
		return nil
	}
	var databaseError *pgconn.PgError
	if !errors.As(err, &databaseError) {
		return err
	}
	if databaseError.Code == "P0001" {
		return domain.NewConflictError("No es posible retirar o desactivar esta cuenta protegida")
	}
	if databaseError.Code != "23505" {
		return err
	}
	if databaseError.ConstraintName == "idx_usuarios_usuario_ci" {
		return domain.NewConflictError("El usuario ya está registrado")
	}
	return domain.NewConflictError("El correo de contacto ya está registrado")
}
