package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"plataformaweb/backend/domain"
)

type UsuarioRepository struct{ pool *pgxpool.Pool }

func NewUsuarioRepository(pool *pgxpool.Pool) *UsuarioRepository {
	return &UsuarioRepository{pool: pool}
}

func (r *UsuarioRepository) FindAuthByUsername(ctx context.Context, username string) (*domain.UsuarioAuth, error) {
	return r.find(ctx, `WHERE lower(u.usuario) = lower($1)`, username)
}

func (r *UsuarioRepository) FindAuthByID(ctx context.Context, id uuid.UUID) (*domain.UsuarioAuth, error) {
	return r.find(ctx, `WHERE u.id = $1`, id)
}

func (r *UsuarioRepository) find(ctx context.Context, condition string, value any) (*domain.UsuarioAuth, error) {
	if r == nil || r.pool == nil {
		return nil, errors.New("repositorio de usuarios no disponible")
	}
	q := `SELECT u.id,u.nombre,u.usuario,u.email,u.password_hash,u.password_temporal,u.activo,u.session_version,
 COALESCE(array_agg(DISTINCT r.nombre::text) FILTER (WHERE r.nombre IS NOT NULL), '{}'),
 COALESCE(array_agg(DISTINCT p.nombre) FILTER (WHERE p.nombre IS NOT NULL), '{}')
 FROM usuarios u LEFT JOIN usuario_rol ur ON ur.usuario_id=u.id LEFT JOIN roles r ON r.id=ur.rol_id
 LEFT JOIN rol_permiso rp ON rp.rol_id=r.id LEFT JOIN permisos p ON p.id=rp.permiso_id ` + condition + `
 GROUP BY u.id`
	var u domain.UsuarioAuth
	err := r.pool.QueryRow(ctx, q, value).Scan(&u.ID, &u.Nombre, &u.Usuario, &u.Email, &u.PasswordHash, &u.PasswordTemporal, &u.Activo, &u.SessionVersion, &u.Roles, &u.Permisos)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &u, err
}

func (r *UsuarioRepository) UpdatePassword(ctx context.Context, id uuid.UUID, hash string) error {
	_, err := r.pool.Exec(ctx, `UPDATE usuarios SET password_hash=$2,password_temporal=false WHERE id=$1 AND activo=true`, id, hash)
	return err
}
