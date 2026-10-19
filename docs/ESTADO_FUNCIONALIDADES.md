# Estado de funcionalidades

Estado asignado únicamente por evidencia en código, rutas, migraciones y pruebas presentes.

| Funcionalidad | Descripción | Archivo(s) | Estado | Observaciones |
| --- | --- | --- | --- | --- |
| Arranque y configuración | Carga `.env`, crea Fiber, pool PostgreSQL y store de sesión Redis. | `cmd/main.go`, `config/config.go`, `database/*` | Terminado | `InitLogger` existe pero no se invoca desde el arranque. |
| Healthcheck | Comprueba PostgreSQL y Redis. | `handler/health_handler.go`, router | Terminado | Prueba unitaria presente. |
| Sesiones y autenticación | Login Argon2id, cookie, rotación de sesión, logout, `/me`, cambio de contraseña. | `auth_handler.go`, `auth_service.go`, `validate.go` | Terminado | Cambio de contraseña no renueva token CSRF. |
| CSRF y límites | Token en sesión y header; límite global y de login por IP. | `middleware/csrf.go`, `ratelimit.go`, router | Terminado | El límite global usa la configuración Fiber por defecto; su estrategia de almacenamiento no se especifica en código. |
| Autorización RBAC | Roles y permisos efectivos en `Locals`. | `usuario_repo.go`, `validate.go`, `permission.go` | Terminado | Deniega cuando falta permiso. |
| Usuarios | Alta con temporal, lista, edición, activar/desactivar, reset y roles. | `usuario_handler.go`, `admin_*` | En proceso | No hay endpoint GET individual; asignación de roles no verifica facultad de delegar cada rol; errores de BD se generalizan como 500. |
| Roles | Crear y editar roles con permisos. | `rol_handler.go`, `admin_*` | En proceso | No hay listado de roles ni permisos. |
| Protección del último admin | Trigger y validación impiden auto-desactivación y dejar sin administrativo activo. | migración 004, `admin_service.go` | Terminado | Cobertura unitaria solo para auto-desactivación; trigger cubre la otra regla en BD. |
| Ubicaciones | Alta y listado. | `inventario_handler.go`, `inventario_repo.go` | En proceso | No existen update/delete ni validación de `tipo` contra catálogo. |
| Equipos | Alta, catálogo, búsqueda por código, QR, edición y cambio de estado. | `inventario_handler.go`, `inventario_repo.go` | En proceso | No existen GET por UUID ni baja lógica dedicada. El catálogo fuerza `fijo_de_aula=false` en la consulta, por lo que la bandera no representa la BD. |
| Kits | Crear y sincronizar estado/ubicación con componentes. | `inventario_handler.go`, migración 006 | En proceso | No hay lectura, edición ni baja de kits; el alta no registra movimientos. |
| Historial | Registrar movimiento en transacción, listar y trigger inmutable. | `movimiento_service.go`, `historial_handler.go`, migración 005 | En proceso | Préstamo/devolución/cierre no registran todos los movimientos; no hay prueba de trigger/rollback en Go. |
| Reservas | Crear, traslape 409, propias/todas, cancelar y disponibilidad. | `reserva_handler.go`, migración 002 | En proceso | Duración máxima está codificada a 12h, no configurable; listados no implementan filtros/paginación; cancelación no registra movimiento. |
| Préstamos | Escaneo, idempotencia para mismo profesor, ubicación, devolución, confirmación y cierre forzado. | `prestamo_handler.go`, migración 001 | En proceso | `fin` validado al escanear no se persiste si no hay reserva; no se aplica tolerancia previa; transiciones no llaman `domain.ValidarTransicion`; no se registran movimientos de devolución/cierre. |
| Kits durante préstamo | Propaga estado/ubicación a kit y componentes. | `prestamo_handler.go`, migración 006 | En proceso | No hay bloqueo ordenado de componentes ni reintento explícito ante deadlock. |
| Pendientes/vencidos | Vista configurable por gracia y endpoints de lista/resumen. | migración 008, `pendiente_handler.go` | En proceso | Vista solo incluye préstamos `activo`; el orden está fijo y no hay filtros. |
| Integración | Compose aislado, migraciones, seed y flujo HTTP. | `docker-compose.integration.yml`, `scripts/integration-http.sh`, `integration_test.go` | Terminado | Cubre varios flujos, no todas las reglas de dominio. |
| Migraciones y datos | Ocho migraciones Goose, índices, vistas y triggers. | `database/migrations/*.sql` | Terminado | La separación real de usuario DB de migración y app está pendiente. |
| sqlc | Consultas y código generado. | `sqlc.yaml`, `database/queries`, `database/sqlc` | Pendiente | Directorios sin consultas ni código generado; repositorios usan SQL directo. |
| Producción y respaldo | Imagen no root, healthcheck, secretos, Compose y dump. | `Dockerfile`, `docker-compose.prod.yml`, `backup-postgres.sh` | En proceso | Compose usa una sola credencial para migraciones y API; Redis no configura contraseña en el Compose de producción. |
| Frontend | Interfaz Vue/Vuetify. | `frontend/` | Pendiente | Fuera de alcance de esta documentación y sin implementación analizada. |

## Resumen

| Estado | Cantidad |
| --- | ---: |
| Terminado | 8 |
| En proceso | 11 |
| Pendiente | 2 |
| Con errores/necesita revisión | 0 |

Los elementos marcados **En proceso** no son necesariamente fallas de compilación; representan alcance solicitado por el contexto que no aparece completo en la implementación actual.
