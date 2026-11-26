package handler

import (
	"context"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"plataformaweb/backend/config"
	"plataformaweb/backend/database"
	"plataformaweb/backend/domain"
	"plataformaweb/backend/middleware"
	"plataformaweb/backend/service"
)

type PrestamoHandler struct{}
type prestamoUnidad struct {
	EquipoID uuid.UUID
	KitID    *uuid.UUID
	Estado   domain.EstadoEquipo
}

func NewPrestamoHandler() *PrestamoHandler { return &PrestamoHandler{} }

func lockUnidadPorCodigo(ctx context.Context, tx pgx.Tx, codigo string) (prestamoUnidad, error) {
	var u prestamoUnidad
	var kit uuid.NullUUID
	var fijo bool
	if err := tx.QueryRow(ctx, `SELECT id,kit_id,fijo_de_aula FROM equipos WHERE codigo=$1`, codigo).Scan(&u.EquipoID, &kit, &fijo); err != nil {
		if err == pgx.ErrNoRows {
			return u, domain.NewNotFoundError("Equipo no encontrado")
		}
		return u, err
	}
	if fijo {
		return u, domain.NewConflictError("Los equipos fijos de aula no se prestan")
	}
	if kit.Valid {
		u.KitID = &kit.UUID
		var state string
		if err := tx.QueryRow(ctx, `SELECT estado::text FROM kits WHERE id=$1 FOR UPDATE`, kit.UUID).Scan(&state); err != nil {
			return u, err
		}
		rows, err := tx.Query(ctx, `SELECT id FROM equipos WHERE kit_id=$1 ORDER BY id FOR UPDATE`, kit.UUID)
		if err != nil {
			return u, err
		}
		defer rows.Close()
		for rows.Next() {
			var id uuid.UUID
			if err := rows.Scan(&id); err != nil {
				return u, err
			}
		}
		if err := rows.Err(); err != nil {
			return u, err
		}
		u.Estado = domain.EstadoEquipo(state)
		return u, nil
	}
	var state string
	if err := tx.QueryRow(ctx, `SELECT estado::text FROM equipos WHERE id=$1 FOR UPDATE`, u.EquipoID).Scan(&state); err != nil {
		return u, err
	}
	u.Estado = domain.EstadoEquipo(state)
	return u, nil
}

func lockUnidadPrestamo(ctx context.Context, tx pgx.Tx, equipoID uuid.UUID, kitID *uuid.UUID) (prestamoUnidad, error) {
	u := prestamoUnidad{EquipoID: equipoID, KitID: kitID}
	var state string
	var err error
	if kitID != nil {
		err = tx.QueryRow(ctx, `SELECT estado::text FROM kits WHERE id=$1 FOR UPDATE`, *kitID).Scan(&state)
	} else {
		err = tx.QueryRow(ctx, `SELECT estado::text FROM equipos WHERE id=$1 FOR UPDATE`, equipoID).Scan(&state)
	}
	if err != nil {
		return u, err
	}
	u.Estado = domain.EstadoEquipo(state)
	return u, nil
}

func updateUnidad(ctx context.Context, tx pgx.Tx, u prestamoUnidad, state domain.EstadoEquipo, location *uuid.UUID) error {
	if u.KitID != nil {
		_, err := tx.Exec(ctx, `UPDATE kits SET estado=$2::equipment_state,ubicacion_id=COALESCE($3,ubicacion_id) WHERE id=$1`, *u.KitID, state, location)
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE equipos SET estado=$2::equipment_state,ubicacion_id=COALESCE($3,ubicacion_id) WHERE id=$1`, u.EquipoID, state, location)
	return err
}

func reservaActiva(ctx context.Context, tx pgx.Tx, u prestamoUnidad, profesorID uuid.UUID) (*uuid.UUID, error) {
	var rows pgx.Rows
	var err error
	if u.KitID != nil {
		rows, err = tx.Query(ctx, `SELECT id,profesor_id FROM reservas WHERE estado='confirmada' AND rango_horario @> (now() AT TIME ZONE 'UTC') AND ((recurso_tipo='kit' AND recurso_id=$1) OR (recurso_tipo='equipo' AND recurso_id IN (SELECT id FROM equipos WHERE kit_id=$1))) ORDER BY lower(rango_horario) FOR UPDATE`, *u.KitID)
	} else {
		rows, err = tx.Query(ctx, `SELECT id,profesor_id FROM reservas WHERE estado='confirmada' AND recurso_tipo='equipo' AND recurso_id=$1 AND rango_horario @> (now() AT TIME ZONE 'UTC') ORDER BY lower(rango_horario) FOR UPDATE`, u.EquipoID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var own *uuid.UUID
	for rows.Next() {
		var id, owner uuid.UUID
		if err := rows.Scan(&id, &owner); err != nil {
			return nil, err
		}
		if owner != profesorID {
			return nil, domain.NewConflictError("El equipo está reservado para otro profesor")
		}
		if own == nil {
			own = &id
		}
	}
	return own, rows.Err()
}

func (h *PrestamoHandler) Escanear(c fiber.Ctx) error {
	var input struct {
		Codigo string `json:"codigo"`
		Fin    string `json:"fin"`
	}
	if err := c.Bind().Body(&input); err != nil || len(strings.TrimSpace(input.Codigo)) == 0 || len(input.Codigo) > 64 {
		return domain.NewBadRequestError("Código inválido", nil)
	}
	fin, err := time.Parse(time.RFC3339, input.Fin)
	if err != nil || !fin.After(time.Now()) {
		return domain.NewBadRequestError("fin inválido", nil)
	}
	user := c.Locals(middleware.UserLocalKey).(*domain.UsuarioAuth)
	var id uuid.UUID
	err = database.WithTx(c.Context(), database.DB.Pool, func(tx pgx.Tx) error {
		u, err := lockUnidadPorCodigo(c.Context(), tx, strings.ToUpper(strings.TrimSpace(input.Codigo)))
		if err != nil {
			return err
		}
		var existing uuid.UUID
		if u.KitID != nil {
			err = tx.QueryRow(c.Context(), `SELECT id FROM prestamos WHERE kit_id=$1 AND profesor_id=$2 AND estado='activo'`, *u.KitID, user.ID).Scan(&existing)
		} else {
			err = tx.QueryRow(c.Context(), `SELECT id FROM prestamos WHERE equipo_id=$1 AND profesor_id=$2 AND estado='activo'`, u.EquipoID, user.ID).Scan(&existing)
		}
		if err == nil {
			id = existing
			return nil
		}
		if err != pgx.ErrNoRows {
			return err
		}
		if u.Estado != domain.EstadoDisponible {
			return domain.NewConflictError("Equipo no disponible")
		}
		reservationID, err := reservaActiva(c.Context(), tx, u, user.ID)
		if err != nil {
			return err
		}
		if err := domain.ValidarTransicion(u.Estado, domain.EstadoEnUso); err != nil {
			return domain.NewConflictError("Transición de equipo inválida")
		}
		if err := tx.QueryRow(c.Context(), `INSERT INTO prestamos(reserva_id,equipo_id,kit_id,profesor_id,salida,fin) VALUES($1,$2,$3,$4,now(),$5) RETURNING id`, reservationID, u.EquipoID, u.KitID, user.ID, fin.UTC()).Scan(&id); err != nil {
			return err
		}
		if err := updateUnidad(c.Context(), tx, u, domain.EstadoEnUso, nil); err != nil {
			return err
		}
		return service.RegistrarMovimiento(c.Context(), tx, service.MovimientoInput{EquipoID: u.EquipoID, UsuarioID: user.ID, Accion: domain.MovimientoPrestamoIniciado, EstadoAnterior: string(u.Estado), EstadoNuevo: string(domain.EstadoEnUso)})
	})
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"id": id})
}

func (h *PrestamoHandler) Ubicacion(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return domain.NewBadRequestError("ID inválido", nil)
	}
	var input struct {
		UbicacionID uuid.UUID `json:"ubicacion_id"`
	}
	if err = c.Bind().Body(&input); err != nil || input.UbicacionID == uuid.Nil {
		return domain.NewBadRequestError("Ubicación inválida", nil)
	}
	user := c.Locals(middleware.UserLocalKey).(*domain.UsuarioAuth)
	err = database.WithTx(c.Context(), database.DB.Pool, func(tx pgx.Tx) error {
		var eq, owner uuid.UUID
		var kit uuid.NullUUID
		if err := tx.QueryRow(c.Context(), `SELECT equipo_id,kit_id,profesor_id FROM prestamos WHERE id=$1 AND estado='activo' FOR UPDATE`, id).Scan(&eq, &kit, &owner); err != nil {
			if err == pgx.ErrNoRows {
				return domain.NewNotFoundError("Préstamo activo no encontrado")
			}
			return err
		}
		if owner != user.ID {
			return domain.NewForbiddenError("No puede modificar este préstamo")
		}
		var exists bool
		if err := tx.QueryRow(c.Context(), `SELECT EXISTS(SELECT 1 FROM ubicaciones WHERE id=$1)`, input.UbicacionID).Scan(&exists); err != nil || !exists {
			return domain.NewNotFoundError("Ubicación no encontrada")
		}
		var kitID *uuid.UUID
		if kit.Valid {
			kitID = &kit.UUID
		}
		u, err := lockUnidadPrestamo(c.Context(), tx, eq, kitID)
		if err != nil {
			return err
		}
		if err := updateUnidad(c.Context(), tx, u, u.Estado, &input.UbicacionID); err != nil {
			return err
		}
		return service.RegistrarMovimiento(c.Context(), tx, service.MovimientoInput{EquipoID: eq, UsuarioID: user.ID, Accion: domain.MovimientoUbicacionActualizada, UbicacionNuevaID: &input.UbicacionID})
	})
	if err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *PrestamoHandler) Devolver(c fiber.Ctx) error { return h.confirmarProfesor(c) }
func (h *PrestamoHandler) confirmarProfesor(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return domain.NewBadRequestError("ID inválido", nil)
	}
	user := c.Locals(middleware.UserLocalKey).(*domain.UsuarioAuth)
	err = database.WithTx(c.Context(), database.DB.Pool, func(tx pgx.Tx) error {
		var eq, owner uuid.UUID
		var kit uuid.NullUUID
		var confirmed bool
		if err := tx.QueryRow(c.Context(), `SELECT equipo_id,kit_id,profesor_id,confirmacion_profesor FROM prestamos WHERE id=$1 AND estado='activo' FOR UPDATE`, id).Scan(&eq, &kit, &owner, &confirmed); err != nil {
			if err == pgx.ErrNoRows {
				return domain.NewNotFoundError("Préstamo activo no encontrado")
			}
			return err
		}
		if owner != user.ID {
			return domain.NewForbiddenError("No puede devolver este préstamo")
		}
		if confirmed {
			return domain.NewConflictError("La devolución ya fue confirmada por el profesor")
		}
		var kitID *uuid.UUID
		if kit.Valid {
			kitID = &kit.UUID
		}
		u, err := lockUnidadPrestamo(c.Context(), tx, eq, kitID)
		if err != nil {
			return err
		}
		if err := domain.ValidarTransicion(u.Estado, domain.EstadoPendienteConfirmacion); err != nil {
			return domain.NewConflictError("Transición de equipo inválida")
		}
		if _, err := tx.Exec(c.Context(), `UPDATE prestamos SET confirmacion_profesor=true WHERE id=$1`, id); err != nil {
			return err
		}
		if err := updateUnidad(c.Context(), tx, u, domain.EstadoPendienteConfirmacion, nil); err != nil {
			return err
		}
		return service.RegistrarMovimiento(c.Context(), tx, service.MovimientoInput{EquipoID: eq, UsuarioID: user.ID, Accion: domain.MovimientoDevolucionMarcada, EstadoAnterior: string(u.Estado), EstadoNuevo: string(domain.EstadoPendienteConfirmacion)})
	})
	if err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *PrestamoHandler) Confirmar(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return domain.NewBadRequestError("ID inválido", nil)
	}
	user := c.Locals(middleware.UserLocalKey).(*domain.UsuarioAuth)
	err = database.WithTx(c.Context(), database.DB.Pool, func(tx pgx.Tx) error {
		var eq uuid.UUID
		var kit uuid.NullUUID
		var professorConfirmed, adminConfirmed bool
		if err := tx.QueryRow(c.Context(), `SELECT equipo_id,kit_id,confirmacion_profesor,confirmacion_admin FROM prestamos WHERE id=$1 AND estado='activo' FOR UPDATE`, id).Scan(&eq, &kit, &professorConfirmed, &adminConfirmed); err != nil {
			if err == pgx.ErrNoRows {
				return domain.NewNotFoundError("Préstamo activo no encontrado")
			}
			return err
		}
		if adminConfirmed {
			return domain.NewConflictError("La devolución ya fue confirmada por el administrativo")
		}
		var kitID *uuid.UUID
		if kit.Valid {
			kitID = &kit.UUID
		}
		u, err := lockUnidadPrestamo(c.Context(), tx, eq, kitID)
		if err != nil {
			return err
		}
		eqState, loanState := domain.EstadoPendienteConfirmacion, "activo"
		if professorConfirmed {
			eqState, loanState = domain.EstadoDisponible, "devuelto"
		}
		if err := domain.ValidarTransicion(u.Estado, eqState); err != nil {
			return domain.NewConflictError("Transición de equipo inválida")
		}
		if _, err := tx.Exec(c.Context(), `UPDATE prestamos SET confirmacion_admin=true,estado=$2::loan_state,devolucion=CASE WHEN $2='devuelto' THEN now() ELSE devolucion END WHERE id=$1`, id, loanState); err != nil {
			return err
		}
		if err := updateUnidad(c.Context(), tx, u, eqState, nil); err != nil {
			return err
		}
		return service.RegistrarMovimiento(c.Context(), tx, service.MovimientoInput{EquipoID: eq, UsuarioID: user.ID, Accion: domain.MovimientoDevolucionConfirmada, EstadoAnterior: string(u.Estado), EstadoNuevo: string(eqState)})
	})
	if err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *PrestamoHandler) CierreForzado(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return domain.NewBadRequestError("ID inválido", nil)
	}
	var input struct {
		Motivo string `json:"motivo"`
	}
	if err = c.Bind().Body(&input); err != nil || len(strings.TrimSpace(input.Motivo)) < 3 || len(input.Motivo) > 500 {
		return domain.NewBadRequestError("Motivo inválido", nil)
	}
	user := c.Locals(middleware.UserLocalKey).(*domain.UsuarioAuth)
	grace := 15
	if config.Env != nil {
		grace = config.Env.App.VencimientoGraciaMin
	}
	err = database.WithTx(c.Context(), database.DB.Pool, func(tx pgx.Tx) error {
		var eq uuid.UUID
		var kit uuid.NullUUID
		var deadline time.Time
		if err := tx.QueryRow(c.Context(), `SELECT equipo_id,kit_id,fin FROM prestamos WHERE id=$1 AND estado='activo' FOR UPDATE`, id).Scan(&eq, &kit, &deadline); err != nil {
			if err == pgx.ErrNoRows {
				return domain.NewNotFoundError("Préstamo activo no encontrado")
			}
			return err
		}
		if !time.Now().After(deadline.Add(time.Duration(grace) * time.Minute)) {
			return domain.NewConflictError("El préstamo aún no está vencido")
		}
		var kitID *uuid.UUID
		if kit.Valid {
			kitID = &kit.UUID
		}
		u, err := lockUnidadPrestamo(c.Context(), tx, eq, kitID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(c.Context(), `UPDATE prestamos SET estado='devuelto',devolucion=now(),confirmacion_admin=true,motivo_cierre=$2 WHERE id=$1`, id, strings.TrimSpace(input.Motivo)); err != nil {
			return err
		}
		if err := updateUnidad(c.Context(), tx, u, domain.EstadoDisponible, nil); err != nil {
			return err
		}
		return service.RegistrarMovimiento(c.Context(), tx, service.MovimientoInput{EquipoID: eq, UsuarioID: user.ID, Accion: domain.MovimientoCierreForzado, EstadoAnterior: string(u.Estado), EstadoNuevo: string(domain.EstadoDisponible), Nota: strings.TrimSpace(input.Motivo)})
	})
	if err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
