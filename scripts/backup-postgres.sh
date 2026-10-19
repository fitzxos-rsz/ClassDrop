#!/bin/sh
set -eu

compose_file="${COMPOSE_FILE:-docker-compose.prod.yml}"
output_dir="${BACKUP_DIR:-backups}"
timestamp="$(date -u +%Y%m%dT%H%M%SZ)"
mkdir -p "$output_dir"

: "${DB_USER:?DB_USER es requerido}"
: "${DB_NAME:?DB_NAME es requerido}"
output="$output_dir/${DB_NAME}-${timestamp}.dump"
docker compose -f "$compose_file" exec -T postgres pg_dump -U "$DB_USER" -Fc "$DB_NAME" > "$output"
test -s "$output"
echo "$output"
