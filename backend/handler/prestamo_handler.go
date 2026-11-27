package handler

import (
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"plataformaweb/backend/domain"
	"plataformaweb/backend/middleware"
	"plataformaweb/backend/service"
)

// PrestamoHandler únicamente adapta HTTP al servicio de préstamos.
type PrestamoHandler struct{ service *service.PrestamoService }

func NewPrestamoHandler(service *service.PrestamoService) *PrestamoHandler {
	return &PrestamoHandler{service: service}
}

func currentUser(c fiber.Ctx) *domain.UsuarioAuth {
	return c.Locals(middleware.UserLocalKey).(*domain.UsuarioAuth)
}
func isAdministrativo(c fiber.Ctx) bool {
	for _, p := range currentUser(c).Permisos {
		if p == "ver_pendientes" {
			return true
		}
	}
	return false
}
func loanPagination(c fiber.Ctx) (int, int) {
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

func (h *PrestamoHandler) GetByID(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return domain.NewBadRequestError("ID inválido", nil)
	}
	x, err := h.service.Get(c.Context(), id, currentUser(c).ID, isAdministrativo(c))
	if err != nil {
		return err
	}
	return c.JSON(x)
}
func (h *PrestamoHandler) Mios(c fiber.Ctx) error {
	page, limit := loanPagination(c)
	x, err := h.service.ListOwn(c.Context(), currentUser(c).ID, limit, (page-1)*limit)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"items": x, "page": page, "limit": limit})
}
func (h *PrestamoHandler) List(c fiber.Ctx) error {
	page, limit := loanPagination(c)
	var profesor, equipo *uuid.UUID
	var err error
	if q := c.Query("profesor_id"); q != "" {
		x, e := uuid.Parse(q)
		if e != nil {
			return domain.NewBadRequestError("profesor_id inválido", nil)
		}
		profesor = &x
	}
	if q := c.Query("equipo_id"); q != "" {
		x, e := uuid.Parse(q)
		if e != nil {
			return domain.NewBadRequestError("equipo_id inválido", nil)
		}
		equipo = &x
	}
	x, err := h.service.List(c.Context(), c.Query("estado"), profesor, equipo, limit, (page-1)*limit)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"items": x, "page": page, "limit": limit})
}
func (h *PrestamoHandler) Historial(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return domain.NewBadRequestError("ID inválido", nil)
	}
	x, err := h.service.Historial(c.Context(), id, currentUser(c).ID, isAdministrativo(c))
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"items": x})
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
	id, err := h.service.Escanear(c.Context(), service.EscanearPrestamoInput{Codigo: input.Codigo, Fin: fin, ProfesorID: currentUser(c).ID})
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
	if err := h.service.CambiarUbicacion(c.Context(), id, input.UbicacionID, currentUser(c).ID); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *PrestamoHandler) Devolver(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return domain.NewBadRequestError("ID inválido", nil)
	}
	if err := h.service.SolicitarDevolucion(c.Context(), id, currentUser(c).ID); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *PrestamoHandler) Confirmar(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return domain.NewBadRequestError("ID inválido", nil)
	}
	if err := h.service.ConfirmarDevolucion(c.Context(), id, currentUser(c).ID); err != nil {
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
	if err := h.service.CierreForzado(c.Context(), id, currentUser(c).ID, strings.TrimSpace(input.Motivo)); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
