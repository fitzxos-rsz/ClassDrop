# Arquitectura del Backend - Estructura Base

## 1. Estructura de Paquetes Planos (sin `internal/`)

```text
├── cmd/
│   └── main.go               # Arranque de la aplicación y graceful shutdown
├── config/
│   ├── config.go             # Carga y validación de variables de entorno (.env)
│   ├── config_test.go        # Pruebas de configuración
│   └── logger.go             # Logger estructurado con log/slog
├── database/
│   ├── database.go           # Pool de PostgreSQL con pgxpool
│   ├── redis.go              # Cliente de Redis (go-redis)
│   ├── tx.go                 # Helper transaccional WithTx (READ COMMITTED)
│   ├── migrations/           # Migraciones con goose
│   ├── queries/              # Consultas SQL para sqlc
│   └── sqlc/                 # Código Go generado por sqlc
├── domain/
│   └── errors.go             # Errores estándar y entidades del negocio
├── handler/
│   ├── health_handler.go     # Controlador de salud (/api/v1/health)
│   └── health_test.go        # Pruebas del handler
├── middleware/
│   ├── errors.go             # Manejador global de errores
│   ├── logger.go             # Registro estructurado de peticiones HTTP
│   ├── ratelimit.go          # Limitador de peticiones
│   └── security.go           # Cabeceras Helmet y CORS seguro
├── repository/               # Envoltorios de acceso a datos sobre sqlc
├── service/                  # Lógica de negocio y orquestación
├── router/
│   └── router.go             # Definición de rutas y configuración Fiber v3
├── docs/                     # Documentación técnica
├── Dockerfile                # Multi-stage build con usuario sin privilegios
├── docker-compose.yml        # Orquestación de app, postgres y redis
├── Makefile                  # Comandos de compilación, ejecución y pruebas
├── sqlc.yaml                 # Configuración de sqlc
└── .env.example              # Plantilla de variables de entorno
```

## 2. Decisiones de Diseño

1. **Paquetes planos:** Eliminación de la carpeta `internal/` para facilitar la navegación y modularidad limpia en la raíz del proyecto.
2. **Transacciones ACID:** Helper `WithTx` en `database/tx.go` para unificar el manejo de transacciones con rollback automático en caso de fallo.
3. **Módulos de middleware separados:** `security.go` (Helmet y CORS restringido), `ratelimit.go` (Rate limiter), `logger.go` y `errors.go` desacoplados.
4. **Persistencia preparada para sqlc:** Configuración centralizada en `sqlc.yaml` con soporte tipado para PostgreSQL (`pgx/v5`).
5. **Observabilidad y resiliencia:** Health check activo en `handler/health_handler.go` validando PostgreSQL y Redis con timeouts seguros.
