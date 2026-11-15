package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"plataformaweb/backend/database"
	"plataformaweb/backend/domain"
	"plataformaweb/backend/repository"
	"plataformaweb/backend/service"
)

type RolHandler struct{ svc *service.AdminService }

func NewRolHandler() *RolHandler {
	var r *repository.AdminRepository
	if database.DB != nil {
		r = repository.NewAdminRepository(database.DB.Pool)
	}
	return &RolHandler{service.NewAdminService(r)}
}

type roleInput struct {
	Nombre   string      `json:"nombre"`
	Permisos []uuid.UUID `json:"permisos"`
}

func (h *RolHandler) Create(c fiber.Ctx) error {
	var x roleInput
	if e := c.Bind().Body(&x); e != nil {
		return domain.NewBadRequestError("Datos inválidos", nil)
	}
	id, e := h.svc.CreateRole(c.Context(), x.Nombre, x.Permisos)
	if e != nil {
		return e
	}
	return c.Status(201).JSON(fiber.Map{"id": id})
}
func (h *RolHandler) List(c fiber.Ctx) error {
	var r *repository.AdminRepository
	if database.DB != nil {
		r = repository.NewAdminRepository(database.DB.Pool)
	}
	if r == nil {
		return domain.NewInternalError(nil)
	}
	items, err := r.ListRoles(c.Context())
	if err != nil {
		return domain.NewInternalError(err)
	}
	return c.JSON(fiber.Map{"items": items})
}
func (h *RolHandler) Update(c fiber.Ctx) error {
	id, e := uuid.Parse(c.Params("id"))
	if e != nil {
		return domain.NewBadRequestError("ID inválido", nil)
	}
	var x roleInput
	if e = c.Bind().Body(&x); e != nil {
		return domain.NewBadRequestError("Datos inválidos", nil)
	}
	if e = h.svc.SetRole(c.Context(), id, x.Nombre, x.Permisos); e != nil {
		return e
	}
	return c.SendStatus(204)
}
