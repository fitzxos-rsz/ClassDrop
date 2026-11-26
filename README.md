# Plataforma WEB de préstamos

API REST en Go/Fiber para el préstamo de equipos audiovisuales. La API vive bajo `/api/v1`; en desarrollo el frontend Vue usa proxy y, en producción, debe compartirse el mismo origen para las cookies de sesión.

## Desarrollo

1. Copia `.env.example` a `.env` y configura valores locales. Las credenciales del superadministrador se toman de `SUPERADMIN_USERNAME` y `SUPERADMIN_PASSWORD`.
2. Ejecuta `docker compose up -d --build`. Levanta PostgreSQL, Redis y la API; el servicio `migrate` aplica las migraciones y termina automáticamente.
3. En otra terminal, ejecuta `yarn --cwd frontend dev` para iniciar Vite en `http://localhost:5173`. Vite reenvía `/api` a la API en el puerto 8080.
4. Comprueba `curl http://localhost:8080/api/v1/health`.

Para evitar conflictos con otros proyectos, Docker publica PostgreSQL en `5433` y Redis en `6381` por defecto; la API queda en `8080`. Puedes cambiarlo con `DEV_POSTGRES_HOST_PORT`, `DEV_REDIS_HOST_PORT` y `DEV_APP_HOST_PORT`. Para detener solamente el entorno de desarrollo: `docker compose down`. Los datos de PostgreSQL y Redis permanecen en los volúmenes locales.

Pruebas: `go test ./...`, `go vet ./...`, `make integration-up` y `make integration-http`. El último crea datos temporales solamente en la base aislada y cubre autenticación, reservas, préstamos, IDOR y pendientes.

## Producción

1. Crea `.env.production` a partir de `.env.example`, usando host interno para PostgreSQL/Redis, `APP_ENV=production`, `SESSION_COOKIE_SECURE=true` y el origen HTTPS real en `FRONT_URL`.
2. Crea `secrets/postgres_password` con permisos de lectura restringidos; no lo confirmes en Git.
3. Levanta `docker compose -f docker-compose.prod.yml --env-file .env.production up -d --build`.
4. Verifica `/api/v1/health` a través del proxy TLS.

PostgreSQL y Redis no publican puertos en Compose de producción. El borde TLS o proxy inverso es responsabilidad del despliegue.

## Respaldo

Con `DB_USER` y `DB_NAME` cargados desde `.env.production`, ejecuta `BACKUP_DIR=backups sh scripts/backup-postgres.sh`. El resultado es un dump de formato personalizado para restaurar con `pg_restore` en una base vacía.

Consulta [docs/checklist-entrega.md](docs/checklist-entrega.md), [docs/revision.md](docs/revision.md) y [openapi.yaml](openapi.yaml) antes de entregar.
