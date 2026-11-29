# Despliegue local protegido

`docker-compose.production.yml` está destinado a una instalación local con datos persistentes. Expone únicamente la API; PostgreSQL y Redis permanecen en una red interna de Docker.

## Secretos

Antes de arrancar, cree cinco archivos fuera del repositorio, cada uno con un único valor y permisos restringidos: contraseña de migraciones, contraseña de aplicación, contraseña Redis, usuario inicial de SuperAdministrador y contraseña inicial de SuperAdministrador. Indique sus rutas absolutas en un archivo local basado en `.env.production.example`.

Los archivos de secretos no se agregan a Git. La credencial inicial de SuperAdministrador sólo se utiliza cuando no existe ningún SuperAdministrador. Después puede cambiarse desde **Mi perfil** y no se sobrescribe al reiniciar.

## Arranque

```sh
docker compose --env-file .env.production -f docker-compose.production.yml up -d --build
```

`migrate` termina con estado `Exited (0)` después de aplicar migraciones; es esperado. Para validar el entorno use `curl http://localhost:PUERTO/api/v1/health` desde el propio equipo.

## Nota sobre HTTPS

El archivo no incorpora Nginx ni certificados. Para exponerlo fuera del equipo debe ubicarse detrás de un proxy TLS y conservar `SESSION_COOKIE_SECURE=true`; no publique la aplicación directamente por HTTP en una red no confiable.
