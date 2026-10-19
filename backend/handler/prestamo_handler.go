package handler

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"plataformaweb/backend/database"
	"plataformaweb/backend/domain"
	"plataformaweb/backend/middleware"
	"plataformaweb/backend/service"
	"strings"
	"time"
)

type PrestamoHandler struct{}

func NewPrestamoHandler() *PrestamoHandler { return &PrestamoHandler{} }
func updateUnit(ctx fiber.Ctx, tx pgx.Tx, id uuid.UUID, state string, loc *uuid.UUID) error {
	var kit uuid.NullUUID
	if e := tx.QueryRow(ctx.Context(), `SELECT kit_id FROM equipos WHERE id=$1 FOR UPDATE`, id).Scan(&kit); e != nil {
		return e
	}
	if kit.Valid {
		if _, e := tx.Exec(ctx.Context(), `UPDATE kits SET estado=$2::equipment_state,ubicacion_id=COALESCE($3,ubicacion_id) WHERE id=$1`, kit.UUID, state, loc); e != nil {
			return e
		}
		_, e := tx.Exec(ctx.Context(), `UPDATE equipos SET estado=$2::equipment_state,ubicacion_id=COALESCE($3,ubicacion_id) WHERE kit_id=$1`, kit.UUID, state, loc)
		return e
	}
	_, e := tx.Exec(ctx.Context(), `UPDATE equipos SET estado=$2::equipment_state,ubicacion_id=COALESCE($3,ubicacion_id) WHERE id=$1`, id, state, loc)
	return e
}
func (h *PrestamoHandler) Escanear(c fiber.Ctx) error {
	var x struct{ Codigo, Fin string }
	if e := c.Bind().Body(&x); e != nil || x.Codigo == "" {
		return domain.NewBadRequestError("Código inválido", nil)
	}
	fin, e := time.Parse(time.RFC3339, x.Fin)
	if e != nil || !fin.After(time.Now()) {
		return domain.NewBadRequestError("fin inválido", nil)
	}
	u := c.Locals(middleware.UserLocalKey).(*domain.UsuarioAuth)
	var loan uuid.UUID
	e = database.WithTx(c.Context(), database.DB.Pool, func(tx pgx.Tx) error {
		var eq uuid.UUID
		var st string
		if e := tx.QueryRow(c.Context(), `SELECT id,estado::text FROM equipos WHERE codigo=$1 FOR UPDATE`, x.Codigo).Scan(&eq, &st); e != nil {
			return e
		}
		var existing uuid.UUID
		e := tx.QueryRow(c.Context(), `SELECT id FROM prestamos WHERE equipo_id=$1 AND estado='activo' AND profesor_id=$2`, eq, u.ID).Scan(&existing)
		if e == nil {
			loan = existing
			return nil
		}
		if st != "disponible" {
			return domain.NewBadRequestError("Equipo no disponible", nil)
		}
		var reservaID *uuid.UUID
		var foundReserva uuid.UUID
		e = tx.QueryRow(c.Context(), `SELECT id FROM reservas WHERE recurso_id=$1 AND recurso_tipo='equipo' AND profesor_id=$2 AND estado='confirmada' AND rango_horario @> (now() AT TIME ZONE 'UTC') LIMIT 1`, eq, u.ID).Scan(&foundReserva)
		if e == nil {
			reservaID = &foundReserva
		} else if e != pgx.ErrNoRows {
			return e
		}
		e = tx.QueryRow(c.Context(), `INSERT INTO prestamos(reserva_id,equipo_id,profesor_id,salida)VALUES($1,$2,$3,now()) RETURNING id`, reservaID, eq, u.ID).Scan(&loan)
		if e != nil {
			return e
		}
		if e = updateUnit(c, tx, eq, "en_uso", nil); e != nil {
			return e
		}
		return service.RegistrarMovimiento(c.Context(), tx, service.MovimientoInput{EquipoID: eq, UsuarioID: u.ID, Accion: domain.MovimientoPrestamoIniciado, EstadoAnterior: "disponible", EstadoNuevo: "en_uso"})
	})
	if e != nil {
		slog.Error("loan_scan_failed", slog.String("error", e.Error()))
		return domain.NewBadRequestError("No se pudo iniciar el préstamo", nil)
	}
	return c.Status(201).JSON(fiber.Map{"id": loan})
}
func (h *PrestamoHandler) Ubicacion(c fiber.Ctx) error {
	id, e := uuid.Parse(c.Params("id"))
	if e != nil {
		return domain.NewBadRequestError("ID inválido", nil)
	}
	var x struct {
		UbicacionID uuid.UUID `json:"ubicacion_id"`
	}
	if e = c.Bind().Body(&x); e != nil || x.UbicacionID == uuid.Nil {
		return domain.NewBadRequestError("Ubicación inválida", nil)
	}
	u := c.Locals(middleware.UserLocalKey).(*domain.UsuarioAuth)
	e = database.WithTx(c.Context(), database.DB.Pool, func(tx pgx.Tx) error {
		var eq, prof uuid.UUID
		if e := tx.QueryRow(c.Context(), `SELECT equipo_id,profesor_id FROM prestamos WHERE id=$1 AND estado='activo' FOR UPDATE`, id).Scan(&eq, &prof); e != nil {
			return e
		}
		if prof != u.ID {
			return domain.NewForbiddenError("No puede modificar este préstamo")
		}
		return updateUnit(c, tx, eq, "en_uso", &x.UbicacionID)
	})
	if e != nil {
		return e
	}
	return c.SendStatus(204)
}
func (h *PrestamoHandler) Devolver(c fiber.Ctx) error  { return h.confirm(c, true) }
func (h *PrestamoHandler) Confirmar(c fiber.Ctx) error { return h.confirm(c, false) }
func (h *PrestamoHandler) confirm(c fiber.Ctx, mark bool) error {
	id, e := uuid.Parse(c.Params("id"))
	if e != nil {
		return domain.NewBadRequestError("ID inválido", nil)
	}
	u := c.Locals(middleware.UserLocalKey).(*domain.UsuarioAuth)
	admin := has(u.Permisos, "confirmar_devolucion")
	e = database.WithTx(c.Context(), database.DB.Pool, func(tx pgx.Tx) error {
		var eq, prof uuid.UUID
		var cp, ca bool
		if e := tx.QueryRow(c.Context(), `SELECT equipo_id,profesor_id,confirmacion_profesor,confirmacion_admin FROM prestamos WHERE id=$1 FOR UPDATE`, id).Scan(&eq, &prof, &cp, &ca); e != nil {
			return e
		}
		if u.ID != prof && !admin {
			return domain.NewForbiddenError("No puede operar este préstamo")
		}
		if u.ID == prof {
			cp = true
		} else {
			ca = true
		}
		loanState := "activo"
		equipmentState := "pendiente_confirmacion"
		if cp && ca {
			loanState = "devuelto"
			equipmentState = "disponible"
		}
		if _, e := tx.Exec(c.Context(), `UPDATE prestamos SET confirmacion_profesor=$2,confirmacion_admin=$3,estado=$4::loan_state,devolucion=CASE WHEN $4::loan_state='devuelto'::loan_state THEN now() ELSE devolucion END WHERE id=$1`, id, cp, ca, loanState); e != nil {
			return e
		}
		return updateUnit(c, tx, eq, equipmentState, nil)
	})
	if e != nil {
		return e
	}
	return c.SendStatus(204)
}
func (h *PrestamoHandler) CierreForzado(c fiber.Ctx) error {
	id, e := uuid.Parse(c.Params("id"))
	if e != nil {
		return domain.NewBadRequestError("ID inválido", nil)
	}
	var x struct{ Motivo string }
	if e = c.Bind().Body(&x); e != nil || len(strings.TrimSpace(x.Motivo)) < 3 || len(x.Motivo) > 500 {
		return domain.NewBadRequestError("Motivo inválido", nil)
	}
	e = database.WithTx(c.Context(), database.DB.Pool, func(tx pgx.Tx) error {
		var eq uuid.UUID
		if e := tx.QueryRow(c.Context(), `SELECT equipo_id FROM prestamos WHERE id=$1 FOR UPDATE`, id).Scan(&eq); e != nil {
			return e
		}
		if _, e := tx.Exec(c.Context(), `UPDATE prestamos SET estado='devuelto',devolucion=now(),confirmacion_admin=true,motivo_cierre=$2 WHERE id=$1`, id, x.Motivo); e != nil {
			return e
		}
		return updateUnit(c, tx, eq, "disponible", nil)
	})
	if e != nil {
		return e
	}
	return c.SendStatus(204)
}
