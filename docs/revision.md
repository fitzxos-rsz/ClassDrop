# Revisión de consolidación

Fecha: 2026-10-18. Estado: **no apto aún para entrega MVP**.

## Críticos

1. No existen pruebas de integración con PostgreSQL y Redis reales para autenticación, reservas, préstamos, devoluciones ni concurrencia.
2. No se ejecutan migraciones de Goose automáticamente; una instancia nueva no queda preparada solo con Compose.
3. No hay separación entre la cuenta de migración y la cuenta de aplicación de PostgreSQL.
4. Faltan contratos OpenAPI y pruebas de seguridad automatizadas (`gosec`, `govulncheck`, Trivy).
5. Los módulos de inventario, reservas y préstamos no tienen cobertura suficiente de IDOR, transacciones ni reglas de negocio.

Cambio aplicado: se añadió una prueba de conectividad de integración opcional y `make integration-test`; requiere servicios reales y `RUN_INTEGRATION=1`.

Cambio aplicado: `docker-compose.integration.yml` usa un proyecto, red y almacenamiento temporal aislados. No publica puertos ni reutiliza volúmenes del entorno de desarrollo.

Cambio aplicado: el servicio `migrate` ejecuta Goose antes de iniciar la API de integración.

Cambio aplicado: el servicio `seed` crea cuentas aisladas Profesor y Administrativo con Argon2id, después de migrar.

Cambio aplicado: `make integration-http` valida login, cookie de sesión, CSRF, reserva, rechazo de traslape, escaneo idempotente, devolución con doble confirmación, cierre forzado, protección IDOR entre profesores y logout dentro de la red aislada.

Cambio aplicado: las migraciones de Goose agrupan los cuerpos de funciones y bloques `DO` con marcadores `StatementBegin` y `StatementEnd`; de este modo no se separan por sus puntos y coma internos.

## Altos

1. Las imágenes Docker usan etiquetas flotantes y Compose contiene credenciales de desarrollo por defecto.
2. No existe Compose de producción, backup/restauración comprobada ni README de operación.
3. `sqlc.yaml` no tiene consultas ni código generado; los repositorios usan SQL directo.
4. Los permisos administrativos de reservas deben separarse de `gestionar_usuarios`.

## Criterio de salida

No se etiqueta `mvp-backend` hasta que todas las pruebas de integración pasen, el contrato OpenAPI valide, los escaneos de seguridad se ejecuten y el despliegue/backup se prueben desde cero.
