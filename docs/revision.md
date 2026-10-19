# Revisión de consolidación

Fecha: 2026-10-19.

## Hallazgos pendientes

### Alto

1. La cuenta de migraciones y la de aplicación siguen siendo la misma. Antes de producción hay que separar la cuenta con DDL de la cuenta de la API sin DDL.
2. Los repositorios aún usan SQL escrito a mano; falta migrar las consultas a sqlc.

### Medio

1. El gosec inicial informó cuatro alertas: dos conversiones de pool, una longitud de Argon2 y un hash de relleno. Se limitaron las conversiones, se exigieron 32 bytes para Argon2 y se documentó el hash público. Falta repetir gosec para cerrar formalmente el hallazgo.
2. Redis está aislado de la red pública, pero aún no tiene contraseña. Añadir `REDIS_PASSWORD_FILE` y `requirepass` si otros workloads comparten la red.

## Cambios aplicados

- Pruebas HTTP reales con PostgreSQL y Redis aislados: autenticación, CSRF, conflicto de reservas, préstamo idempotente, IDOR, doble confirmación, cierre forzado y pendientes.
- `openapi.yaml` y `redocly.yaml`; Redocly confirma que la descripción OpenAPI es válida.
- Dockerfile multi-stage con Go y Alpine fijados por digest, usuario sin privilegios, healthcheck, `.dockerignore` y secretos montados.
- Alpine se actualizó a 3.24.2 tras el hallazgo de OpenSSL; Trivy ya no informa vulnerabilidades HIGH ni CRITICAL.
- Compose de producción con volúmenes, reinicio automático, secreto de PostgreSQL y migraciones antes de la API.
- Script de respaldo, probado sobre integración: produjo un dump personalizado no vacío.
- README y checklist de entrega.

## Evidencia ejecutada

| Verificación | Resultado |
| --- | --- |
| `go vet ./...` | Correcto |
| `go test ./...` | Correcto |
| `make integration-http` | PASS |
| Redocly 1.27.0 | OpenAPI válida (una advertencia opcional de URL de licencia) |
| `govulncheck` 1.1.4 | 0 vulnerabilidades alcanzables; 1 no alcanzable |
| `gosec` 2.22.0 | 4 hallazgos iniciales; tres corregidos, repetición pendiente |
| Trivy 0.58.0 | 0 HIGH, 0 CRITICAL con Alpine 3.24.2 |
| Compose producción | Configuración resuelta correctamente |
| Backup | dump de 45 KiB generado contra integración |

No se aplica la etiqueta `mvp-backend` mientras permanezcan los hallazgos altos.
