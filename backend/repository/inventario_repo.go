package repository

import (
	"context"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type InventarioRepository struct{ pool *pgxpool.Pool }

func NewInventarioRepository(p *pgxpool.Pool) *InventarioRepository { return &InventarioRepository{p} }

type Ubicacion struct {
	ID     uuid.UUID `json:"id"`
	Nombre string    `json:"nombre"`
	Tipo   string    `json:"tipo"`
}

func (r *InventarioRepository) CreateUbicacion(c context.Context, n, t string) (uuid.UUID, error) {
	var id uuid.UUID
	e := r.pool.QueryRow(c, `INSERT INTO ubicaciones(nombre,tipo)VALUES($1,$2) RETURNING id`, n, t).Scan(&id)
	return id, e
}
func (r *InventarioRepository) ListUbicaciones(c context.Context) ([]Ubicacion, error) {
	rows, e := r.pool.Query(c, `SELECT id,nombre,tipo FROM ubicaciones ORDER BY nombre`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Ubicacion{}
	for rows.Next() {
		var x Ubicacion
		e = rows.Scan(&x.ID, &x.Nombre, &x.Tipo)
		if e != nil {
			return nil, e
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

type Equipo struct {
	ID          uuid.UUID `json:"id"`
	Codigo      string    `json:"codigo"`
	Nombre      string    `json:"nombre"`
	Tipo        string    `json:"tipo"`
	Estado      string    `json:"estado"`
	Ubicacion   string    `json:"ubicacion"`
	Responsable string    `json:"responsable,omitempty"`
	Fijo        bool      `json:"fijo_de_aula"`
}

func (r *InventarioRepository) CreateEquipo(c context.Context, cod, n, t string, u uuid.UUID, f bool) (uuid.UUID, error) {
	var id uuid.UUID
	e := r.pool.QueryRow(c, `INSERT INTO equipos(codigo,codigo_qr,nombre,tipo,ubicacion_id,ubicacion_origen_id,fijo_de_aula)VALUES($1,$1,$2,$3,$4,$4,$5) RETURNING id`, cod, n, t, u, f).Scan(&id)
	return id, e
}
func (r *InventarioRepository) Catalogo(c context.Context, t, estado, texto string, l, o int) ([]Equipo, error) {
	rows, e := r.pool.Query(c, `SELECT id,codigo,nombre,tipo,estado,COALESCE(ubicacion,''),COALESCE(responsable,''),false FROM v_catalogo_equipos WHERE ($1='' OR tipo=$1) AND ($2='' OR estado::text=$2) AND ($3='' OR nombre ILIKE '%'||$3||'%' OR codigo ILIKE '%'||$3||'%') ORDER BY nombre LIMIT $4 OFFSET $5`, t, estado, texto, l, o)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []Equipo{}
	for rows.Next() {
		var x Equipo
		e = rows.Scan(&x.ID, &x.Codigo, &x.Nombre, &x.Tipo, &x.Estado, &x.Ubicacion, &x.Responsable, &x.Fijo)
		if e != nil {
			return nil, e
		}
		out = append(out, x)
	}
	return out, rows.Err()
}
func (r *InventarioRepository) ByCodigo(c context.Context, cod string) (*Equipo, error) {
	var x Equipo
	e := r.pool.QueryRow(c, `SELECT e.id,e.codigo,e.nombre,e.tipo,e.estado,u.nombre,e.fijo_de_aula FROM equipos e JOIN ubicaciones u ON u.id=e.ubicacion_id WHERE e.codigo=$1`, cod).Scan(&x.ID, &x.Codigo, &x.Nombre, &x.Tipo, &x.Estado, &x.Ubicacion, &x.Fijo)
	if e != nil {
		return nil, e
	}
	return &x, nil
}
