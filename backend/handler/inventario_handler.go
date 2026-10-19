package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	qrcode "github.com/skip2/go-qrcode"
	"plataformaweb/backend/config"
	"plataformaweb/backend/database"
	"plataformaweb/backend/domain"
	"plataformaweb/backend/repository"
	"strconv"
	"strings"
)

type InventarioHandler struct {
	r *repository.InventarioRepository
}

func NewInventarioHandler() *InventarioHandler {
	if database.DB == nil {
		return &InventarioHandler{}
	}
	return &InventarioHandler{repository.NewInventarioRepository(database.DB.Pool)}
}
func (h *InventarioHandler) CreateUbicacion(c fiber.Ctx) error {
	var x struct{ Nombre, Tipo string }
	if e := c.Bind().Body(&x); e != nil || len(x.Nombre) < 2 {
		return domain.NewBadRequestError("Ubicación inválida", nil)
	}
	id, e := h.r.CreateUbicacion(c.Context(), x.Nombre, x.Tipo)
	if e != nil {
		return domain.NewInternalError(e)
	}
	return c.Status(201).JSON(fiber.Map{"id": id})
}
func (h *InventarioHandler) ListUbicaciones(c fiber.Ctx) error {
	x, e := h.r.ListUbicaciones(c.Context())
	if e != nil {
		return domain.NewInternalError(e)
	}
	return c.JSON(fiber.Map{"items": x})
}
func (h *InventarioHandler) CreateEquipo(c fiber.Ctx) error {
	var x struct {
		Codigo, Nombre, Tipo string
		UbicacionID          uuid.UUID `json:"ubicacion_id"`
		Fijo                 bool      `json:"fijo_de_aula"`
	}
	if e := c.Bind().Body(&x); e != nil || len(x.Codigo) < 2 || len(x.Codigo) > 64 || x.UbicacionID == uuid.Nil {
		return domain.NewBadRequestError("Equipo inválido", nil)
	}
	id, e := h.r.CreateEquipo(c.Context(), strings.ToUpper(x.Codigo), x.Nombre, x.Tipo, x.UbicacionID, x.Fijo)
	if e != nil {
		return domain.NewInternalError(e)
	}
	return c.Status(201).JSON(fiber.Map{"id": id})
}
func (h *InventarioHandler) Catalogo(c fiber.Ctx) error {
	l, _ := strconv.Atoi(c.Query("limit", "20"))
	if l < 1 || l > 100 {
		l = 20
	}
	p, _ := strconv.Atoi(c.Query("page", "1"))
	if p < 1 {
		p = 1
	}
	x, e := h.r.Catalogo(c.Context(), c.Query("tipo"), c.Query("estado"), c.Query("q"), l, (p-1)*l)
	if e != nil {
		return domain.NewInternalError(e)
	}
	return c.JSON(fiber.Map{"items": x, "page": p, "limit": l})
}
func (h *InventarioHandler) PorCodigo(c fiber.Ctx) error {
	x, e := h.r.ByCodigo(c.Context(), c.Params("codigo"))
	if e != nil {
		return domain.NewNotFoundError("Equipo no encontrado")
	}
	return c.JSON(x)
}
func (h *InventarioHandler) QR(c fiber.Ctx) error {
	id := c.Params("id")
	var cod string
	e := database.DB.Pool.QueryRow(c.Context(), `SELECT codigo FROM equipos WHERE id=$1`, id).Scan(&cod)
	if e != nil {
		return domain.NewNotFoundError("Equipo no encontrado")
	}
	png, e := qrcode.Encode(config.Env.App.FrontURL+"/e/"+cod, qrcode.Medium, 256)
	if e != nil {
		return domain.NewInternalError(e)
	}
	c.Type("png")
	return c.Send(png)
}
