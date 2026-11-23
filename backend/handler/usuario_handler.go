package handler

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"plataformaweb/backend/database"
	"plataformaweb/backend/domain"
	"plataformaweb/backend/middleware"
	"plataformaweb/backend/repository"
	"plataformaweb/backend/service"
	"strconv"
)

type UsuarioHandler struct {
	repo *repository.AdminRepository
	svc  *service.AdminService
}

func NewUsuarioHandler() *UsuarioHandler {
	var r *repository.AdminRepository
	if database.DB != nil {
		r = repository.NewAdminRepository(database.DB.Pool)
	}
	return &UsuarioHandler{r, service.NewAdminService(r)}
}

type userInput struct {
	Nombre   string      `json:"nombre"`
	Usuario  string      `json:"usuario"`
	Email    string      `json:"email"`
	Password string      `json:"password"`
	Roles    []uuid.UUID `json:"roles"`
}

func (h *UsuarioHandler) Create(c fiber.Ctx) error {
	var x userInput
	if e := c.Bind().Body(&x); e != nil {
		return domain.NewBadRequestError("Datos inválidos", nil)
	}
	if ok, err := h.repo.AssignableRoleIDs(c.Context(), x.Roles); err != nil {
		return domain.NewInternalError(err)
	} else if !ok {
		return domain.NewBadRequestError("Debe asignar únicamente el rol Docente o Secretaría", nil)
	}
	id, p, e := h.svc.CreateUser(c.Context(), x.Nombre, x.Usuario, x.Email, x.Password)
	if e != nil {
		return e
	}
	if e = h.svc.SetRoles(c.Context(), id, x.Roles); e != nil {
		return e
	}
	return c.Status(201).JSON(fiber.Map{"id": id, "password_temporal": p})
}
func (h *UsuarioHandler) List(c fiber.Ctx) error {
	p, _ := strconv.Atoi(c.Query("page", "1"))
	if p < 1 {
		p = 1
	}
	l, _ := strconv.Atoi(c.Query("limit", "20"))
	if l < 1 || l > 100 {
		l = 20
	}
	x, e := h.repo.ListUsers(c.Context(), c.Query("q"), l, (p-1)*l)
	if e != nil {
		return domain.NewInternalError(e)
	}
	return c.JSON(fiber.Map{"items": x, "page": p, "limit": l})
}
func (h *UsuarioHandler) Update(c fiber.Ctx) error {
	id, e := uuid.Parse(c.Params("id"))
	if e != nil {
		return domain.NewBadRequestError("ID inválido", nil)
	}
	var x userInput
	if e = c.Bind().Body(&x); e != nil {
		return domain.NewBadRequestError("Datos inválidos", nil)
	}
	if ok, err := h.repo.IsAssignableUser(c.Context(), id); err != nil {
		return domain.NewInternalError(err)
	} else if !ok {
		return domain.NewForbiddenError("Solo puede gestionar docentes y secretarías")
	}
	if e = h.repo.UpdateUser(c.Context(), id, x.Nombre, x.Usuario, x.Email); e != nil {
		if e = service.UserConflictError(e); e != nil {
			if _, ok := e.(*domain.AppError); ok {
				return e
			}
		}
		return domain.NewInternalError(e)
	}
	return c.SendStatus(204)
}
func (h *UsuarioHandler) Active(c fiber.Ctx) error {
	id, e := uuid.Parse(c.Params("id"))
	if e != nil {
		return domain.NewBadRequestError("ID inválido", nil)
	}
	var x struct {
		Activo bool `json:"activo"`
	}
	if e = c.Bind().Body(&x); e != nil {
		return domain.NewBadRequestError("Datos inválidos", nil)
	}
	if ok, err := h.repo.IsAssignableUser(c.Context(), id); err != nil {
		return domain.NewInternalError(err)
	} else if !ok {
		return domain.NewForbiddenError("Solo puede gestionar docentes y secretarías")
	}
	a := c.Locals(middleware.UserLocalKey).(*domain.UsuarioAuth)
	if e = h.svc.SetActive(c.Context(), a.ID, id, x.Activo); e != nil {
		return e
	}
	return c.SendStatus(204)
}
func (h *UsuarioHandler) Reset(c fiber.Ctx) error {
	id, e := uuid.Parse(c.Params("id"))
	if e != nil {
		return domain.NewBadRequestError("ID inválido", nil)
	}
	p, e := h.svc.Reset(c.Context(), id)
	if e != nil {
		return e
	}
	return c.JSON(fiber.Map{"password_temporal": p})
}
func (h *UsuarioHandler) Password(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return domain.NewBadRequestError("ID inválido", nil)
	}
	if ok, repoErr := h.repo.IsAssignableUser(c.Context(), id); repoErr != nil {
		return domain.NewInternalError(repoErr)
	} else if !ok {
		return domain.NewForbiddenError("Solo puede gestionar docentes y secretarías")
	}
	var input struct {
		Password string `json:"password"`
	}
	if err = c.Bind().Body(&input); err != nil {
		return domain.NewBadRequestError("Datos inválidos", nil)
	}
	if err = h.svc.SetPassword(c.Context(), id, input.Password); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
func (h *UsuarioHandler) Roles(c fiber.Ctx) error {
	id, e := uuid.Parse(c.Params("id"))
	if e != nil {
		return domain.NewBadRequestError("ID inválido", nil)
	}
	var x struct {
		Roles []uuid.UUID `json:"roles"`
	}
	if e = c.Bind().Body(&x); e != nil {
		return domain.NewBadRequestError("Datos inválidos", nil)
	}
	if ok, err := h.repo.AssignableRoleIDs(c.Context(), x.Roles); err != nil {
		return domain.NewInternalError(err)
	} else if !ok {
		return domain.NewBadRequestError("Debe asignar únicamente el rol Docente o Secretaría", nil)
	}
	if e = h.svc.SetRoles(c.Context(), id, x.Roles); e != nil {
		return e
	}
	return c.SendStatus(204)
}
