# Usuarios y roles

Todas las rutas requieren sesión, `X-CSRF-Token` cuando cambian datos y el permiso `gestionar_usuarios`.

| Ruta | Acción |
|---|---|
| `POST /api/v1/usuarios` | crea cuenta y devuelve contraseña temporal una única vez |
| `GET /api/v1/usuarios?page=1&limit=20&q=` | lista y busca |
| `PATCH /api/v1/usuarios/:id` | edita nombre/correo |
| `PATCH /api/v1/usuarios/:id/activo` | activa o desactiva |
| `POST /api/v1/usuarios/:id/restablecer-password` | restablece contraseña temporal |
| `PUT /api/v1/usuarios/:id/roles` | sustituye roles |
| `POST /api/v1/roles`, `PUT /api/v1/roles/:id` | crea o edita rol y permisos |

Ejemplo: `{"nombre":"Profesora Ana","email":"ana@uni.mx","roles":["uuid-del-rol"]}`. Los errores usan `BAD_REQUEST` (400), `UNAUTHORIZED` (401), `FORBIDDEN` (403) e `INTERNAL_ERROR` (500). Se rechaza desactivarse a sí mismo y dejar sin administrador activo.

Fuera de este bloque: carga CSV, borrado físico, auditoría de cambios administrativos, administración de permisos individuales y notificaciones de entrega de contraseña.
