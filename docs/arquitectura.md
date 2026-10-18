# Arquitectura del Monorepo

## 1. Estructura General del Repositorio

El proyecto está organizado como un **monorepo** que aloja el backend en Go, el frontend en Vue 3 y la documentación técnica:

```text
.
├── backend/
│   ├── cmd/
│   │   └── main.go           # Secuencia lineal de arranque y graceful shutdown
│   ├── config/
│   │   ├── config.go         # LoadConfig y objeto global config.Env
│   │   ├── config_test.go    # Pruebas de variables requeridas y validación
│   │   └── logger.go         # Logger estructurado con log/slog
│   ├── database/
│   │   ├── database.go       # ConnectDB (Postgres pgxpool)
│   │   ├── redis.go          # Cliente Redis y StoragePinger
│   │   ├── tx.go             # Helper transaccional WithTx (READ COMMITTED)
│   │   ├── migrations/       # Migraciones con goose
│   │   ├── queries/          # Consultas SQL para sqlc
│   │   └── sqlc/             # Código Go generado por sqlc
│   ├── domain/
│   │   └── errors.go         # Entidades de dominio y modelo de error uniforme
│   ├── handler/
│   │   ├── health_handler.go # Controlador de salud (/api/v1/health)
│   │   └── health_test.go    # Pruebas de salud
│   ├── middleware/
│   │   ├── errors.go         # Manejador global de errores ({code, message})
│   │   ├── logger.go         # Registro estructurado de peticiones HTTP
│   │   ├── ratelimit.go      # Limitador global de peticiones
│   │   ├── security.go       # devSecurity y productionSecurity con Helmet
│   │   └── session.go        # InitSessionStore y GetSessionStore
│   ├── repository/           # Envoltorios de acceso a datos sobre sqlc
│   ├── service/              # Reglas de negocio y transacciones
│   ├── router/
│   │   ├── router.go         # SetupRoutes(app, store) con grupo /api/v1
│   │   └── router_test.go    # Pruebas de 404 JSON, fallback SPA y cabeceras
│   └── Dockerfile            # Imagen multi-stage sin privilegios
├── frontend/                 # Interfaz de usuario (Vue 3 + Vuetify)
│   └── README.md
├── docs/                     # Documentación técnica
├── build.sh                  # Script de compilación local (./app)
├── docker-compose.yml        # Orquestación de app, postgres y redis
├── Makefile                  # Tareas comunes de desarrollo y despliegue
├── sqlc.yaml                 # Configuración de sqlc apuntando a backend/database
├── .env                      # Variables de entorno locales
├── .env.example              # Plantilla de variables de entorno
├── .gitignore                # Reglas de exclusión Git
├── go.mod                    # Módulo Go único en la raíz
└── go.sum
```

## 2. Flujo Lineal de Arranque (`backend/cmd/main.go`)

El arranque sigue una secuencia estricta y determinista:

1. **`config.LoadConfig()`**: Lee `.env`, valida obligatoriedad (`DB_HOST`, `DB_USER`, `DB_NAME`, `REDIS_HOST`, puertos válidos) y puebla la variable global `config.Env`.
2. **`database.ConnectDB()`**: Inicializa el pool de PostgreSQL con `pgxpool`.
3. **Almacenamiento Redis**: Crea el almacenamiento `github.com/gofiber/storage/redis/v3` usando `config.Env.Redis` e inicializa `session.NewStore` con `SESSION_IDLE_TIMEOUT` y `SESSION_ABSOLUTE_TIMEOUT`.
4. **`middleware.InitSessionStore(store)`**: Registra el store de sesiones para su consumo por los middlewares de validación.
5. **`fiber.New(...)`**: Instancia el servidor HTTP con timeouts de lectura/escritura, límite de cuerpo y manejador de error uniforme.
6. **Middlewares Globales (previos a las rutas)**:
   - Seguridad (`middleware.Security`): Aplica `devSecurity()` (Vite friendly) o `productionSecurity()` (CSP estricta sin unsafe-eval) con `Cross-Origin-Embedder-Policy: unsafe-none` y sin cabecera obsoleta `X-XSS-Protection`.
   - `requestid.New()`: Correlación de trazas mediante `X-Request-ID`.
   - `middleware.RequestLogger()`: Registro estructurado con `slog`.
   - `compress.New()` y `etag.New()`: Optimización de transferencia y caché.
   - `middleware.RateLimit()`: Throttling de peticiones.
7. **`router.SetupRoutes(app, store)`**: Define el grupo `/api/v1` con `/health` pública y estructura preparada para los futuros grupos por recurso.
8. **Frontend y Fallback SPA**: Sirve `frontend/dist` (si existe) y captura rutas SPA con fallback a `index.html`. Toda ruta con prefijo `/api` desconocida responde 404 en JSON uniforme.
9. **`app.Listen(config.Env.Port)`**: Pone a la escucha el servidor.

## 3. Variables de Entorno del Sistema

| Variable | Tipo / Formato | Por Defecto | Descripción |
|---|---|---|---|
| `APP_ENV` | `development` \| `production` \| `test` | `development` | Entorno de ejecución (define política CSP y cookies) |
| `APP_PORT` | Puerto numérico | `8080` | Puerto HTTP del backend (expuesto como `:8080`) |
| `APP_NAME` | Cadena | `plataforma-web` | Nombre identificador de la aplicación |
| `SESSION_IDLE_TIMEOUT` | Duración Go | `30m` | Tiempo de inactividad antes de expirar la sesión |
| `SESSION_ABSOLUTE_TIMEOUT` | Duración Go | `24h` | Duración absoluta máxima de una sesión |
| `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_NAME` | Cadenas | (Requeridos) | Credenciales y host de conexión a PostgreSQL |
| `REDIS_HOST`, `REDIS_PORT` | Cadena / Numérico | (Requeridos) | Host y puerto del servidor Redis de sesiones |
| `REDIS_HOST_PORT` | Numérico | `6380` | Puerto en el host para evitar colisiones locales |
