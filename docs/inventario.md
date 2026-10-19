# Inventario

| Ruta | Permiso |
|---|---|
| `GET /api/v1/ubicaciones`, `GET /api/v1/equipos`, `GET /api/v1/equipos/por-codigo/:codigo`, `GET /api/v1/equipos/:id/qr.png` | sesión |
| `POST /api/v1/ubicaciones`, `POST /api/v1/equipos` | `gestionar_equipos` + CSRF |
| `PATCH /api/v1/equipos/:id`, `PATCH /api/v1/equipos/:id/estado`, `POST /api/v1/kits` | `gestionar_equipos` + CSRF |

Crear ubicación: `{"nombre":"Aula 201","tipo":"aula"}`. Crear equipo: `{"codigo":"PROY-01","nombre":"Proyector Epson","tipo":"proyector","ubicacion_id":"uuid","fijo_de_aula":false}`. El catálogo acepta `tipo`, `estado`, `q`, `page` y `limit` (máximo 100).

El frontend muestra `items` del catálogo y, tras escanear el QR con la cámara, consulta `/api/v1/equipos/por-codigo/{codigo}`. El PNG siempre codifica `FRONT_URL/e/{codigo}`; nunca se acepta una URL del cliente.

El cambio a `mantenimiento`, `extraviado` o `baja` exige `nota`; no se permite modificar el estado de un equipo `en_uso`. Cada edición y cambio de estado deja un movimiento dentro de la misma transacción. Un kit recibe `nombre`, `ubicacion_id` y `componentes`; sus componentes no pueden ser fijos de aula y comparten ubicación con el kit.
