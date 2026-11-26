Proyecto: API backend de una plataforma web para gestionar el préstamo de equipos audiovisuales (proyectores, cables, controles) de una universidad. Escala: 30 a 50 equipos y 15 a 25 profesores; uso principal desde celular.

Roles: Profesor y Administrativo (secretarias y director). Un usuario puede tener varios roles. Los permisos son acciones individuales y un rol es un conjunto de permisos. El administrador da de alta a todos los usuarios; no hay registro público.

Reglas de negocio:
- Estados físicos del equipo: disponible, en_uso, pendiente_confirmacion, mantenimiento, extraviado, baja. El estado «reservado» se deriva de las reservas futuras y no se guarda.
- Reserva con horario libre (fecha, hora de inicio, hora de fin); no hay periodos fijos. Un equipo no puede tener dos reservas que se traslapen.
- Los préstamos son por clase. El equipo debe devolverse máximo 15 minutos después de la hora de fin; pasado ese tiempo aparece como vencido.
- Un kit (por ejemplo proyector + HDMI + control) se presta y devuelve como una sola unidad.
- Los equipos fijos de aula son permanentes: no se reservan ni se prestan, solo muestran su ubicación.
- La devolución requiere confirmación del profesor y del administrativo. El administrativo puede forzar el cierre indicando un motivo.
- El tercero receptor (por ejemplo el jefe de grupo) es solo un dato descriptivo (nombre y grupo), sin cuenta.
- La ubicación se elige de un catálogo de lugares (aulas, dirección de carrera, almacén).
- Todo cambio de estado, ubicación o responsable genera un movimiento en un historial que no se edita ni se borra.
- Un profesor ve todos los equipos pero solo modifica sus propios préstamos y reservas. Solo el administrativo gestiona equipos y usuarios.

Stack: Go (versión estable actual), Fiber v3, PostgreSQL con pgx + sqlc y migraciones con goose, Redis para sesiones con cookie HttpOnly, Docker (Dockerfile multi-stage y docker-compose con app, postgres y redis). El frontend vive en frontend/ (Vue 3 + Vuetify con yarn): el backend expone una API REST JSON bajo /api/v1 y, en producción, sirve también el frontend/dist generado por Vite en el mismo origen (cookies de sesión sin CORS); en desarrollo, Vite hace proxy de /api hacia el backend.

Convenciones: arquitectura por capas (handler, service, repository), IDs UUID, timestamptz en UTC, errores JSON con la forma {code, message, details}, configuración por variables de entorno, logs estructurados, transacciones para operaciones que cambian varias tablas. Si dudas de una API de Fiber v3 o de otra librería, dilo explícitamente en lugar de inventarla.

Estructura del repositorio (obligatoria): monorepo con backend/, frontend/ y docs/ en la raíz. En la raíz también van go.mod, go.sum, .env, .env.example, docker-compose.yml, Makefile, sqlc.yaml y build.sh. frontend/ queda reservada para Vue + Vuetify con yarn. Dentro de backend/ no hay carpeta internal: paquetes planos, un archivo por recurso en snake_case:
backend/
- cmd/main.go: arranque de la aplicación.
- config/: config.go (LoadConfig y la variable global config.Env con todas las variables de entorno validadas) y logger.go.
- database/: database.go (ConnectDB: pool de Postgres), redis.go (cliente de Redis), tx.go (helper WithTx), migrations/ (goose), queries/ (consultas sqlc) y sqlc/ (código generado).
- domain/: una entidad por archivo, en singular (usuario.go, rol.go, equipo.go, kit.go, ubicacion.go, reserva.go, prestamo.go, movimiento.go), con sus estados y reglas puras.
- handler/: un archivo por recurso con sufijo _handler.go (auth_handler.go, usuario_handler.go, rol_handler.go, ubicacion_handler.go, equipo_handler.go, kit_handler.go, reserva_handler.go, prestamo_handler.go, pendiente_handler.go, historial_handler.go, health_handler.go).
- middleware/: session.go (InitSessionStore), validate.go (Validate), permission.go (RequirePermission), security.go (devSecurity y productionSecurity), ratelimit.go, logger.go y errors.go.
- repository/: un archivo por entidad con sufijo _repo.go (usuario_repo.go, equipo_repo.go, reserva_repo.go, etc.) que envuelve el código generado por sqlc.
- service/: reglas de negocio y transacciones que involucran varias tablas, un archivo por dominio con sufijo _service.go (auth_service.go, reserva_service.go, prestamo_service.go, movimiento_service.go, etc.).
- router/router.go: todas las rutas y los middlewares por ruta.
- backend/Dockerfile: imagen del backend (el docker-compose.yml de la raíz usa la raíz del repositorio como contexto de construcción).
Cada prompt debe respetar esta estructura y crear los archivos nuevos en la carpeta que corresponda.

Estilo de referencia para main.go y router.go (seguirlo, con las correcciones indicadas):
- cmd/main.go es corto y lineal, en este orden: config.LoadConfig(); database.ConnectDB(); almacenamiento Redis (github.com/gofiber/storage/redis/v3) y session.NewStore con IdleTimeout y AbsoluteTimeout; middleware.InitSessionStore(store); fiber.New; middlewares globales; router.SetupRoutes(app, store); servir frontend/dist con static.New y fallback de SPA; app.Listen(config.Env.Port).
- Host, puerto y contraseña de Redis, timeouts, entorno y puerto salen siempre de config.Env (variables de entorno). Nunca hay secretos ni hosts escritos en el código.
- Los middlewares globales (seguridad, request id, logger, compress, etag, límite de peticiones) se registran con app.Use antes de SetupRoutes; lo que se registra después no protege las rutas ya definidas.
- Cabeceras de seguridad con helmet en dos funciones, devSecurity() y productionSecurity(), elegidas según APP_ENV. En desarrollo se permite lo que Vite necesita (websockets y eval); en producción la CSP es estricta (default-src 'self', script-src 'self', base-uri y form-action 'self', sin unsafe-eval).
- El fallback de SPA (index.html) nunca responde a rutas que empiecen con /api: una ruta /api desconocida devuelve 404 en JSON.
- router/router.go expone una sola función SetupRoutes(app *fiber.App, s *session.Store). Crea el grupo api con app.Group sobre el prefijo /api/v1; por cada recurso crea su handler con handler.NewXHandler(...) y un grupo propio (por ejemplo /equipos) con rutas REST: POST /, GET /, GET /:id, PUT o PATCH /:id y DELETE /:id.
- Por defecto todo es privado: cada ruta lleva middleware.Validate (sesión válida; carga usuario y permisos en c.Locals) y, si aplica, middleware.RequirePermission con el nombre del permiso. Solo login, logout y health son públicas.
- Los handlers son métodos de un struct con nombres Create, GetAll, GetByID, Update y Delete; el struct recibe sus dependencias (servicios y store de sesiones) en el constructor.

Buenas prácticas de base de datos:
- Índices: en todas las claves foráneas, parciales para estados activos (por ejemplo préstamos abiertos), únicos para el código de equipo y el correo (sin distinguir mayúsculas). Justifica cada índice con la consulta que acelera.
- Vistas normales (no materializadas) para definir una sola vez los conceptos que se repiten: v_catalogo_equipos (equipo, ubicación, quién lo tiene, hasta cuándo, vencido, reservado próximamente), v_pendientes y v_reservas_detalle. El backend lee de las vistas en lugar de repetir joins y reglas.
- Triggers solo para invariantes que nunca deben romperse: historial inmutable, updated_at automático y rechazo de reservas sobre equipos fijos de aula. La máquina de estados y el registro de movimientos viven en el servicio en Go.
- Transacciones ACID: nivel READ COMMITTED; un único helper WithTx para toda operación que cambie varias tablas; SELECT ... FOR UPDATE con orden fijo de bloqueo (UUID ascendente) al operar kits; reintento limitado ante deadlock; operaciones idempotentes en el escaneo (un doble toque no crea dos préstamos); CHECK, UNIQUE y restricciones de exclusión como última defensa.
- Privilegios mínimos: un usuario de base de datos para migraciones (con DDL) y otro distinto para la aplicación (sin DDL, solo los permisos necesarios).

Seguridad (OWASP Top 10 vigente, OWASP ASVS y OWASP Go Secure Coding Practices):
- Control de acceso: negar por defecto; verificar permiso y propiedad del recurso en el servidor en cada endpoint; prevenir IDOR (un profesor solo accede a lo suyo) y escalada de privilegios.
- Criptografía y secretos: argon2id para contraseñas; tokens con crypto/rand; secretos solo por variables de entorno o secretos de Docker, nunca en el repositorio; TLS en el borde; cookies Secure, HttpOnly y SameSite.
- Inyección: solo consultas parametrizadas (sqlc y pgx), nunca concatenar SQL ni nombres de columna recibidos; validar y acotar toda entrada (tipo, longitud, listas permitidas) y limitar el tamaño del cuerpo.
- Diseño seguro: modelar abusos (doble reserva, devolución falsa, escaneo ajeno, acaparar equipos) y cubrirlos con reglas y pruebas.
- Configuración: cabeceras de seguridad, CORS con lista explícita de orígenes (nunca * con credenciales), sin modo debug en producción, contenedor sin root.
- Componentes y cadena de suministro: dependencias fijadas, imágenes con versión fija, y revisión con govulncheck y gosec.
- Autenticación: límite de intentos, sesiones con expiración, rotación del identificador al iniciar sesión, invalidación al desactivar o cambiar roles, mensajes de error genéricos.
- Registro y errores: logs estructurados de eventos de seguridad (login fallido, accesos denegados, cierres forzados) sin datos sensibles (nunca contraseñas, cookies ni tokens); respuestas genéricas al cliente y detalle solo en logs; ante un error inesperado, fallar cerrado (denegar).
- SSRF: la API no hace peticiones a URLs que envíe el usuario.

Entorno de ejecución y forma de trabajo (Codex):
- Trabajas como agente de código en mi computadora (Codex en la terminal o en el IDE), con acceso a la carpeta del proyecto. Go, Docker, Node y yarn ya están instalados; no instales herramientas globales ni cambies versiones sin preguntarme.
- Este archivo (AGENTS.md) es el contexto base del proyecto: léelo completo al empezar cada tarea.
- Todo el trabajo ocurre dentro del repositorio. No leas ni modifiques archivos fuera de él.
- No pegues archivos completos en el chat: créalos o edítalos directamente en el repositorio, ejecuta los comandos y verifica el resultado tú mismo.
- Antes de escribir código, presenta un plan breve (archivos que vas a crear o modificar) y luego ejecútalo sin esperar confirmación, salvo para acciones destructivas.
- Reporta evidencia real: salida de go build, go vet, go test y de las pruebas con curl. Si algo falla, corrígelo y vuelve a ejecutar hasta que pase; si no puedes resolverlo, dilo y muestra el error.
- Si un comando necesita permisos fuera del espacio de trabajo (por ejemplo Docker o red), pídelos indicando el comando exacto y para qué sirve; no pidas acceso total.
- Seguridad del entorno local: nada de comandos destructivos (rm -rf fuera del proyecto, docker system prune, borrar volúmenes o contenedores ajenos) sin preguntarme; nombre de proyecto y puertos de docker-compose configurables para no chocar con otros servicios; secretos solo en .env (incluido en .gitignore) y nunca en commits; no ejecutes scripts descargados de internet.
- Usa git: un commit por prompt con mensaje claro, para poder revertir. Si encuentras cambios sin commitear que no hiciste tú, no los borres ni los reviertas: inspecciónalos primero.
- Se usa Git local para registrar cambios; no ejecutes `git push`, no publiques ramas ni crees pull requests salvo petición expresa del usuario.
- La documentación va en la carpeta docs/ en archivos Markdown breves.
- El ENTREGABLE de cada prompt es el estado final verificado en disco más un resumen corto en el chat, no código pegado.

Entorno de desarrollo local:
- El arranque estándar es `docker compose up -d --build`. Levanta PostgreSQL, Redis, el servicio efímero `migrate` y la API. `migrate` debe finalizar con código 0 y estado `Exited`; no es un servicio permanente.
- El frontend se ejecuta fuera de Docker con `make frontend-dev` (equivale a `yarn --cwd frontend dev`) en `http://localhost:5173`. Vite redirige `/api` a la API en `http://localhost:8080`.
- Puertos publicados por defecto: API `8080`, PostgreSQL `5433` y Redis `6381`. Se pueden cambiar exclusivamente mediante `DEV_APP_HOST_PORT`, `DEV_POSTGRES_HOST_PORT` y `DEV_REDIS_HOST_PORT`; no alteres los puertos internos entre contenedores (`5432` y `6379`).
- La configuración de contenedores debe usar los nombres internos `postgres` y `redis`; los hosts, puertos y contraseñas no se codifican en Go.
- Verifica el arranque con `curl http://localhost:8080/api/v1/health` y también mediante el proxy de Vite: `curl http://localhost:5173/api/v1/health`.
- Para detener el entorno usa `docker compose down`, que conserva volúmenes. `docker compose down -v` borra datos locales y requiere autorización explícita del usuario.
- Si faltan dependencias del frontend, usa `yarn --cwd frontend install --frozen-lockfile`; no actualices paquetes ni modifiques `yarn.lock` sin una petición explícita.
- Las cuentas de prueba y sus contraseñas solo viven en `.env` o en datos de integración; nunca se copian a este archivo, a documentación versionada ni a commits.
