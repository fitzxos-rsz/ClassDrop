package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

const staffEventsChannel = "classdrop:staff-events"

// EventoSecretaria no contiene datos del préstamo: el cliente vuelve a leer la
// API, donde se verifica el permiso y la propiedad de cada recurso.
type EventoSecretaria struct {
	Tipo      string    `json:"tipo"`
	OcurrioEn time.Time `json:"ocurrio_en"`
}

// NotificadorSecretaria publica cambios no críticos para actualizar las vistas
// operativas. Redis Pub/Sub permite que funcione también al escalar la API.
type NotificadorSecretaria struct{ client redis.UniversalClient }

func NewNotificadorSecretaria(client redis.UniversalClient) *NotificadorSecretaria {
	if client == nil {
		return nil
	}
	return &NotificadorSecretaria{client: client}
}

func (n *NotificadorSecretaria) Publicar(tipo string) {
	if n == nil || n.client == nil {
		return
	}
	payload, err := json.Marshal(EventoSecretaria{Tipo: tipo, OcurrioEn: time.Now().UTC()})
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := n.client.Publish(ctx, staffEventsChannel, payload).Err(); err != nil {
		// Un error de notificación nunca revierte una operación ya confirmada.
		slog.Warn("staff_notification_publish_failed", slog.String("event", tipo), slog.String("error", err.Error()))
	}
}

// Suscribir entrega avisos efímeros. Una reconexión SSE no necesita replay:
// el navegador siempre vuelve a consultar el estado actual por REST.
func (n *NotificadorSecretaria) Suscribir(ctx context.Context) (<-chan EventoSecretaria, func(), error) {
	if n == nil || n.client == nil {
		return nil, nil, fmt.Errorf("notificaciones no configuradas")
	}
	pubsub := n.client.Subscribe(ctx, staffEventsChannel)
	if _, err := pubsub.Receive(ctx); err != nil {
		_ = pubsub.Close()
		return nil, nil, err
	}
	salida := make(chan EventoSecretaria, 8)
	detener := make(chan struct{})
	mensajes := pubsub.Channel(redis.WithChannelSize(16))
	go func() {
		defer close(salida)
		defer func() { _ = pubsub.Close() }()
		for {
			select {
			case <-ctx.Done():
				return
			case <-detener:
				return
			case mensaje, ok := <-mensajes:
				if !ok {
					return
				}
				var evento EventoSecretaria
				if json.Unmarshal([]byte(mensaje.Payload), &evento) != nil || evento.Tipo == "" {
					continue
				}
				select {
				case salida <- evento:
				default:
					// El siguiente evento o el polling recuperará el estado real.
				}
			}
		}
	}()
	return salida, func() { close(detener) }, nil
}
