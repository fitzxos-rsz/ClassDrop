package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"plataformaweb/backend/database"
	"plataformaweb/backend/domain"
	"plataformaweb/backend/repository"
	"strconv"
	"time"
)

type HistorialHandler struct {
	repo *repository.MovimientoRepository
}

func NewHistorialHandler() *HistorialHandler {
	if database.DB == nil {
		return &HistorialHandler{}
	}
	return &HistorialHandler{repository.NewMovimientoRepository(database.DB.Pool)}
}
func (h *HistorialHandler) GetAll(c fiber.Ctx) error {
	id, e := uuid.Parse(c.Params("id"))
	if e != nil {
		return domain.NewBadRequestError("ID de equipo inválido", nil)
	}
	p, _ := strconv.Atoi(c.Query("page", "1"))
	if p < 1 {
		p = 1
	}
	l, _ := strconv.Atoi(c.Query("limit", "20"))
	if l < 1 || l > 100 {
		l = 20
	}
	var f, t *time.Time
	if x := c.Query("desde"); x != "" {
		v, e := time.Parse(time.RFC3339, x)
		if e != nil {
			return domain.NewBadRequestError("desde debe ser RFC3339", nil)
		}
		f = &v
	}
	if x := c.Query("hasta"); x != "" {
		v, e := time.Parse(time.RFC3339, x)
		if e != nil {
			return domain.NewBadRequestError("hasta debe ser RFC3339", nil)
		}
		t = &v
	}
	x, e := h.repo.List(c.Context(), id, c.Query("accion"), f, t, l, (p-1)*l)
	if e != nil {
		return domain.NewInternalError(e)
	}
	return c.JSON(fiber.Map{"items": x, "page": p, "limit": l})
}
