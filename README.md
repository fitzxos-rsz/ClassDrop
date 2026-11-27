# Plataforma WEB de préstamos

API REST en Go/Fiber para el préstamo de equipos audiovisuales. La API vive bajo `/api/v1`; en desarrollo el frontend Vue usa proxy y, en producción, debe compartirse el mismo origen para las cookies de sesión.

## Desarrollo

1. Copia `.env.example` a `.env` y configura valores locales. Las credenciales del superadministrador se toman de `SUPERADMIN_USERNAME` y `SUPERADMIN_PASSWORD`.
2. Ejecuta `docker compose up -d --build`. Levanta PostgreSQL, Redis, la API y Nginx; el servicio `migrate` aplica las migraciones y termina automáticamente.
3. En otra terminal, ejecuta `yarn --cwd frontend dev` para iniciar Vite en `http://localhost:5173`. Vite reenvía `/api` a la API en el puerto 8080.
4. Comprueba `curl http://localhost:8080/api/v1/health`.

Para evitar conflictos con otros proyectos, Docker publica PostgreSQL en `5433` y Redis en `6381` por defecto; Nginx publica la aplicación completa en `8080`. Puedes cambiarlo con `DEV_POSTGRES_HOST_PORT`, `DEV_REDIS_HOST_PORT` y `DEV_APP_HOST_PORT`. Para detener solamente el entorno de desarrollo: `docker compose down`. Los datos de PostgreSQL y Redis permanecen en los volúmenes locales.

### Prueba QR desde teléfono

Conecta el teléfono y la computadora a la misma red Wi-Fi. En `.env`, asigna `DEV_PUBLIC_URL` a la IP LAN de la computadora, por ejemplo `http://192.168.1.25:8080`, y vuelve a levantar el entorno. Abre esa dirección en el teléfono, inicia sesión y escanea una etiqueta: el enlace QR abrirá el equipo directamente en la pantalla de solicitud. Sin HTTPS, el enlace y el préstamo funcionan, pero los navegadores bloquearán la cámara integrada; usa el lector nativo del teléfono o escribe el código visible.

## Producción

La imagen compila Go y `frontend/dist` en etapas separadas; la API sirve ambos desde el mismo origen. Crea `.env.production` a partir de `.env.example`, con `APP_ENV=production`, `SESSION_COOKIE_SECURE=true` y el origen HTTPS real en `FRONT_URL`.

Además crea, sin versionar, los archivos `secrets/postgres_migrator_password`, `secrets/postgres_app_password` y `secrets/redis_password`, con permisos restringidos. Inicia con `docker compose -f docker-compose.production.yml --env-file .env.production up -d --build`.

El usuario migrador aplica DDL y el usuario de aplicación sólo recibe permisos DML. `migrate` es una tarea efímera esperada: debe terminar con código `0` antes de arrancar `app`. La inicialización de ambos roles se ejecuta únicamente cuando PostgreSQL crea un volumen nuevo; una base existente debe recibir esos roles mediante una migración o provisión controlada.

Pruebas: `go test ./...`, `go vet ./...`, `make integration-up` y `make integration-http`. El último crea datos temporales solamente en la base aislada y cubre autenticación, reservas, préstamos, IDOR y pendientes.

Verifica `/api/v1/health` a través del proxy TLS.

PostgreSQL y Redis no publican puertos en Compose de producción. El borde TLS o proxy inverso es responsabilidad del despliegue.

## Respaldo

Con `DB_USER` y `DB_NAME` cargados desde `.env.production`, ejecuta `BACKUP_DIR=backups sh scripts/backup-postgres.sh`. El resultado es un dump de formato personalizado para restaurar con `pg_restore` en una base vacía.

Consulta [docs/checklist-entrega.md](docs/checklist-entrega.md), [docs/revision.md](docs/revision.md) y [openapi.yaml](openapi.yaml) antes de entregar.
