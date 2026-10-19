package repository

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AdminRepository struct{ pool *pgxpool.Pool }

func NewAdminRepository(p *pgxpool.Pool) *AdminRepository { return &AdminRepository{p} }
func (r *AdminRepository) CreateUser(c context.Context, n, e, h string) (uuid.UUID, error) {
	var id uuid.UUID
	er := r.pool.QueryRow(c, `INSERT INTO usuarios(nombre,email,password_hash,password_temporal)VALUES($1,$2,$3,true) RETURNING id`, n, e, h).Scan(&id)
	return id, er
}
func (r *AdminRepository) SetUserActive(c context.Context, id uuid.UUID, a bool) error {
	_, e := r.pool.Exec(c, `UPDATE usuarios SET activo=$2 WHERE id=$1`, id, a)
	return e
}
func (r *AdminRepository) SetPasswordTemporary(c context.Context, id uuid.UUID, h string) error {
	_, e := r.pool.Exec(c, `UPDATE usuarios SET password_hash=$2,password_temporal=true WHERE id=$1`, id, h)
	return e
}
func (r *AdminRepository) SetUserRoles(c context.Context, id uuid.UUID, roles []uuid.UUID) error {
	tx, e := r.pool.Begin(c)
	if e != nil {
		return e
	}
	defer tx.Rollback(c)
	if _, e = tx.Exec(c, `DELETE FROM usuario_rol WHERE usuario_id=$1`, id); e != nil {
		return e
	}
	for _, role := range roles {
		if _, e = tx.Exec(c, `INSERT INTO usuario_rol(usuario_id,rol_id)VALUES($1,$2)`, id, role); e != nil {
			return e
		}
	}
	return tx.Commit(c)
}
func (r *AdminRepository) CreateRole(c context.Context, n string, p []uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	e := r.pool.QueryRow(c, `INSERT INTO roles(nombre)VALUES($1) RETURNING id`, n).Scan(&id)
	if e != nil {
		return id, e
	}
	return id, r.SetRole(c, id, n, p)
}
func (r *AdminRepository) SetRole(c context.Context, id uuid.UUID, n string, p []uuid.UUID) error {
	tx, e := r.pool.Begin(c)
	if e != nil {
		return e
	}
	defer tx.Rollback(c)
	if _, e = tx.Exec(c, `UPDATE roles SET nombre=$2 WHERE id=$1`, id, n); e != nil {
		return e
	}
	if _, e = tx.Exec(c, `DELETE FROM rol_permiso WHERE rol_id=$1`, id); e != nil {
		return e
	}
	for _, x := range p {
		if _, e = tx.Exec(c, `INSERT INTO rol_permiso(rol_id,permiso_id)VALUES($1,$2)`, id, x); e != nil {
			return e
		}
	}
	return tx.Commit(c)
}
func (r *AdminRepository) String() string { return fmt.Sprint(r.pool) }

type UserRow struct {
	ID               uuid.UUID `json:"id"`
	Nombre           string    `json:"nombre"`
	Email            string    `json:"email"`
	Activo           bool      `json:"activo"`
	PasswordTemporal bool      `json:"password_temporal"`
}

func (r *AdminRepository) ListUsers(c context.Context, q string, limit, offset int) ([]UserRow, error) {
	rows, e := r.pool.Query(c, `SELECT id,nombre,email,activo,password_temporal FROM usuarios WHERE nombre ILIKE '%'||$1||'%' OR email ILIKE '%'||$1||'%' ORDER BY nombre LIMIT $2 OFFSET $3`, q, limit, offset)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []UserRow{}
	for rows.Next() {
		var x UserRow
		if e = rows.Scan(&x.ID, &x.Nombre, &x.Email, &x.Activo, &x.PasswordTemporal); e != nil {
			return nil, e
		}
		out = append(out, x)
	}
	return out, rows.Err()
}
func (r *AdminRepository) UpdateUser(c context.Context, id uuid.UUID, n, e string) error {
	_, x := r.pool.Exec(c, `UPDATE usuarios SET nombre=$2,email=$3 WHERE id=$1`, id, n, e)
	return x
}
