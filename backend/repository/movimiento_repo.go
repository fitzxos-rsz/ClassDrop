package repository

import (
	"context"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

type MovimientoRow struct {
	ID             uuid.UUID `json:"id"`
	Accion         string    `json:"accion"`
	EstadoAnterior *string   `json:"estado_anterior"`
	EstadoNuevo    *string   `json:"estado_nuevo"`
	Nota           *string   `json:"nota"`
	CreadoEn       time.Time `json:"fecha"`
}
type MovimientoRepository struct{ pool *pgxpool.Pool }

func NewMovimientoRepository(p *pgxpool.Pool) *MovimientoRepository { return &MovimientoRepository{p} }
func (r *MovimientoRepository) List(c context.Context, e uuid.UUID, a string, from, to *time.Time, l, o int) ([]MovimientoRow, error) {
	rows, er := r.pool.Query(c, `SELECT id,accion,estado_anterior,estado_nuevo,nota,creado_en FROM movimientos WHERE equipo_id=$1 AND ($2='' OR accion=$2) AND ($3::timestamptz IS NULL OR creado_en >= $3) AND ($4::timestamptz IS NULL OR creado_en <= $4) ORDER BY creado_en DESC LIMIT $5 OFFSET $6`, e, a, from, to, l, o)
	if er != nil {
		return nil, er
	}
	defer rows.Close()
	out := []MovimientoRow{}
	for rows.Next() {
		var x MovimientoRow
		if er = rows.Scan(&x.ID, &x.Accion, &x.EstadoAnterior, &x.EstadoNuevo, &x.Nota, &x.CreadoEn); er != nil {
			return nil, er
		}
		out = append(out, x)
	}
	return out, rows.Err()
}
