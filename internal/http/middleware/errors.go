package middleware

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"plataformaweb/internal/domain"
)

// GlobalErrorHandler maneja de manera uniforme los errores en toda la aplicación
func GlobalErrorHandler(c fiber.Ctx, err error) error {
	reqID := c.Get(fiber.HeaderXRequestID)

	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		if appErr.Internal != nil {
			slog.Error("error interno de dominio",
				slog.String("request_id", reqID),
				slog.String("code", appErr.Code),
				slog.String("error", appErr.Internal.Error()),
			)
		}

		response := fiber.Map{
			"code":    appErr.Code,
			"message": appErr.Message,
		}
		if appErr.Details != nil {
			response["details"] = appErr.Details
		}

		return c.Status(appErr.HTTPStatus).JSON(response)
	}

	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		code := "HTTP_ERROR"
		msg := fiberErr.Message

		switch fiberErr.Code {
		case http.StatusNotFound:
			code = "NOT_FOUND"
			msg = "Recurso no encontrado"
		case http.StatusMethodNotAllowed:
			code = "METHOD_NOT_ALLOWED"
			msg = "Método no permitido"
		case http.StatusRequestEntityTooLarge:
			code = "PAYLOAD_TOO_LARGE"
			msg = "El tamaño de la petición excede el límite permitido"
		case http.StatusTooManyRequests:
			code = "TOO_MANY_REQUESTS"
			msg = "Demasiadas peticiones. Por favor intente más tarde"
		}

		if fiberErr.Code >= 500 {
			slog.Error("error de servidor fiber",
				slog.String("request_id", reqID),
				slog.Int("status", fiberErr.Code),
				slog.String("error", fiberErr.Message),
			)
			msg = "Ha ocurrido un error interno del servidor"
			code = "INTERNAL_ERROR"
		}

		return c.Status(fiberErr.Code).JSON(fiber.Map{
			"code":    code,
			"message": msg,
		})
	}

	// Cualquier otro error no controlado (falla segura / fail-closed)
	slog.Error("error inesperado no controlado",
		slog.String("request_id", reqID),
		slog.String("error", err.Error()),
	)

	return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
		"code":    "INTERNAL_ERROR",
		"message": "Ha ocurrido un error interno del servidor",
	})
}
