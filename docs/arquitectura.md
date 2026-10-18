# Arquitectura del Backend - Esqueleto Base

## 1. Estructura del Proyecto

El proyecto sigue una arquitectura en capas desacoplada para Go y Fiber v3:

```text
├── cmd/
│   └── api/                  # Punto de entrada principal (main.go) y graceful shutdown
├── internal/
│   ├── config/               # Carga y validación de variables de entorno (.env)
│   ├── domain/               # Entidades de dominio y modelo uniforme de errores
│   ├── http/
│   │   ├── handlers/         # Controladores HTTP (health check)
│   │   ├── middleware/       # Middlewares (logger, recovery, request ID, errores)
│   │   └── router.go         # Configuración del router y seguridad de Fiber v3
│   ├── platform/
│   │   ├── db/               # Conector de base de datos PostgreSQL (pgxpool)
│   │   ├── logger/           # Logger estructurado basado en log/slog
│   │   └── redis/            # Conector y cliente de Redis
│   ├── repository/           # Capa de persistencia (preparada para sqlc)
│   └── service/              # Capa de lógica de negocio
├── docs/                     # Documentación técnica
├── Dockerfile                # Compilación multi-stage con usuario non-root
├── docker-compose.yml        # Orquestación de app, postgres y redis con healthchecks
├── Makefile                  # Comandos de compilación, ejecución y pruebas
└── .env.example              # Plantilla de variables de entorno
```

## 2. Decisiones Técnicas y Endurecimiento

1. **Framework HTTP:** Go con Fiber v3 (`github.com/gofiber/fiber/v3`).
2. **Seguridad OWASP:**
   - Cabeceras de seguridad activadas con `helmet`.
   - CORS restringido con credenciales únicamente para el origen configurado (sin comodines `*`).
   - Límite de tamaño de cuerpo (`BodyLimit: 4MB`) y timeouts de lectura/escritura (`10s`).
   - Limitador global de peticiones (`limiter`) para mitigación de DoS/fuerza bruta.
   - Contenedor Docker configurado con usuario sin privilegios `appuser` (UID 10001).
3. **Manejo uniforme de errores:** Todos los errores devuelven la estructura `{ "code": "...", "message": "..." }`, ocultando trazas internas al cliente y registrándolas de forma estructurada en logs.
4. **Resiliencia y Observabilidad:**
   - Healthcheck completo en `GET /api/v1/health` que valida la conectividad activa contra PostgreSQL y Redis.
   - `RequestID` y logger estructurado con `log/slog` en formato JSON para entornos productivos.
   - Apagado ordenado (*graceful shutdown*) interceptando `SIGINT` y `SIGTERM`.
