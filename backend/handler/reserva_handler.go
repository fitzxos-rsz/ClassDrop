package handler

import (
	"errors"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"plataformaweb/backend/config"
	"plataformaweb/backend/database"
	"plataformaweb/backend/domain"
	"plataformaweb/backend/middleware"
	"plataformaweb/backend/service"
	"strings"
	"time"
)

type ReservaHandler struct{}

func NewReservaHandler() *ReservaHandler { return &ReservaHandler{} }

type reservaInput struct {
	RecursoID      uuid.UUID `json:"recurso_id"`
	RecursoTipo    string    `json:"recurso_tipo"`
	Inicio         string    `json:"inicio"`
	Fin            string    `json:"fin"`
	Tipo           string    `json:"tipo"`
	Grupo          string    `json:"grupo"`
	ReceptorNombre string    `json:"receptor_nombre"`
}

func parseReserva(x reservaInput) (time.Time, time.Time, error) {
	if x.RecursoID == uuid.Nil || !(x.RecursoTipo == "equipo" || x.RecursoTipo == "kit") || !(x.Tipo == "clase" || x.Tipo == "extra_clase") || strings.TrimSpace(x.Grupo) == "" {
		return time.Time{}, time.Time{}, domain.NewBadRequestError("Datos de reserva inválidos", nil)
	}
	a, e := time.Parse(time.RFC3339, x.Inicio)
	if e != nil {
		return a, a, domain.NewBadRequestError("inicio debe ser RFC3339", nil)
	}
	b, e := time.Parse(time.RFC3339, x.Fin)
	if e != nil || !b.After(a) || a.Before(time.Now().Add(-time.Minute)) {
		return a, b, domain.NewBadRequestError("Horario de reserva inválido", nil)
	}
	if b.Sub(a) > 12*time.Hour {
		return a, b, domain.NewBadRequestError("La duración máxima es 12 horas", nil)
	}
	return a, b, nil
}
func (h *ReservaHandler) Create(c fiber.Ctx) error {
	var x reservaInput
	if e := c.Bind().Body(&x); e != nil {
		return domain.NewBadRequestError("JSON inválido", nil)
	}
	a, b, e := parseReserva(x)
	if e != nil {
		return e
	}
	actor := c.Locals(middleware.UserLocalKey).(*domain.UsuarioAuth)
	prof := actor.ID
	if raw := c.Query("profesor_id"); raw != "" {
		if !has(actor.Permisos, "gestionar_reservas") {
			return domain.NewForbiddenError("No puede crear reservas para otro usuario")
		}
		prof, e = uuid.Parse(raw)
		if e != nil {
			return domain.NewBadRequestError("profesor_id inválido", nil)
		}
	}
	var id uuid.UUID
	e = database.WithTx(c.Context(), database.DB.Pool, func(tx pgx.Tx) error {
		var active int
		if e := tx.QueryRow(c.Context(), `SELECT count(*) FROM reservas WHERE profesor_id=$1 AND estado='confirmada' AND upper(rango_horario)>now()`, prof).Scan(&active); e != nil {
			return e
		}
		if active >= config.Env.App.MaxActiveReservations {
			return domain.NewBadRequestError("Alcanzó el límite de reservas activas", nil)
		}
		if x.RecursoTipo == "equipo" {
			var estado string
			var fijo bool
			if e := tx.QueryRow(c.Context(), `SELECT estado::text,fijo_de_aula FROM equipos WHERE id=$1 FOR UPDATE`, x.RecursoID).Scan(&estado, &fijo); e != nil {
				return e
			}
			if fijo || estado == "mantenimiento" || estado == "extraviado" || estado == "baja" {
				return domain.NewBadRequestError("El equipo no es prestable", nil)
			}
		}
		e := tx.QueryRow(c.Context(), `INSERT INTO reservas(recurso_id,recurso_tipo,profesor_id,fecha,rango_horario,tipo_clase,grupo,receptor_nombre,estado) VALUES($1,$2,$3,$4,tsrange($5,$6,'[)'),$7,$8,$9,'confirmada') RETURNING id`, x.RecursoID, x.RecursoTipo, prof, a.Format("2006-01-02"), a.UTC().Format("2006-01-02 15:04:05"), b.UTC().Format("2006-01-02 15:04:05"), x.Tipo, x.Grupo, x.ReceptorNombre).Scan(&id)
		if e != nil {
			return e
		}
		if x.RecursoTipo == "equipo" {
			return service.RegistrarMovimiento(c.Context(), tx, service.MovimientoInput{EquipoID: x.RecursoID, UsuarioID: actor.ID, Accion: domain.MovimientoReservaCreada, Nota: "Reserva creada"})
		}
		return nil
	})
	if e != nil {
		var pe *pgconn.PgError
		if errors.As(e, &pe) && pe.Code == "23P01" {
			return &domain.AppError{HTTPStatus: 409, Code: "RESERVATION_CONFLICT", Message: "El recurso ya tiene una reserva en ese horario"}
		}
		return e
	}
	return c.Status(201).JSON(fiber.Map{"id": id})
}
func (h *ReservaHandler) Disponibilidad(c fiber.Ctx) error {
	id, e := uuid.Parse(c.Params("id"))
	if e != nil {
		return domain.NewBadRequestError("ID inválido", nil)
	}
	from, e := time.Parse(time.RFC3339, c.Query("desde"))
	if e != nil {
		return domain.NewBadRequestError("desde debe ser RFC3339", nil)
	}
	to, e := time.Parse(time.RFC3339, c.Query("hasta"))
	if e != nil || !to.After(from) || to.Sub(from) > 7*24*time.Hour {
		return domain.NewBadRequestError("hasta inválido", nil)
	}
	rows, e := database.DB.Pool.Query(c.Context(), `SELECT lower(rango_horario),upper(rango_horario) FROM reservas WHERE recurso_id=$1 AND recurso_tipo='equipo' AND estado='confirmada' AND rango_horario && tsrange($2,$3,'[)') ORDER BY rango_horario`, id, from.Format("2006-01-02 15:04:05"), to.Format("2006-01-02 15:04:05"))
	if e != nil {
		return domain.NewInternalError(e)
	}
	defer rows.Close()
	cursor := from
	holes := []fiber.Map{}
	for rows.Next() {
		var a, b time.Time
		if e = rows.Scan(&a, &b); e != nil {
			return domain.NewInternalError(e)
		}
		if a.After(cursor) {
			holes = append(holes, fiber.Map{"inicio": cursor, "fin": a})
		}
		if b.After(cursor) {
			cursor = b
		}
	}
	if cursor.Before(to) {
		holes = append(holes, fiber.Map{"inicio": cursor, "fin": to})
	}
	return c.JSON(fiber.Map{"equipo_id": id, "huecos": holes})
}
func (h *ReservaHandler) Mias(c fiber.Ctx) error { return h.list(c, true) }
func (h *ReservaHandler) List(c fiber.Ctx) error { return h.list(c, false) }
func (h *ReservaHandler) list(c fiber.Ctx, mine bool) error {
	u := c.Locals(middleware.UserLocalKey).(*domain.UsuarioAuth)
	q := `SELECT v.id,v.fecha,v.rango_horario::text,v.tipo_clase,v.grupo,v.recurso_codigo,v.ubicacion,v.profesor_nombre,v.estado,v.vencido FROM v_reservas_detalle v JOIN reservas r ON r.id=v.id WHERE true`
	args := []any{}
	if mine {
		q += ` AND r.profesor_id=$1`
		args = append(args, u.ID)
	}
	rows, e := database.DB.Pool.Query(c.Context(), q, args...)
	if e != nil {
		return domain.NewInternalError(e)
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var id uuid.UUID
		var fecha time.Time
		var rango string
		var tipo, grupo, cod, ubi, prof, estado string
		var venc bool
		if e = rows.Scan(&id, &fecha, &rango, &tipo, &grupo, &cod, &ubi, &prof, &estado, &venc); e != nil {
			return domain.NewInternalError(e)
		}
		items = append(items, fiber.Map{"id": id, "fecha": fecha, "horario": rango, "estado": estado, "recurso": cod, "vencida": venc})
	}
	return c.JSON(fiber.Map{"items": items})
}
func (h *ReservaHandler) Cancel(c fiber.Ctx) error {
	id, e := uuid.Parse(c.Params("id"))
	if e != nil {
		return domain.NewBadRequestError("ID inválido", nil)
	}
	u := c.Locals(middleware.UserLocalKey).(*domain.UsuarioAuth)
	admin := has(u.Permisos, "gestionar_reservas")
	var n pgconn.CommandTag
	if admin {
		n, e = database.DB.Pool.Exec(c.Context(), `UPDATE reservas SET estado='cancelada' WHERE id=$1 AND estado='confirmada'`, id)
	} else {
		n, e = database.DB.Pool.Exec(c.Context(), `UPDATE reservas SET estado='cancelada' WHERE id=$1 AND profesor_id=$2 AND estado='confirmada' AND lower(rango_horario)>now()`, id, u.ID)
	}
	if e != nil {
		return domain.NewInternalError(e)
	}
	if n.RowsAffected() == 0 {
		return domain.NewForbiddenError("No puede cancelar esta reserva")
	}
	return c.SendStatus(204)
}
func has(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}
