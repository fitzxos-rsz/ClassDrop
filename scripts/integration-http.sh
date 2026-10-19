#!/bin/sh
set -eu

compose='docker compose -f docker-compose.integration.yml'
login_body='{"email":"profesor.integration@test.local","password":"Professor-test-2026"}'

# La app incluye curl y comparte su red interna; no se publican puertos de prueba.
result="$($compose exec -T app sh -c "curl -fsS -c /tmp/integration.cookies -H 'Content-Type: application/json' --data '$login_body' http://localhost:8080/api/v1/auth/login")"
csrf="$(printf '%s' "$result" | sed -n 's/.*"csrf_token":"\([^"]*\)".*/\1/p')"
[ -n "$csrf" ]
$compose exec -T app sh -c "curl -fsS -b /tmp/integration.cookies http://localhost:8080/api/v1/auth/me" | grep -q 'profesor.integration@test.local'
$compose exec -T app sh -c "curl -fsS -b /tmp/integration.cookies -H 'X-CSRF-Token: $csrf' -X POST http://localhost:8080/api/v1/auth/logout" >/dev/null
echo 'HTTP integration authentication flow: PASS'
