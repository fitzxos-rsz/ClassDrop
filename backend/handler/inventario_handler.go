package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	qrcode "github.com/skip2/go-qrcode"
	"plataformaweb/backend/config"
	"plataformaweb/backend/database"
	"plataformaweb/backend/domain"
	"plataformaweb/backend/middleware"
	"plataformaweb/backend/repository"
	"plataformaweb/backend/service"
	"strconv"
	"strings"
)

type InventarioHandler struct {
	r *repository.InventarioRepository
}

func (h *InventarioHandler) UpdateEquipo(c fiber.Ctx) error {
	id, e := uuid.Parse(c.Params("id"))
	if e != nil {
		return domain.NewBadRequestError("ID inválido", nil)
	}
	var x struct {
		Nombre, Tipo string
		UbicacionID  uuid.UUID `json:"ubicacion_id"`
	}
	if e = c.Bind().Body(&x); e != nil || x.Nombre == "" || x.UbicacionID == uuid.Nil {
		return domain.NewBadRequestError("Equipo inválido", nil)
	}
	a := c.Locals(middleware.UserLocalKey).(*domain.UsuarioAuth)
	e = database.WithTx(c.Context(), database.DB.Pool, func(tx pgx.Tx) error {
		var old string
		if e := tx.QueryRow(c.Context(), `SELECT estado::text FROM equipos WHERE id=$1 FOR UPDATE`, id).Scan(&old); e != nil {
			return e
		}
		if _, e := tx.Exec(c.Context(), `UPDATE equipos SET nombre=$2,tipo=$3,ubicacion_id=$4,ubicacion_origen_id=$4 WHERE id=$1`, id, x.Nombre, x.Tipo, x.UbicacionID); e != nil {
			return e
		}
		return service.RegistrarMovimiento(c.Context(), tx, service.MovimientoInput{EquipoID: id, UsuarioID: a.ID, Accion: domain.MovimientoEdicion, EstadoAnterior: old, EstadoNuevo: old, Nota: "Edición de inventario"})
	})
	if e != nil {
		return domain.NewInternalError(e)
	}
	return c.SendStatus(204)
}
func (h *InventarioHandler) CambiarEstado(c fiber.Ctx) error {
	id, e := uuid.Parse(c.Params("id"))
	if e != nil {
		return domain.NewBadRequestError("ID inválido", nil)
	}
	var x struct{ Estado, Nota string }
	if e = c.Bind().Body(&x); e != nil {
		return domain.NewBadRequestError("Datos inválidos", nil)
	}
	allowed := map[string]bool{"mantenimiento": true, "extraviado": true, "baja": true, "disponible": true}
	if !allowed[x.Estado] || ((x.Estado == "mantenimiento" || x.Estado == "extraviado" || x.Estado == "baja") && strings.TrimSpace(x.Nota) == "") {
		return domain.NewBadRequestError("Estado o nota inválidos", nil)
	}
	a := c.Locals(middleware.UserLocalKey).(*domain.UsuarioAuth)
	e = database.WithTx(c.Context(), database.DB.Pool, func(tx pgx.Tx) error {
		var old string
		if e := tx.QueryRow(c.Context(), `SELECT estado::text FROM equipos WHERE id=$1 FOR UPDATE`, id).Scan(&old); e != nil {
			return e
		}
		if old == "en_uso" && x.Estado != old {
			return domain.NewBadRequestError("No se puede cambiar un equipo en uso sin cerrar el préstamo", nil)
		}
		if _, e := tx.Exec(c.Context(), `UPDATE equipos SET estado=$2::equipment_state WHERE id=$1`, id, x.Estado); e != nil {
			return e
		}
		return service.RegistrarMovimiento(c.Context(), tx, service.MovimientoInput{EquipoID: id, UsuarioID: a.ID, Accion: domain.MovimientoCambioEstado, EstadoAnterior: old, EstadoNuevo: x.Estado, Nota: x.Nota})
	})
	if e != nil {
		return e
	}
	return c.SendStatus(204)
}
func (h *InventarioHandler) CreateKit(c fiber.Ctx) error {
	var x struct {
		Nombre      string
		Componentes []uuid.UUID `json:"componentes"`
		UbicacionID uuid.UUID   `json:"ubicacion_id"`
	}
	if e := c.Bind().Body(&x); e != nil || x.Nombre == "" || len(x.Componentes) == 0 || x.UbicacionID == uuid.Nil {
		return domain.NewBadRequestError("Kit inválido", nil)
	}
	e := database.WithTx(c.Context(), database.DB.Pool, func(tx pgx.Tx) error {
		var kit uuid.UUID
		if e := tx.QueryRow(c.Context(), `INSERT INTO kits(nombre,ubicacion_id,ubicacion_origen_id)VALUES($1,$2,$2) RETURNING id`, x.Nombre, x.UbicacionID).Scan(&kit); e != nil {
			return e
		}
		for _, id := range x.Componentes {
			if _, e := tx.Exec(c.Context(), `UPDATE equipos SET kit_id=$2,ubicacion_id=$3,ubicacion_origen_id=$3 WHERE id=$1 AND fijo_de_aula=false`, id, kit, x.UbicacionID); e != nil {
				return e
			}
		}
		c.Locals("kit_id", kit)
		return nil
	})
	if e != nil {
		return domain.NewInternalError(e)
	}
	return c.Status(201).JSON(fiber.Map{"id": c.Locals("kit_id")})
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
	incluirResponsable := false
	for _, permiso := range c.Locals(middleware.UserLocalKey).(*domain.UsuarioAuth).Permisos {
		if permiso == "ver_pendientes" {
			incluirResponsable = true
			break
		}
	}
	x, e := h.r.Catalogo(c.Context(), c.Query("tipo"), c.Query("estado"), c.Query("q"), l, (p-1)*l)
	if e != nil {
		return domain.NewInternalError(e)
	}
	if !incluirResponsable {
		for i := range x {
			x[i].Responsable = ""
		}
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
