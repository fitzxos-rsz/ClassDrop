#!/bin/sh
set -eu

load_secret() {
  name="$1"
  case "$name" in
    DB_PASSWORD) file="${DB_PASSWORD_FILE:-}" ;;
    REDIS_PASSWORD) file="${REDIS_PASSWORD_FILE:-}" ;;
    SUPERADMIN_USERNAME) file="${SUPERADMIN_USERNAME_FILE:-}" ;;
    SUPERADMIN_PASSWORD) file="${SUPERADMIN_PASSWORD_FILE:-}" ;;
    *) echo "Secreto no permitido" >&2; exit 1 ;;
  esac
  if [ -n "${file:-}" ]; then
    [ -r "$file" ] || { echo "No se puede leer ${name}_FILE" >&2; exit 1; }
    value="$(cat "$file")"
    export "$name=$value"
  fi
}

load_secret DB_PASSWORD
load_secret REDIS_PASSWORD
load_secret SUPERADMIN_USERNAME
load_secret SUPERADMIN_PASSWORD
exec "$@"
