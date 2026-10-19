package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"plataformaweb/backend/database"
	"plataformaweb/backend/domain"
)

type PendienteHandler struct{}

func NewPendienteHandler() *PendienteHandler { return &PendienteHandler{} }

func pagination(c fiber.Ctx) (int, int) {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return page, limit
}

func (h *PendienteHandler) List(c fiber.Ctx) error {
	page, limit := pagination(c)
	rows, err := database.DB.Pool.Query(c.Context(), `SELECT prestamo_id,equipo_id,equipo_codigo,equipo_nombre,profesor_id,profesor_nombre,COALESCE(ubicacion,''),fin,estado_equipo,vencido,minutos_retraso,falta_confirmacion FROM v_pendientes ORDER BY minutos_retraso DESC,fin ASC LIMIT $1 OFFSET $2`, limit, (page-1)*limit)
	if err != nil {
		return domain.NewInternalError(err)
	}
	defer rows.Close()
	items := []fiber.Map{}
	for rows.Next() {
		var loanID, equipoID, profesorID uuid.UUID
		var codigo, equipo, profesor, ubicacion, estado, falta string
		var fin any
		var vencido bool
		var retraso int
		if err := rows.Scan(&loanID, &equipoID, &codigo, &equipo, &profesorID, &profesor, &ubicacion, &fin, &estado, &vencido, &retraso, &falta); err != nil {
			return domain.NewInternalError(err)
		}
		items = append(items, fiber.Map{"prestamo_id": loanID, "equipo_id": equipoID, "equipo_codigo": codigo, "equipo_nombre": equipo, "profesor_id": profesorID, "profesor": profesor, "ubicacion": ubicacion, "fin": fin, "estado_equipo": estado, "vencido": vencido, "minutos_retraso": retraso, "falta_confirmacion": falta})
	}
	if err := rows.Err(); err != nil {
		return domain.NewInternalError(err)
	}
	return c.JSON(fiber.Map{"items": items, "page": page, "limit": limit})
}

func (h *PendienteHandler) Summary(c fiber.Ctx) error {
	var vencidos, confirmacion, total int
	err := database.DB.Pool.QueryRow(c.Context(), `SELECT count(*) FILTER (WHERE vencido),count(*) FILTER (WHERE estado_equipo='pendiente_confirmacion'),count(*) FROM v_pendientes`).Scan(&vencidos, &confirmacion, &total)
	if err != nil {
		return domain.NewInternalError(err)
	}
	return c.JSON(fiber.Map{"vencidos": vencidos, "pendiente_confirmacion": confirmacion, "total": total})
}
