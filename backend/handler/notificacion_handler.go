package handler

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/sse"
	"plataformaweb/backend/service"
)

// NotificacionHandler expone avisos SSE exclusivos para Secretaría. La ruta
// aplica Validate y ver_pendientes antes de abrir el flujo.
type NotificacionHandler struct {
	service *service.NotificadorSecretaria
}

func NewNotificacionHandler(s *service.NotificadorSecretaria) *NotificacionHandler {
	return &NotificacionHandler{service: s}
}

func (h *NotificacionHandler) Secretaria(c fiber.Ctx) error {
	if h.service == nil {
		return fiber.NewError(fiber.StatusServiceUnavailable, "Notificaciones no disponibles")
	}
	return sse.New(sse.Config{
		Retry:             5 * time.Second,
		HeartbeatInterval: 15 * time.Second,
		Handler: func(_ fiber.Ctx, stream *sse.Stream) error {
			eventos, cerrar, err := h.service.Suscribir(stream.Context())
			if err != nil {
				return err
			}
			defer cerrar()
			if err := stream.Event(sse.Event{Name: "ready", Data: fiber.Map{"canal": "secretaria"}}); err != nil {
				return err
			}

			// Forzar una nueva autenticación de la conexión periódicamente.
			revalidar := time.NewTimer(5 * time.Minute)
			defer revalidar.Stop()
			for {
				select {
				case <-stream.Done():
					return nil
				case <-revalidar.C:
					return nil
				case evento, ok := <-eventos:
					if !ok {
						return nil
					}
					if err := stream.Event(sse.Event{Name: "actualizacion", Data: evento}); err != nil {
						return err
					}
				}
			}
		},
	})(c)
}
