# Arquitectura del Monorepo

## 1. Estructura General del Repositorio

El proyecto está organizado como un **monorepo** que aloja tanto el backend como el frontend y la documentación:

```text
.
├── backend/
│   ├── cmd/
│   │   └── main.go           # Arranque de la aplicación y graceful shutdown
│   ├── config/
│   │   ├── config.go         # Carga y validación de variables de entorno (.env)
│   │   ├── config_test.go    # Pruebas de configuración
│   │   └── logger.go         # Logger estructurado con log/slog
│   ├── database/
│   │   ├── database.go       # Pool de PostgreSQL con pgxpool
│   │   ├── redis.go          # Cliente de Redis (go-redis)
│   │   ├── tx.go             # Helper transaccional WithTx (READ COMMITTED)
│   │   ├── migrations/       # Migraciones con goose
│   │   ├── queries/          # Consultas SQL para sqlc
│   │   └── sqlc/             # Código Go generado por sqlc
│   ├── domain/
│   │   └── errors.go         # Entidades de dominio y modelo de error
│   ├── handler/
│   │   ├── health_handler.go # Controlador de salud (/api/v1/health)
│   │   └── health_test.go    # Pruebas de endpoints
│   ├── middleware/
│   │   ├── errors.go         # Manejador global de errores
│   │   ├── logger.go         # Registro estructurado de peticiones HTTP
│   │   ├── ratelimit.go      # Limitador global de peticiones
│   │   └── security.go       # Cabeceras Helmet y CORS seguro
│   ├── repository/           # Envoltorios de acceso a datos sobre sqlc
│   ├── service/              # Reglas de negocio y transacciones
│   ├── router/
│   │   └── router.go         # Definición de rutas y configuración Fiber v3
│   └── Dockerfile            # Imagen de construcción multi-stage para backend
├── frontend/                 # Interfaz de usuario (Vue 3 + Vuetify)
│   └── README.md
├── docs/                     # Documentación técnica
├── build.sh                  # Script de compilación local del binario
├── docker-compose.yml        # Orquestación de app, postgres y redis
├── Makefile                  # Tareas comunes de desarrollo y despliegue
├── sqlc.yaml                 # Configuración de sqlc apuntando a backend/database
├── .env.example              # Plantilla de variables de entorno
├── go.mod                    # Módulo Go único en la raíz
└── go.sum
```

## 2. Puntos Clave

1. **Módulo Go único en la raíz:** Simplifica la gestión de dependencias y la integración con herramientas como `sqlc`, `goose` y Docker.
2. **Backend con paquetes planos sin `internal/`:** Código modular bajo `backend/` con responsabilidades bien delimitadas.
3. **Frontend desacoplado:** Carpeta `frontend/` reservada para Vue 3 + Vuetify, consumiendo `/api/v1` con cookies de sesión HttpOnly.
