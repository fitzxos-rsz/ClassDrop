# Documentación del código backend

## Índice

1. [Visión general](#visión-general)
2. [Ejecución](#ejecución)
3. [Arranque, configuración y datos](#arranque-configuración-y-datos)
4. [Dominio y errores](#dominio-y-errores)
5. [Servicios y repositorios](#servicios-y-repositorios)
6. [Middlewares](#middlewares)
7. [HTTP: handlers y endpoints](#http-handlers-y-endpoints)
8. [Base de datos](#base-de-datos)
9. [Dependencias entre paquetes](#dependencias-entre-paquetes)

## Visión general

API REST bajo `/api/v1` para gestionar usuarios, roles, inventario, reservas, préstamos, historial y pendientes. El código existente usa Go 1.26, Fiber v3, pgxpool/PostgreSQL, Goose y Redis como almacenamiento de sesiones Fiber. La API devuelve errores con la forma `{code, message, details?}`.

No se documenta frontend: no forma parte de este inventario.

| Capa | Paquetes/archivos | Responsabilidad observada |
| --- | --- | --- |
| Arranque | `backend/cmd`, `config`, `router` | Carga variables, abre PostgreSQL/Redis, crea Fiber y registra rutas. |
| HTTP | `handler`, `middleware` | Parseo JSON, autorización, CSRF, respuestas y errores. |
| Negocio | `domain`, `service` | Estados de equipo, contraseñas, usuarios/roles y movimientos. |
| Datos | `database`, `repository`, migraciones | Pool pgx, transacciones, consultas parametrizadas y esquema PostgreSQL. |

## Ejecución

1. Copiar `.env.example` como `.env` y revisar variables.
2. Desarrollo con contenedores: `docker compose up -d --build`.
3. Salud: `curl http://localhost:8080/api/v1/health`.
4. Verificaciones: `go vet ./...`, `go test ./...`, `make integration-up` y `make integration-http`.
5. Migraciones manuales o de producción: `go run ./backend/cmd/migrate` con variables de conexión válidas. El Compose de producción tiene un servicio `migrate` previo a `app`.

## Arranque, configuración y datos

### `backend/cmd/main.go` — paquete `main`

- `func main()` carga `config.Env`, llama `database.ConnectDB`, crea `redisstorage.Config` y `session.NewStore`, inicializa middleware y registra middlewares globales antes de `router.SetupRoutes`.
- Configura sesiones con cookie `HttpOnly`, `SameSite=Lax`, `Secure` configurable, `IdleTimeout` y `AbsoluteTimeout`.
- Registra, en este orden, seguridad CSP, CORS, request ID, logger, compresión, ETag y límite global. El fallback devuelve JSON 404 para rutas `/api/*` no registradas.

### `backend/cmd/migrate/main.go` — paquete `main`

- `func main()` abre PostgreSQL mediante `goose.OpenDBWithDriver`, y ejecuta `goose.UpContext(context.Background(), db, "backend/database/migrations")`.

### `backend/cmd/seed-integration/main.go` — paquete `main`

- `func main()` inserta tres cuentas únicamente para Compose de integración: dos profesores y un administrativo, con Argon2id y roles existentes. No es un seeder de producción.

### `backend/config`

**`config.go`**

- `var Env *Config`: configuración global cargada.
- `type Config struct { App AppConfig; DB DBConfig; Redis RedisConfig; Port string }`.
- `type AppConfig struct { Env, Port, RawPort, Name string; ReadTimeout, WriteTimeout time.Duration; BodyLimit, RateLimitMax, LoginRateLimitMax, MaxActiveReservations, VencimientoGraciaMin int; CORSOrigin string; RateLimitExpiration, SessionIdleTimeout, SessionAbsoluteTimeout, LoginRateLimitWindow time.Duration; SessionCookieSecure bool; Timezone, FrontURL string }`.
- `type DBConfig struct { Host, Port, User, Password, Name, SSLMode string; MaxConns, MinConns int32; MaxConnLifetime, MaxConnIdleTime time.Duration }`.
- `type RedisConfig struct { Host string; Port int; Password string; DB int }`.
- `func (c *Config) IsProduction() bool`.
- `func (d *DBConfig) DSN() string`.
- `func (r *RedisConfig) Addr() string`.
- `func LoadConfig() (*Config, error)`: aplica `.env`, valores por defecto y `Validate`.
- `func (c *Config) Validate() error`: valida entorno, puertos, dependencias de sesión y gracia de vencimiento.
- Funciones internas: `getPoolSize(string, int) int32`, `getEnv(string, string) string`, `getEnvInt(string, int) int`, `getEnvDuration(string, time.Duration) time.Duration`, `getEnvBool(string, bool) bool`.

**`logger.go`**

- `func InitLogger(env string) *slog.Logger`: texto con nivel debug en desarrollo; JSON informativo en otros entornos. **Por confirmar/revisión:** `main.go` no invoca esta función.

### `backend/database`

**`database.go`**

- `var DB *Postgres`; `type Postgres struct { Pool *pgxpool.Pool }`.
- `func ConnectDB() *Postgres`: carga configuración si falta, crea el pool y lo guarda en `DB`; termina el proceso ante error.
- `func NewPostgres(ctx context.Context, cfg *config.DBConfig) (*Postgres, error)`: configura pool y `AfterConnect` con `app.vencimiento_gracia_min`.
- `func (p *Postgres) Ping(ctx context.Context) error` y `func (p *Postgres) Close()`.

**`redis.go`**

- `type Pinger interface { Ping(context.Context) error }`; `var Redis Pinger`.
- `type RedisClient struct { RDB *redis.Client }`.
- `func NewRedisClient(ctx context.Context, cfg *config.RedisConfig) (*RedisClient, error)`.
- `func (c *RedisClient) Ping(ctx context.Context) error`; `func (c *RedisClient) Close() error`.
- `type StoragePinger struct { GetClient func() redis.UniversalClient }`; `func (s *StoragePinger) Ping(ctx context.Context) error` adapta Fiber storage al healthcheck.

**`tx.go`**

- `func WithTx(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error`: transacción `READ COMMITTED`; revierte ante error y confirma al éxito.

## Dominio y errores

### `backend/domain`

**`equipo.go`**

- `type EstadoEquipo string` con: `disponible`, `en_uso`, `pendiente_confirmacion`, `mantenimiento`, `extraviado`, `baja`.
- `func TransicionValida(a, b EstadoEquipo) bool` implementa el mapa de transición: disponible→en uso/mantenimiento/extraviado/baja; en uso→pendiente de confirmación; pendiente→disponible; mantenimiento→disponible; extraviado→disponible/baja. La misma transición se acepta.
- `func ValidarTransicion(a, b EstadoEquipo) error`.

**`usuario.go`**

- `type UsuarioAuth struct { ID uuid.UUID; Nombre, Email, PasswordHash string; PasswordTemporal, Activo bool; SessionVersion int64; Roles, Permisos []string }`. El hash y versión no se serializan.

**`movimiento.go`**

- Catálogo de acciones: `alta`, `edicion`, `reserva_creada`, `reserva_cancelada`, `prestamo_iniciado`, `ubicacion_actualizada`, `devolucion_marcada`, `devolucion_confirmada`, `cierre_forzado`, `cambio_estado`.

**`errors.go`**

- `type AppError struct { HTTPStatus int; Code, Message string; Details any; Internal error }`.
- `func (e *AppError) Error() string`.
- `func NewBadRequestError(message string, details any) *AppError`.
- `func NewNotFoundError(message string) *AppError`.
- `func NewUnauthorizedError(message string) *AppError`.
- `func NewForbiddenError(message string) *AppError`.
- `func NewInternalError(internalErr error) *AppError`.
- `func NewServiceUnavailableError(message string, internalErr error) *AppError`.

## Servicios y repositorios

### `backend/service`

**`auth_service.go`**

- `type AuthRepository interface { FindAuthByEmail(context.Context, string) (*domain.UsuarioAuth, error); FindAuthByID(context.Context, uuid.UUID) (*domain.UsuarioAuth, error); UpdatePassword(context.Context, uuid.UUID, string) error }`.
- `type AuthService struct { users AuthRepository }`.
- `func NewAuthService(users AuthRepository) *AuthService`.
- `func (s *AuthService) Login(ctx context.Context, email, password string) (*domain.UsuarioAuth, error)`: ejecuta comparación Argon2id de relleno si el correo no existe y devuelve error genérico.
- `func (s *AuthService) Current(ctx context.Context, id uuid.UUID) (*domain.UsuarioAuth, error)`.
- `func (s *AuthService) ChangePassword(ctx context.Context, id uuid.UUID, password string) error`: exige 12–128 caracteres y rechaza una lista corta de contraseñas comunes.
- `func HashPassword(password string) (string, error)`: Argon2id (64 MiB, 3 iteraciones, paralelismo 2, 32 bytes).
- Internas: `validatePassword(string) error`, `verifyPassword(string, string) bool`.

**`admin_service.go`**

- `type AdminRepository interface { CreateUser(context.Context, string, string, string) (uuid.UUID, error); SetUserActive(context.Context, uuid.UUID, bool) error; SetPasswordTemporary(context.Context, uuid.UUID, string) error; SetUserRoles(context.Context, uuid.UUID, []uuid.UUID) error; CreateRole(context.Context, string, []uuid.UUID) (uuid.UUID, error); SetRole(context.Context, uuid.UUID, string, []uuid.UUID) error }`.
- `type AdminService struct { repo AdminRepository }`; `func NewAdminService(r AdminRepository) *AdminService`.
- `func (s *AdminService) CreateUser(ctx context.Context, n, e string) (uuid.UUID, string, error)` genera contraseña temporal.
- `func (s *AdminService) SetActive(ctx context.Context, actor, target uuid.UUID, active bool) error` impide auto-desactivación.
- `func (s *AdminService) Reset(ctx context.Context, id uuid.UUID) (string, error)`.
- `func (s *AdminService) SetRoles(ctx context.Context, id uuid.UUID, roles []uuid.UUID) error`.
- `func (s *AdminService) CreateRole(ctx context.Context, name string, perms []uuid.UUID) (uuid.UUID, error)`.
- `func (s *AdminService) SetRole(ctx context.Context, id uuid.UUID, name string, perms []uuid.UUID) error`.
- Interna: `temporaryPassword() (string, error)`.

**`movimiento_service.go`**

- `type MovimientoInput struct { EquipoID, UsuarioID uuid.UUID; Accion, EstadoAnterior, EstadoNuevo, Nota string; UbicacionAnteriorID, UbicacionNuevaID *uuid.UUID }`.
- `func RegistrarMovimiento(ctx context.Context, tx pgx.Tx, m MovimientoInput) error`: inserta el historial con la transacción recibida.

### `backend/repository`

No hay consultas sqlc generadas: `backend/database/queries/` y `backend/database/sqlc/` solo contienen `.gitkeep`. Los siguientes repositorios emiten SQL parametrizado con pgx.

**`usuario_repo.go`**

- `type UsuarioRepository struct { pool *pgxpool.Pool }`; `func NewUsuarioRepository(pool *pgxpool.Pool) *UsuarioRepository`.
- `func (r *UsuarioRepository) FindAuthByEmail(ctx context.Context, email string) (*domain.UsuarioAuth, error)`.
- `func (r *UsuarioRepository) FindAuthByID(ctx context.Context, id uuid.UUID) (*domain.UsuarioAuth, error)`.
- `func (r *UsuarioRepository) UpdatePassword(ctx context.Context, id uuid.UUID, hash string) error`.
- Interna `find(context.Context, string, any) (*domain.UsuarioAuth, error)` agrega roles y permisos efectivos.

**`admin_repo.go`**

- `type AdminRepository struct { pool *pgxpool.Pool }`; `func NewAdminRepository(p *pgxpool.Pool) *AdminRepository`.
- `func (r *AdminRepository) CreateUser(c context.Context, n, e, h string) (uuid.UUID, error)`.
- `func (r *AdminRepository) SetUserActive(c context.Context, id uuid.UUID, a bool) error`.
- `func (r *AdminRepository) SetPasswordTemporary(c context.Context, id uuid.UUID, h string) error`.
- `func (r *AdminRepository) SetUserRoles(c context.Context, id uuid.UUID, roles []uuid.UUID) error`.
- `func (r *AdminRepository) CreateRole(c context.Context, n string, p []uuid.UUID) (uuid.UUID, error)`.
- `func (r *AdminRepository) SetRole(c context.Context, id uuid.UUID, n string, p []uuid.UUID) error`.
- `func (r *AdminRepository) String() string`.
- `type UserRow struct { ID uuid.UUID; Nombre, Email string; Activo, PasswordTemporal bool }`.
- `func (r *AdminRepository) ListUsers(c context.Context, q string, limit, offset int) ([]UserRow, error)`; `func (r *AdminRepository) UpdateUser(c context.Context, id uuid.UUID, n, e string) error`.

**`inventario_repo.go`**

- `type InventarioRepository struct { pool *pgxpool.Pool }`; `func NewInventarioRepository(p *pgxpool.Pool) *InventarioRepository`.
- `type Ubicacion struct { ID uuid.UUID; Nombre, Tipo string }`.
- `func (r *InventarioRepository) CreateUbicacion(c context.Context, n, t string) (uuid.UUID, error)`; `func (r *InventarioRepository) ListUbicaciones(c context.Context) ([]Ubicacion, error)`.
- `type Equipo struct { ID uuid.UUID; Codigo, Nombre, Tipo, Estado, Ubicacion string; Fijo bool }`.
- `func (r *InventarioRepository) CreateEquipo(c context.Context, cod, n, t string, u uuid.UUID, f bool) (uuid.UUID, error)`.
- `func (r *InventarioRepository) Catalogo(c context.Context, t, estado, texto string, l, o int) ([]Equipo, error)`.
- `func (r *InventarioRepository) ByCodigo(c context.Context, cod string) (*Equipo, error)`.

**`movimiento_repo.go`**

- `type MovimientoRow struct { ID uuid.UUID; Accion string; EstadoAnterior, EstadoNuevo, Nota *string; CreadoEn time.Time }`.
- `type MovimientoRepository struct { pool *pgxpool.Pool }`; `func NewMovimientoRepository(p *pgxpool.Pool) *MovimientoRepository`.
- `func (r *MovimientoRepository) List(c context.Context, e uuid.UUID, a string, from, to *time.Time, l, o int) ([]MovimientoRow, error)`.

## Middlewares

| Archivo | Funciones y comportamiento |
| --- | --- |
| `session.go` | `InitSessionStore(store *session.Store)` guarda el store global; `GetSessionStore() *session.Store` lo devuelve. |
| `validate.go` | `const UserLocalKey = "auth_user"`; `InitAuthService(s *service.AuthService)`; `Validate(c fiber.Ctx) error` carga sesión, usuario, estado y `SessionVersion` en `Locals`; `SessionFor(c fiber.Ctx) (*session.Session, error)`. |
| `csrf.go` | `CSRF(c fiber.Ctx) error` compara en tiempo constante `X-CSRF-Token` contra la sesión. |
| `permission.go` | `RequirePermission(name string) fiber.Handler` exige el permiso efectivo en el usuario local. |
| `ratelimit.go` | `RateLimit(cfg *config.Config) fiber.Handler` crea el límite global Fiber. |
| `security.go` | `DevSecurity() fiber.Handler`, `ProductionSecurity() fiber.Handler` y `Security(appEnv string) fiber.Handler`: Helmet/CSP según entorno. |
| `logger.go` | `RequestLogger() fiber.Handler`: registra request ID, método, ruta, IP, estado y latencia. |
| `errors.go` | `GlobalErrorHandler(c fiber.Ctx, err error) error`: normaliza `AppError`, `fiber.Error` y errores inesperados. |

## HTTP: handlers y endpoints

Todos los endpoints heredan los middlewares globales indicados en el arranque. `V` equivale a `Validate`; `P(x)` a `RequirePermission(x)`; `C` a `CSRF`.

| Método y ruta | Middlewares de ruta | Handler | Request / respuesta observada | Errores relevantes |
| --- | --- | --- | --- | --- |
| `GET /api/v1/health` | público | `HealthHandler.Check` | `{status,timestamp,services}` | 503 si DB/Redis no responde. |
| `POST /auth/login` | límite por IP | `AuthHandler.Login` | `{email,password}` → `{usuario,csrf_token,requiere_cambio_password}` y cookie | 400, 401, 429, 500. |
| `POST /auth/logout` | C | `AuthHandler.Logout` | sin cuerpo → 204 | token CSRF inválido: 403. |
| `GET /auth/me` | V | `AuthHandler.Me` | → `{usuario:{id,nombre,email,roles,permisos,password_temporal}}` | 401. |
| `POST /auth/cambiar-password` | V,C | `AuthHandler.ChangePassword` | `{password}` → 204 | 400/401. |
| `POST /usuarios/` | V,P(gestionar_usuarios),C | `UsuarioHandler.Create` | `{nombre,email,roles?}` → `{id,password_temporal}` | 400/403; duplicado queda como 500 genérico. |
| `GET /usuarios/` | V,P(gestionar_usuarios) | `UsuarioHandler.List` | `page,limit,q` → `{items,page,limit}` | 401/403/500. |
| `PATCH /usuarios/:id` | V,P(gestionar_usuarios),C | `UsuarioHandler.Update` | `{nombre,email,roles?}` → 204 | 400/403/500. |
| `PATCH /usuarios/:id/activo` | V,P(gestionar_usuarios),C | `UsuarioHandler.Active` | `{activo}` → 204 | 400, 403; trigger protege último administrativo. |
| `POST /usuarios/:id/restablecer-password` | V,P(gestionar_usuarios),C | `UsuarioHandler.Reset` | → `{password_temporal}` | 400/403. |
| `PUT /usuarios/:id/roles` | V,P(gestionar_usuarios),C | `UsuarioHandler.Roles` | `{roles:[uuid]}` → 204 | 400/403. |
| `POST /roles/` | V,P(gestionar_usuarios),C | `RolHandler.Create` | `{nombre,permisos}` → `{id}` | 400/403. |
| `PUT /roles/:id` | V,P(gestionar_usuarios),C | `RolHandler.Update` | `{nombre,permisos}` → 204 | 400/403. |
| `GET /ubicaciones/` | V | `InventarioHandler.ListUbicaciones` | → `{items}` | 401/500. |
| `POST /ubicaciones/` | V,P(gestionar_equipos),C | `InventarioHandler.CreateUbicacion` | `{Nombre,Tipo}` → `{id}` | 400/403. |
| `GET /equipos/` | V | `InventarioHandler.Catalogo` | `page,limit,tipo,estado,q` → `{items,page,limit}` | 401/500. |
| `GET /equipos/por-codigo/:codigo` | V | `InventarioHandler.PorCodigo` | → equipo | 401/404. |
| `GET /equipos/:id/qr.png` | V | `InventarioHandler.QR` | PNG con `FRONT_URL/e/{codigo}` | 401/404/500. |
| `POST /equipos/` | V,P(gestionar_equipos),C | `InventarioHandler.CreateEquipo` | `{Codigo,Nombre,Tipo,ubicacion_id,fijo_de_aula}` → `{id}` | 400/403/500. |
| `PATCH /equipos/:id` | V,P(gestionar_equipos),C | `InventarioHandler.UpdateEquipo` | `{Nombre,Tipo,ubicacion_id}` → 204 | 400/403/500. |
| `PATCH /equipos/:id/estado` | V,P(gestionar_equipos),C | `InventarioHandler.CambiarEstado` | `{Estado,Nota}` → 204 | 400 si está en uso o falta nota. |
| `POST /kits/` | V,P(gestionar_equipos),C | `InventarioHandler.CreateKit` | `{Nombre,componentes,ubicacion_id}` → `{id}` | 400/403/500. |
| `GET /equipos/:id/historial` | V,P(ver_historial) | `HistorialHandler.GetAll` | `page,limit,accion,desde,hasta` → `{items,page,limit}` | 400/403/500. |
| `POST /reservas/` | V,P(crear_reserva),C | `ReservaHandler.Create` | `{recurso_id,recurso_tipo,inicio,fin,tipo,grupo,receptor_nombre?}`; `profesor_id` query solo admin → `{id}` | 400, 403, 409 por traslape. |
| `GET /reservas/mias` | V | `ReservaHandler.Mias` | → `{items}` del usuario actual | 401/500. |
| `GET /reservas/` | V,P(gestionar_reservas) | `ReservaHandler.List` | → `{items}` | 401/403/500. |
| `DELETE /reservas/:id` | V,C | `ReservaHandler.Cancel` | → 204 | 403 cuando no es propia/futura ni administrador. |
| `GET /equipos/:id/disponibilidad` | V | `ReservaHandler.Disponibilidad` | `desde,hasta` RFC3339 → `{equipo_id,huecos}` | 400/500. |
| `POST /prestamos/escanear` | V,C | `PrestamoHandler.Escanear` | `{Codigo,Fin}` → `{id}` | 400; devuelve el préstamo abierto del mismo profesor si existe. |
| `PATCH /prestamos/:id/ubicacion` | V,C | `PrestamoHandler.Ubicacion` | `{ubicacion_id}` → 204 | 400/403. |
| `POST /prestamos/:id/devolver` | V,C | `PrestamoHandler.Devolver` | sin cuerpo → 204 | 400/403. |
| `POST /prestamos/:id/confirmar-devolucion` | V,C | `PrestamoHandler.Confirmar` | sin cuerpo → 204 | 400/403. |
| `POST /prestamos/:id/cierre-forzado` | V,P(cierre_forzado),C | `PrestamoHandler.CierreForzado` | `{Motivo}` (3–500) → 204 | 400/403. |
| `GET /pendientes` | V,P(ver_pendientes) | `PendienteHandler.List` | `page,limit` → `{items,page,limit}` | 401/403/500. |
| `GET /pendientes/resumen` | V,P(ver_pendientes) | `PendienteHandler.Summary` | → `{vencidos,pendiente_confirmacion,total}` | 401/403/500. |

### Handlers y funciones

- `type AuthHandler struct { store *session.Store; service *service.AuthService }`; `NewAuthHandler(store *session.Store) *AuthHandler`, `NewAuthHandlerWithService(store *session.Store, s *service.AuthService) *AuthHandler`, y métodos `Login`, `Logout`, `Me`, `ChangePassword`, todos `(c fiber.Ctx) error`.
- `type HealthHandler struct { db Pinger; redis Pinger }`; `NewHealthHandler(db Pinger, redis Pinger) *HealthHandler`; `Check(c fiber.Ctx) error`. `type Pinger interface { Ping(context.Context) error }`.
- `type HistorialHandler struct { repo *repository.MovimientoRepository }`; `NewHistorialHandler() *HistorialHandler`; `GetAll(c fiber.Ctx) error`.
- `type InventarioHandler struct { r *repository.InventarioRepository }`; `NewInventarioHandler() *InventarioHandler`; métodos `CreateUbicacion`, `ListUbicaciones`, `CreateEquipo`, `Catalogo`, `PorCodigo`, `QR`, `UpdateEquipo`, `CambiarEstado`, `CreateKit`, todos `(c fiber.Ctx) error`.
- `type ReservaHandler struct{}`; `NewReservaHandler() *ReservaHandler`; métodos `Create`, `Disponibilidad`, `Mias`, `List`, `Cancel`, todos `(c fiber.Ctx) error`. Internas: `parseReserva(reservaInput) (time.Time, time.Time, error)`, `list(fiber.Ctx, bool) error`, `has([]string, string) bool`.
- `type PrestamoHandler struct{}`; `NewPrestamoHandler() *PrestamoHandler`; métodos `Escanear`, `Ubicacion`, `Devolver`, `Confirmar`, `CierreForzado`, todos `(c fiber.Ctx) error`. Internas: `updateUnit(fiber.Ctx, pgx.Tx, uuid.UUID, string, *uuid.UUID) error`, `confirm(fiber.Ctx, bool) error`.
- `type PendienteHandler struct{}`; `NewPendienteHandler() *PendienteHandler`; `List(c fiber.Ctx) error`; `Summary(c fiber.Ctx) error`. Interna: `pagination(fiber.Ctx) (int, int)`.
- `type UsuarioHandler struct { repo *repository.AdminRepository; svc *service.AdminService }`; `NewUsuarioHandler() *UsuarioHandler`; `Create`, `List`, `Update`, `Active`, `Reset`, `Roles`, todos `(c fiber.Ctx) error`.
- `type RolHandler struct { svc *service.AdminService }`; `NewRolHandler() *RolHandler`; `Create(c fiber.Ctx) error`; `Update(c fiber.Ctx) error`.

## Base de datos

Las migraciones `001`–`008` son la fuente de verdad. Todas las fechas operativas son `TIMESTAMPTZ` salvo `reservas.fecha` y `reservas.rango_horario` (`DATE`/`TSRANGE`).

| Entidad | Columnas y relaciones principales |
| --- | --- |
| `usuarios` | UUID, nombre, email, hash, contraseña temporal, activo y `session_version`. Relación N:M con roles. |
| `roles`, `permisos` | Roles de texto único e identidad UUID. Se relacionan mediante `rol_permiso`; usuarios mediante `usuario_rol`. |
| `ubicaciones` | Nombre único y tipo. Referenciada por equipos, kits y movimientos. |
| `equipos` | Código/QR únicos, tipo, serie, estado enum, ubicación, kit opcional, fijo de aula. |
| `kits` | Nombre único, estado y ubicación desde migración 006. Un componente se asocia por `equipos.kit_id`. |
| `reservas` | Recurso polimórfico equipo/kit, profesor, intervalo, tipo/grupo/receptor y estado. `recurso_id` no tiene FK por diseño polimórfico. |
| `prestamos` | Reserva opcional, equipo, profesor, salida/devolución, confirmaciones, motivo y estado. |
| `movimientos` | Historial de equipo con usuario, acción, estados, ubicaciones, nota y JSON. Trigger rechaza UPDATE/DELETE. |

**Restricciones y automatismos:** exclusión GIST para no traslapar reservas activas; correos case-insensitive únicos; código activo único; préstamo activo único por equipo; triggers de `actualizado_en`; invalidación de sesión al cambiar roles o desactivar; protección de último administrativo; rechazo de reservas para equipo fijo; sincronización de estado/ubicación de kit; inmutabilidad de movimientos.

**Vistas:** `v_catalogo_equipos`, `v_reservas_detalle` y `v_pendientes`. La última lee `app.vencimiento_gracia_min` configurada al abrir conexiones.

## Dependencias entre paquetes

```text
cmd/main → config + database + middleware + router
router → handler + middleware + repository + service + database
handler → domain + service + repository + database + middleware
service → domain (+ pgx en movimientos)
repository → domain + pgxpool
middleware → domain + service + config + Fiber session
database → config + pgxpool/Redis
```

Las pruebas existentes cubren configuración, router/fallback/cabeceras, login/me/logout, salud, decodificación de reserva, auto-desactivación e integración PostgreSQL/Redis. No existe paquete de pruebas separado para todas las reglas de inventario, historial ni préstamo.
