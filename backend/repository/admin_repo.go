package repository

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AdminRepository struct{ pool *pgxpool.Pool }

func NewAdminRepository(p *pgxpool.Pool) *AdminRepository { return &AdminRepository{p} }
func (r *AdminRepository) CreateUser(c context.Context, n, u, e, h string) (uuid.UUID, error) {
	var id uuid.UUID
	er := r.pool.QueryRow(c, `INSERT INTO usuarios(nombre,usuario,email,password_hash,password_temporal)VALUES($1,$2,$3,$4,true) RETURNING id`, n, u, e, h).Scan(&id)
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
func (r *AdminRepository) SetPassword(c context.Context, id uuid.UUID, h string) error {
	_, e := r.pool.Exec(c, `UPDATE usuarios SET password_hash=$2,password_temporal=false,session_version=session_version+1 WHERE id=$1`, id, h)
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
	Usuario          string    `json:"usuario"`
	Email            string    `json:"email"`
	Activo           bool      `json:"activo"`
	PasswordTemporal bool      `json:"password_temporal"`
	CuentaInicial    bool      `json:"cuenta_inicial"`
	Roles            []string  `json:"roles"`
}

func (r *AdminRepository) ListUsers(c context.Context, q string, limit, offset int) ([]UserRow, error) {
	rows, e := r.pool.Query(c, `SELECT u.id,u.nombre,u.usuario,u.email,u.activo,u.password_temporal,u.es_cuenta_inicial,COALESCE(array_agg(r.nombre) FILTER (WHERE r.nombre IS NOT NULL),'{}') FROM usuarios u LEFT JOIN usuario_rol ur ON ur.usuario_id=u.id LEFT JOIN roles r ON r.id=ur.rol_id WHERE (u.nombre ILIKE '%'||$1||'%' OR u.usuario ILIKE '%'||$1||'%') AND EXISTS (SELECT 1 FROM usuario_rol ur2 JOIN roles r2 ON r2.id=ur2.rol_id WHERE ur2.usuario_id=u.id AND lower(r2.nombre) IN ('profesor','administrativo','superadministrador')) GROUP BY u.id ORDER BY u.nombre LIMIT $2 OFFSET $3`, q, limit, offset)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []UserRow{}
	for rows.Next() {
		var x UserRow
		if e = rows.Scan(&x.ID, &x.Nombre, &x.Usuario, &x.Email, &x.Activo, &x.PasswordTemporal, &x.CuentaInicial, &x.Roles); e != nil {
			return nil, e
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *AdminRepository) IsAssignableUser(c context.Context, id uuid.UUID) (bool, error) {
	var count int
	err := r.pool.QueryRow(c, `SELECT count(*) FROM usuario_rol ur JOIN roles r ON r.id=ur.rol_id WHERE ur.usuario_id=$1 AND lower(r.nombre) IN ('profesor','administrativo','superadministrador')`, id).Scan(&count)
	return count == 1, err
}
func (r *AdminRepository) UpdateUser(c context.Context, id uuid.UUID, n, u, e string) error {
	_, x := r.pool.Exec(c, `UPDATE usuarios SET nombre=$2,usuario=$3,email=$4 WHERE id=$1`, id, n, u, e)
	return x
}

type RoleRow struct {
	ID     uuid.UUID `json:"id"`
	Nombre string    `json:"nombre"`
}

func (r *AdminRepository) ListRoles(c context.Context) ([]RoleRow, error) {
	rows, err := r.pool.Query(c, `SELECT id,nombre FROM roles ORDER BY nombre`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []RoleRow{}
	for rows.Next() {
		var item RoleRow
		if err = rows.Scan(&item.ID, &item.Nombre); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *AdminRepository) AssignableRoleIDs(c context.Context, roles []uuid.UUID) (bool, error) {
	if len(roles) != 1 {
		return false, nil
	}
	var count int
	err := r.pool.QueryRow(c, `SELECT count(*) FROM roles WHERE id=$1 AND lower(nombre) IN ('profesor','administrativo','superadministrador')`, roles[0]).Scan(&count)
	return count == 1, err
}
