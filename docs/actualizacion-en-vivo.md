# Actualización operativa en vivo

Las pantallas de control de Secretaría combinan dos mecanismos:

- **Polling inteligente:** consulta el inventario y los pendientes cada 20 segundos únicamente cuando la pestaña está visible. Al volver a ella, actualiza de inmediato.
- **SSE:** `GET /api/v1/notificaciones/secretaria` envía un aviso inmediato después de iniciar un préstamo, actualizar su ubicación, solicitar o confirmar una devolución y realizar un cierre forzado.

Los eventos SSE no contienen nombres, identificadores ni detalles de préstamos. Indican solamente que hubo un cambio; la interfaz vuelve a consultar los endpoints REST, donde se aplican los permisos y las reglas de propiedad habituales. Redis Pub/Sub propaga los avisos entre instancias de la API, pero no es fuente de datos ni altera una transacción ya confirmada.

El canal requiere sesión válida y el permiso `ver_pendientes`; se renueva cada cinco minutos para volver a validar la sesión. Nginx no almacena ni bufferiza el flujo y el servidor emite heartbeats cada 15 segundos. En producción debe operar detrás de HTTPS, con la cookie `Secure` activa.
