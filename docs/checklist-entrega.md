# Checklist antes de entregar el MVP

- [ ] Aplicar migraciones en una base vacía con usuario de migración.
- [ ] Ejecutar `go test -race ./...`, `go vet ./...`, `gosec ./...` y `govulncheck ./...`.
- [ ] Ejecutar pruebas de integración con PostgreSQL y Redis reales.
- [ ] Validar `openapi.yaml` y probar cada flujo manual con un usuario Profesor y uno Administrativo.
- [ ] Construir y analizar la imagen de producción.
- [ ] Levantar Compose de producción con secretos externos.
- [ ] Ejecutar backup de PostgreSQL y restaurarlo en una base vacía.
- [ ] Confirmar `/api/v1/health`, logs sin secretos y cookies Secure sobre TLS.
