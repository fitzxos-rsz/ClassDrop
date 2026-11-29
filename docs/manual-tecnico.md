# Manual técnico — ClassDrop

## Propósito

ClassDrop gestiona el préstamo de equipos audiovisuales: inventario, ubicaciones, kits, reservas, préstamos por clase, devoluciones, vencimientos e historial. La aplicación está diseñada para grupos pequeños o medianos y uso frecuente desde teléfono.

## Arquitectura

| Capa | Tecnología | Responsabilidad |
| --- | --- | --- |
| Interfaz | Vue 3, Vite, Vuetify | SPA adaptable, vistas por rol y actualización de datos. |
| API | Go, Fiber v3 | REST JSON bajo /api/v1, reglas de negocio y autorización. |
| Datos | PostgreSQL 16, pgx, Goose | Persistencia relacional, vistas, restricciones y migraciones. |
| Sesiones | Redis 7 | Sesiones de cookie y eventos de actualización. |
| Contenedores | Docker Compose | Desarrollo y despliegue local protegido. |

La API sigue la cadena HTTP → handler → service → repository → PostgreSQL. Los handlers atienden HTTP; los servicios aplican reglas y transacciones; los repositorios usan consultas parametrizadas.

## Estructura del repositorio

    backend/
      cmd/                 API y ejecutable de migraciones
      config/              carga y validación de entorno
      database/migrations/ migraciones Goose
      domain/              entidades, estados y errores
      handler/             controladores HTTP
      middleware/          sesión, permisos, CSRF, seguridad y errores
      repository/          acceso a PostgreSQL
      service/             reglas y transacciones
      router/router.go     rutas API
    frontend/              Vue 3 + Vuetify
    docker/                inicialización de PostgreSQL y Nginx de desarrollo
    docs/                  documentación
    docker-compose.yml     desarrollo
    docker-compose.production.yml  despliegue local protegido

## Desarrollo local

### Requisitos

- Docker Compose.
- Go y Yarn cuando se use el modo de desarrollo del frontend.
- Archivo .env local basado en .env.example. No se versiona.

### Arranque

    docker compose up -d --build
    curl http://localhost:8080/api/v1/health

La respuesta esperada incluye status: ok y estados saludables de PostgreSQL y Redis. El servicio migrate debe terminar con Exited (0): aplica migraciones y no permanece ejecutándose.

La aplicación completa se abre en http://localhost:8080. Para recarga rápida del frontend:

    make frontend-dev

Vite abre http://localhost:5173 y reenvía /api a la API.

| Servicio | Interno | Host por defecto |
| --- | ---: | ---: |
| Aplicación/Nginx | 80/8080 | 8080 |
| PostgreSQL | 5432 | 5433 |
| Redis | 6379 | 6381 |

Los puertos externos de desarrollo se cambian con DEV_APP_HOST_PORT, DEV_POSTGRES_HOST_PORT y DEV_REDIS_HOST_PORT.

Para detener sin perder datos:

    docker compose down

No ejecute docker compose down -v salvo que desee borrar deliberadamente los volúmenes locales.

## Despliegue local protegido

docker-compose.production.yml no publica PostgreSQL ni Redis. Sólo la API se publica mediante APP_HOST_PORT; los servicios de datos viven en una red Docker interna.

La configuración usa archivos de secretos externos al repositorio para:

1. Contraseña del usuario de migraciones.
2. Contraseña del usuario de aplicación.
3. Contraseña de Redis.
4. Usuario inicial de Superadministrador.
5. Contraseña inicial de Superadministrador.

Use .env.production.example como base y siga [despliegue-local-seguro.md](despliegue-local-seguro.md). El inicio es:

    docker compose --env-file .env.production -f docker-compose.production.yml up -d --build

Redis exige contraseña en este modo y su healthcheck se autentica. PostgreSQL usa una cuenta de migración con DDL y una cuenta de aplicación con permisos mínimos. La imagen se ejecuta como usuario no root e incluye frontend/dist.

SESSION_COOKIE_SECURE se mantiene activo. Si en el futuro se expone fuera del equipo, debe colocarse TLS frente a la aplicación; el proyecto no instala un proxy HTTPS en este momento.

## Configuración

| Grupo | Variables destacadas |
| --- | --- |
| Aplicación | APP_ENV, APP_PORT, APP_BODY_LIMIT, APP_CORS_ORIGIN, FRONT_URL |
| Sesiones | SESSION_IDLE_TIMEOUT, SESSION_ABSOLUTE_TIMEOUT, SESSION_COOKIE_SECURE |
| PostgreSQL | DB_HOST, DB_PORT, DB_NAME, DB_USER, DB_PASSWORD o DB_PASSWORD_FILE, DB_SSLMODE |
| Redis | REDIS_HOST, REDIS_PORT, REDIS_PASSWORD o REDIS_PASSWORD_FILE |
| Operación | MAX_ACTIVE_RESERVATIONS, VENCIMIENTO_GRACIA_MIN |
| Bootstrap | SUPERADMIN_USERNAME/FILE y SUPERADMIN_PASSWORD/FILE |

Nunca guarde secretos, contraseñas, cookies o tokens en Git, documentos versionados ni registros de soporte.

## Dominio y estados

- Estados físicos: disponible, en_uso, pendiente_confirmacion, mantenimiento, extraviado y baja.
- Reservado es un estado calculado a partir de reservas futuras, no un estado físico.
- Un equipo fijo de aula no se presta ni reserva.
- Una reserva usa fecha, hora de inicio y hora de fin; los traslapes se rechazan.
- Un kit se presta como una unidad y bloquea sus componentes.
- El préstamo vence después de la hora fin más VENCIMIENTO_GRACIA_MIN.
- Una reserva vigente de otra persona bloquea el préstamo directo.
- La devolución administrativa devuelve el equipo a su ubicación de origen.
- Historial y movimientos son inmutables.

Ciclo de un préstamo:

1. El docente escanea o solicita el recurso y registra la hora límite.
2. Puede actualizar su ubicación durante el uso.
3. Solicita la devolución.
4. Secretaría confirma físicamente la devolución y el recurso vuelve a disponible.
5. Sólo un préstamo activo vencido admite cierre forzado con motivo.

## API y autorización

La API vive bajo /api/v1 y devuelve errores JSON:

    {"code":"CODIGO","message":"Mensaje seguro"}

Las únicas rutas públicas deliberadas son GET /health, POST /auth/login y POST /auth/logout. Catálogo, QR, préstamos, reservas, usuarios, historial y notificaciones exigen sesión válida. La autorización se comprueba en el backend, junto con permiso y propiedad del recurso.

| Grupo | Ejemplos | Acceso |
| --- | --- | --- |
| Autenticación | /auth/login, /auth/me, /auth/cambiar-password | Según sesión |
| Cuentas | /usuarios, /roles | Superadministración |
| Inventario | /equipos, /kits, /ubicaciones | Consulta autenticada; gestión con permiso |
| Reservas | /reservas, /reservas/mias | Propietario o gestión autorizada |
| Préstamos | /prestamos/escanear, /prestamos/mios, /prestamos/:id | Propietario o gestión autorizada |
| Pendientes | /pendientes, /notificaciones/secretaria | Secretaría autorizada |

Toda mutación autenticada exige X-CSRF-Token. El token se recibe al iniciar sesión. Para el contrato detallado consulte openapi.yaml y la documentación por recurso en docs/.

## Seguridad

- Contraseñas con Argon2id, sal aleatoria y comparación de tiempo constante.
- Cookie HttpOnly y SameSite=Lax; expiración inactiva y absoluta.
- Regeneración de sesión al login e invalidación por cambio de contraseña, rol o desactivación.
- CSRF para operaciones de cambio de estado.
- Límite global y límite específico al inicio de sesión.
- CSP y cabeceras de seguridad según el entorno.
- Validación de entrada, consultas parametrizadas y errores seguros.
- La cuenta inicial de Superadministrador no puede desactivarse ni perder su rol. Su contraseña puede cambiarse desde Mi perfil y no se reescribe en reinicios.

## Actualización en tiempo real

La interfaz usa sondeo periódico para refrescar información. Secretaría puede recibir Server-Sent Events en /api/v1/notificaciones/secretaria; si la conexión no está disponible, el sondeo conserva la información actualizada. Consulte [actualizacion-en-vivo.md](actualizacion-en-vivo.md).

## Operación y diagnóstico

| Situación | Acción |
| --- | --- |
| La API no responde | docker compose ps; después docker compose logs app |
| migrate aparece detenido | Correcto sólo si muestra Exited (0) |
| Error de migración | docker compose logs migrate |
| No hay sesión | Revisar usuario activo, contraseña, cookie y hora del sistema |
| Redis falla en producción | Confirmar REDIS_PASSWORD_FILE y permisos de lectura |
| Cambio no aparece | Revisar /api/v1/health; el sondeo debe recuperarlo |

Los registros se siguen con:

    docker compose logs -f app

## Verificación antes de entrega

    go test ./...
    go vet ./...
    yarn --cwd frontend build
    curl http://localhost:8080/api/v1/health

Además del arranque con secretos, pruebe cada rol y ejecute las pruebas de integración disponibles:

    make integration-up
    make integration-test
    make integration-http

## Control documental

| Campo | Valor |
| --- | --- |
| Documento | Manual técnico de ClassDrop |
| Versión | 1.0 |
| Estado | Entrega académica |
| Fecha de revisión | 29 de noviembre de 2026 |
| Audiencia | Desarrollo, soporte, evaluación y administración técnica |
| Fuente de verdad | Código versionado, migraciones y configuración del repositorio |

### Índice rápido

1. Arquitectura y componentes.
2. Instalación de desarrollo.
3. Despliegue local protegido.
4. Datos, reglas y API.
5. Seguridad.
6. Operación, respaldo y recuperación.
7. Calidad y pruebas.

## Diagramas de referencia

### Componentes

```mermaid
flowchart LR
  U[Docente / Secretaría / Superadministrador] --> F[Vue 3 + Vuetify]
  F -->|REST JSON y cookie HttpOnly| A[Go + Fiber]
  A -->|pgx y consultas parametrizadas| P[(PostgreSQL)]
  A -->|sesiones y eventos| R[(Redis)]
  M[Migraciones Goose] -->|DDL| P
  A -->|SSE para Secretaría| F
```

### Entidades principales

```mermaid
erDiagram
  USUARIOS ||--o{ USUARIO_ROL : tiene
  ROLES ||--o{ USUARIO_ROL : asigna
  ROLES ||--o{ ROL_PERMISO : concede
  PERMISOS ||--o{ ROL_PERMISO : define
  UBICACIONES ||--o{ EQUIPOS : origen
  EQUIPOS ||--o{ RESERVAS : reserva
  USUARIOS ||--o{ RESERVAS : crea
  EQUIPOS ||--o{ PRESTAMOS : recurso
  USUARIOS ||--o{ PRESTAMOS : responsable
  PRESTAMOS ||--o{ MOVIMIENTOS : registra
  KITS ||--o{ KIT_EQUIPO : contiene
  EQUIPOS ||--o{ KIT_EQUIPO : integra
```

### Secuencia de devolución

```mermaid
sequenceDiagram
  participant D as Docente
  participant A as API
  participant S as Secretaría
  participant P as PostgreSQL
  D->>A: Solicita devolución
  A->>P: Estado pendiente_confirmacion + movimiento
  S->>A: Confirma devolución
  A->>P: Cierra préstamo, restaura ubicación de origen
  A-->>S: Recurso disponible
  A-->>D: Historial actualizado
```

## Catálogo de endpoints

Las rutas usan el prefijo /api/v1. Las rutas no públicas requieren cookie de sesión; las que modifican datos también requieren X-CSRF-Token.

| Recurso | Operaciones disponibles |
| --- | --- |
| Health | GET /health |
| Auth | POST /auth/login, POST /auth/logout, GET /auth/me, POST /auth/cambiar-password |
| Usuarios | POST y GET /usuarios, PATCH /usuarios/:id, PATCH /usuarios/:id/activo, PATCH /usuarios/:id/password, PUT /usuarios/:id/roles |
| Roles | GET y POST /roles, PUT /roles/:id |
| Ubicaciones | GET y POST /ubicaciones |
| Equipos | GET y POST /equipos, GET /equipos/por-codigo/:codigo, GET /equipos/:id/qr.png, PATCH /equipos/:id, PATCH /equipos/:id/estado |
| Kits | POST /kits |
| Reservas | POST y GET /reservas, GET /reservas/mias, DELETE /reservas/:id, GET /equipos/:id/disponibilidad |
| Préstamos | GET /prestamos, GET /prestamos/mios, GET /prestamos/:id, GET /prestamos/:id/historial, POST /prestamos/escanear, PATCH /prestamos/:id/ubicacion, POST /prestamos/:id/devolver, POST /prestamos/:id/confirmar-devolucion, POST /prestamos/:id/cierre-forzado |
| Seguimiento | GET /pendientes, GET /pendientes/resumen, GET /notificaciones/secretaria, GET /equipos/:id/historial |

Los códigos esperados son 400 para entrada inválida, 401 sin sesión, 403 sin permiso, 404 cuando el recurso no existe, 409 ante conflictos de operación y 429 por límite de solicitudes. Un 500 no debe utilizarse para conflictos previsibles de negocio.

## Migraciones y cambios de esquema

Las migraciones viven en backend/database/migrations y se aplican en orden con Goose. No edite una migración que ya alcanzó un entorno con datos: agregue una nueva migración con secciones Up y Down.

Procedimiento recomendado:

1. Cree respaldo antes de cualquier actualización.
2. Construya la nueva imagen.
3. Inicie Compose; migrate se ejecutará antes de app.
4. Verifique que migrate termine con código 0.
5. Consulte la salud de API y realice una prueba funcional por rol.
6. Si falla una migración, lea sus logs; no modifique tablas manualmente para “forzar” la versión.

## Respaldo y restauración

Un respaldo es obligatorio antes de actualizar un entorno con uso real.

### Respaldo lógico

El repositorio dispone de scripts/backup-postgres.sh y de la tarea make backup. Ejecute el respaldo desde un host autorizado y guárdelo fuera del directorio de trabajo y de Git.

### Restauración controlada

1. Detenga solamente la aplicación que consume la base.
2. Restaure el respaldo en una base aislada o volumen de recuperación.
3. Verifique tablas, usuarios, roles, movimientos y versión de Goose.
4. Arranque la aplicación contra la base recuperada.
5. Compruebe health, inicio de sesión y consulta de historial.
6. Documente fecha, responsable y resultado del simulacro.

Nunca pruebe una restauración sobre la única base activa sin un respaldo validado.

## Matriz de pruebas de aceptación

| Caso | Resultado esperado |
| --- | --- |
| Anónimo consulta inventario | 401; no se expone información operativa. |
| Docente pide equipo fijo | Rechazado. |
| Docente pide equipo con reserva ajena vigente | Rechazado con conflicto. |
| Préstamo sin reserva supera hora límite | Visible como vencido. |
| Dos solicitudes sobre componentes de un kit | Sólo una puede completar la operación. |
| Docente accede a préstamo ajeno | Rechazado por propiedad/permiso. |
| Doble confirmación de devolución | La segunda operación se rechaza. |
| Cierre forzado no vencido o finalizado | Rechazado. |
| Cambio de contraseña | Sesiones anteriores quedan invalidadas. |
| Cuenta inicial | No se desactiva ni pierde su rol. |

## Capturas y evidencia visual sugerida

Para la entrega académica se recomienda anexar capturas sin nombres reales, contraseñas, cookies ni códigos de inventario sensibles. Identifique cada imagen con fecha y versión:

- T-01: Pantalla de inicio de sesión.
- T-02: Panel Docente y consulta de disponibilidad.
- T-03: Escaneo/solicitud por QR.
- T-04: Panel de Secretaría con préstamo pendiente.
- T-05: Inventario con responsable y ubicación.
- T-06: Panel Superadministrador y gestión de cuentas.
- T-07: Resultado saludable de /api/v1/health.
- T-08: Estado de contenedores, donde migrate aparezca Exited (0).
