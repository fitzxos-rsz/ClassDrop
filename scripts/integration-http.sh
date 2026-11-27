#!/bin/sh
set -eu

compose='docker compose -f docker-compose.integration.yml'
api='http://localhost:8080/api/v1'
suffix="$(date -u +%s)"

run_app() {
  $compose exec -T app sh -c "$1"
}

json_value() {
  printf '%s' "$1" | sed -n "s/.*\"$2\":\"\([^\"]*\)\".*/\1/p"
}

login() {
  login_result="$(run_app "curl -fsS -c $1 -H 'Content-Type: application/json' --data '$2' $api/auth/login")"
  login_csrf="$(json_value "$login_result" csrf_token)"
  [ -n "$login_csrf" ]
}

post_json() {
  run_app "curl -fsS -b $1 -H 'Content-Type: application/json' -H 'X-CSRF-Token: $2' --data '$3' $4"
}

admin_login='{"usuario":"secretaria","password":"Admin-test-2026"}'
professor_login='{"usuario":"profesor","password":"Professor-test-2026"}'
second_professor_login='{"usuario":"profesor2","password":"Professor2-test-2026"}'
admin_cookie=/tmp/integration-admin.cookies
professor_cookie=/tmp/integration-professor.cookies
second_professor_cookie=/tmp/integration-professor2.cookies
professor_csrf=''
reservation_id=''

cleanup() {
  if [ -n "$reservation_id" ]; then
    run_app "curl -sS -o /dev/null -b $professor_cookie -H 'X-CSRF-Token: $professor_csrf' -X DELETE $api/reservas/$reservation_id" || true
  fi
}
trap cleanup 0

login "$admin_cookie" "$admin_login"
admin_csrf="$login_csrf"
login "$professor_cookie" "$professor_login"
professor_csrf="$login_csrf"
login "$second_professor_cookie" "$second_professor_login"
second_professor_csrf="$login_csrf"

run_app "curl -fsS -b $admin_cookie $api/auth/me" | grep -q '"usuario":"secretaria"'
run_app "curl -fsS -b $professor_cookie $api/auth/me" | grep -q '"usuario":"profesor"'
run_app "curl -fsS -b $second_professor_cookie $api/auth/me" | grep -q '"usuario":"profesor2"'

locations="$(run_app "curl -fsS -b $admin_cookie $api/ubicaciones/")"
location_id="$(json_value "$locations" id)"
[ -n "$location_id" ]

create_equipo() {
  response="$(post_json "$admin_cookie" "$admin_csrf" "$1" "$api/equipos/")"
  json_value "$response" id
}

reservation_code="HTTP-R-$suffix"
loan_code="HTTP-L-$suffix"
forced_code="HTTP-F-$suffix"
reservation_equipo="$(create_equipo "{\"codigo\":\"$reservation_code\",\"nombre\":\"Equipo reserva HTTP\",\"tipo\":\"proyector\",\"ubicacion_id\":\"$location_id\",\"fijo_de_aula\":false}")"
loan_equipo="$(create_equipo "{\"codigo\":\"$loan_code\",\"nombre\":\"Equipo préstamo HTTP\",\"tipo\":\"proyector\",\"ubicacion_id\":\"$location_id\",\"fijo_de_aula\":false}")"
forced_equipo="$(create_equipo "{\"codigo\":\"$forced_code\",\"nombre\":\"Equipo cierre forzado HTTP\",\"tipo\":\"proyector\",\"ubicacion_id\":\"$location_id\",\"fijo_de_aula\":false}")"
[ -n "$reservation_equipo" ] && [ -n "$loan_equipo" ] && [ -n "$forced_equipo" ]

start="$(date -u -d '+2 hours' '+%Y-%m-%dT%H:%M:%SZ')"
end="$(date -u -d '+3 hours' '+%Y-%m-%dT%H:%M:%SZ')"
overlap_start="$(date -u -d '+2 hours 30 minutes' '+%Y-%m-%dT%H:%M:%SZ')"
overlap_end="$(date -u -d '+3 hours 30 minutes' '+%Y-%m-%dT%H:%M:%SZ')"
reservation_body="{\"recurso_id\":\"$reservation_equipo\",\"recurso_tipo\":\"equipo\",\"inicio\":\"$start\",\"fin\":\"$end\",\"tipo\":\"clase\",\"grupo\":\"HTTP-$suffix\"}"
reservation="$(post_json "$professor_cookie" "$professor_csrf" "$reservation_body" "$api/reservas/")"
reservation_id="$(json_value "$reservation" id)"
[ -n "$reservation_id" ]

overlap_body="{\"recurso_id\":\"$reservation_equipo\",\"recurso_tipo\":\"equipo\",\"inicio\":\"$overlap_start\",\"fin\":\"$overlap_end\",\"tipo\":\"clase\",\"grupo\":\"HTTP-conflicto-$suffix\"}"
conflict_status="$(run_app "curl -sS -o /tmp/integration-conflict.json -w '%{http_code}' -b $professor_cookie -H 'Content-Type: application/json' -H 'X-CSRF-Token: $professor_csrf' --data '$overlap_body' $api/reservas/")"
[ "$conflict_status" = 409 ]
run_app "grep -q 'RESERVATION_CONFLICT' /tmp/integration-conflict.json"

scan_body="{\"codigo\":\"$loan_code\",\"fin\":\"$end\"}"
loan_first="$(post_json "$professor_cookie" "$professor_csrf" "$scan_body" "$api/prestamos/escanear")"
loan_id="$(json_value "$loan_first" id)"
[ -n "$loan_id" ]
loan_second="$(post_json "$professor_cookie" "$professor_csrf" "$scan_body" "$api/prestamos/escanear")"
[ "$(json_value "$loan_second" id)" = "$loan_id" ]

# Consultas sincronizadas y protección IDOR de los nuevos endpoints.
run_app "curl -fsS -b $professor_cookie $api/prestamos/mios?limit=100" | grep -q "$loan_id"
run_app "curl -fsS -b $professor_cookie $api/prestamos/$loan_id" | grep -q "$loan_id"
run_app "curl -sS -o /dev/null -w '%{http_code}' -b $second_professor_cookie $api/prestamos/$loan_id" | grep -qx 403
run_app "curl -fsS -b $admin_cookie $api/prestamos/?estado=activo" | grep -q "$loan_id"
run_app "curl -fsS -b $professor_cookie $api/prestamos/$loan_id/historial" | grep -q 'prestamo_iniciado'

# IDOR: otro profesor no puede modificar ni devolver un préstamo ajeno.
run_app "curl -sS -o /dev/null -w '%{http_code}' -b $second_professor_cookie -H 'Content-Type: application/json' -H 'X-CSRF-Token: $second_professor_csrf' --data '{\"ubicacion_id\":\"$location_id\"}' -X PATCH $api/prestamos/$loan_id/ubicacion" | grep -qx 403
run_app "curl -sS -o /dev/null -w '%{http_code}' -b $second_professor_cookie -H 'X-CSRF-Token: $second_professor_csrf' -X POST $api/prestamos/$loan_id/devolver" | grep -qx 403

run_app "curl -fsS -o /dev/null -w '%{http_code}' -b $professor_cookie -H 'Content-Type: application/json' -H 'X-CSRF-Token: $professor_csrf' --data '{\"ubicacion_id\":\"$location_id\"}' -X PATCH $api/prestamos/$loan_id/ubicacion" | grep -qx 204
run_app "curl -fsS -o /dev/null -w '%{http_code}' -b $professor_cookie -H 'X-CSRF-Token: $professor_csrf' -X POST $api/prestamos/$loan_id/devolver" | grep -qx 204
# La segunda confirmación del profesor es conflicto, no un 500.
run_app "curl -sS -o /dev/null -w '%{http_code}' -b $professor_cookie -H 'X-CSRF-Token: $professor_csrf' -X POST $api/prestamos/$loan_id/devolver" | grep -qx 409
run_app "curl -fsS -b $admin_cookie $api/pendientes?limit=100" | grep -q "$loan_id"
run_app "curl -fsS -b $admin_cookie $api/pendientes/resumen" | grep -q 'pendiente_confirmacion'
run_app "curl -fsS -o /dev/null -w '%{http_code}' -b $admin_cookie -H 'X-CSRF-Token: $admin_csrf' -X POST $api/prestamos/$loan_id/confirmar-devolucion" | grep -qx 204
run_app "curl -sS -o /dev/null -w '%{http_code}' -b $admin_cookie -H 'X-CSRF-Token: $admin_csrf' -X POST $api/prestamos/$loan_id/confirmar-devolucion" | grep -qx 404

forced_scan="$(post_json "$professor_cookie" "$professor_csrf" "{\"codigo\":\"$forced_code\",\"fin\":\"$end\"}" "$api/prestamos/escanear")"
forced_loan_id="$(json_value "$forced_scan" id)"
[ -n "$forced_loan_id" ]
# Un cierre forzado solo es válido después de la hora límite más la gracia.
run_app "curl -sS -o /tmp/integration-forced.json -w '%{http_code}' -b $admin_cookie -H 'Content-Type: application/json' -H 'X-CSRF-Token: $admin_csrf' --data '{\"motivo\":\"Cierre forzado de integración\"}' -X POST $api/prestamos/$forced_loan_id/cierre-forzado" | grep -qx 409
run_app "grep -q 'CONFLICT' /tmp/integration-forced.json"

run_app "curl -fsS -o /dev/null -w '%{http_code}' -b $professor_cookie -H 'X-CSRF-Token: $professor_csrf' -X DELETE $api/reservas/$reservation_id" | grep -qx 204
reservation_id=''
run_app "curl -fsS -o /dev/null -w '%{http_code}' -b $admin_cookie -H 'X-CSRF-Token: $admin_csrf' -X POST $api/auth/logout" | grep -qx 204
run_app "curl -fsS -o /dev/null -w '%{http_code}' -b $professor_cookie -H 'X-CSRF-Token: $professor_csrf' -X POST $api/auth/logout" | grep -qx 204
run_app "curl -fsS -o /dev/null -w '%{http_code}' -b $second_professor_cookie -H 'X-CSRF-Token: $second_professor_csrf' -X POST $api/auth/logout" | grep -qx 204

echo 'HTTP integration authentication, reservation and loan flows: PASS'
