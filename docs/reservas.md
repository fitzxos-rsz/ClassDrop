# Reservas

`POST /api/v1/reservas` requiere `crear_reserva`; `GET /mias` requiere sesión; la lista global requiere `gestionar_usuarios`; cancelar exige ser propietario antes del inicio o administrativo.

Ejemplo: `{"recurso_id":"uuid","recurso_tipo":"equipo","inicio":"2026-10-20T10:00:00Z","fin":"2026-10-20T12:00:00Z","tipo":"clase","grupo":"3A"}`.

`RESERVATION_CONFLICT` devuelve 409. La exclusión de PostgreSQL es la autoridad contra dobles reservas concurrentes, más fiable que una validación solo en Go.
