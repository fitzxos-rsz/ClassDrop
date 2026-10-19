# Autenticación y sesiones

La API usa una cookie de sesión HttpOnly almacenada en Redis. Todas las respuestas de error conservan la forma `{ "code", "message" }`.

| Método y ruta | Protección | Respuesta exitosa |
|---|---|---|
| `POST /api/v1/auth/login` | límite de 5 intentos por IP en 15 min | `200`, usuario y `csrf_token` |
| `POST /api/v1/auth/logout` | cookie + `X-CSRF-Token` | `204` |
| `GET /api/v1/auth/me` | cookie válida | `200`, usuario, roles y permisos |
| `POST /api/v1/auth/cambiar-password` | cookie + `X-CSRF-Token` | `204` |

## Ejemplos

```json
POST /api/v1/auth/login
{"email":"ana@universidad.mx","password":"una contraseña larga"}

200 OK
{"usuario":{"id":"…","nombre":"Ana","email":"ana@universidad.mx","roles":["Profesor"],"permisos":["crear_reserva"],"password_temporal":true},"csrf_token":"…","requiere_cambio_password":true}
```

```json
POST /api/v1/auth/cambiar-password
X-CSRF-Token: <token recibido al iniciar sesión>
{"password":"otra contraseña larga y única"}
```

Códigos relevantes: `BAD_REQUEST` (400), `UNAUTHORIZED` (401; credenciales o sesión no válidas), `FORBIDDEN` (403; CSRF o permiso insuficiente) y `TOO_MANY_REQUESTS` (429).

## Seguridad

- Argon2id (`m=64 MiB`, `t=3`, `p=2`), sal aleatoria y comparación en tiempo constante reducen exposición de contraseñas y ataques offline.
- La política permite frases de contraseña de 12–128 caracteres y rechaza una lista corta de claves muy comunes; no impone composición artificial.
- Se rota el identificador tras iniciar sesión. Las sesiones expiran por inactividad y por duración absoluta. Cambiar roles o desactivar una cuenta incrementa su versión de sesión; una cookie anterior se rechaza y elimina en la siguiente petición.
- El token CSRF aleatorio vive en la sesión, se entrega en la respuesta de login y se exige en toda operación autenticada que cambia estado. `SameSite=Lax` añade defensa adicional.
- El límite de login, errores genéricos y eventos estructurados sin contraseñas, cookies ni tokens dificultan fuerza bruta y enumeración de cuentas.

No cubre una sesión robada desde un equipo ya comprometido, XSS en el frontend, TLS terminado incorrectamente ni rate limiting distribuido si se despliegan varias instancias sin un limitador compartido. Producción debe terminar TLS y establecer `SESSION_COOKIE_SECURE=true`.

## Frontend Vue en desarrollo

La opción preferida es configurar Vite para hacer proxy de `/api` al backend. Si se usa un origen diferente, el backend debe tener `APP_CORS_ORIGIN` con el origen exacto del frontend (nunca `*`) y el cliente debe incluir credenciales y el token anti-CSRF guardado solo en memoria:

```js
const login = await fetch('/api/v1/auth/login', {
  method: 'POST', credentials: 'include',
  headers: {'Content-Type': 'application/json'},
  body: JSON.stringify({email, password}),
})
const { csrf_token } = await login.json()
await fetch('/api/v1/auth/cambiar-password', {
  method: 'POST', credentials: 'include',
  headers: {'Content-Type': 'application/json', 'X-CSRF-Token': csrf_token},
  body: JSON.stringify({password}),
})
```
