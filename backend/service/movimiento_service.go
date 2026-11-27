package service

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type MovimientoInput struct {
	PrestamoID                                *uuid.UUID
	EquipoID, UsuarioID                       uuid.UUID
	Accion, EstadoAnterior, EstadoNuevo, Nota string
	UbicacionAnteriorID, UbicacionNuevaID     *uuid.UUID
}

func RegistrarMovimiento(ctx context.Context, tx pgx.Tx, m MovimientoInput) error {
	d, _ := json.Marshal(map[string]any{"accion": m.Accion, "estado_anterior": m.EstadoAnterior, "estado_nuevo": m.EstadoNuevo, "nota": m.Nota})
	_, e := tx.Exec(ctx, `INSERT INTO movimientos(prestamo_id,equipo_id,usuario_id,tipo,accion,estado_anterior,estado_nuevo,ubicacion_anterior_id,ubicacion_nueva_id,nota,detalle) VALUES($1,$2,$3,$4,$4,$5,$6,$7,$8,$9,$10)`, m.PrestamoID, m.EquipoID, m.UsuarioID, m.Accion, m.EstadoAnterior, m.EstadoNuevo, m.UbicacionAnteriorID, m.UbicacionNuevaID, m.Nota, d)
	return e
}
