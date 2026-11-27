# Build stage
FROM golang:1.26-alpine@sha256:3082400e369fa24d5fc60bca20edab3f6d604e0c5a690ec66b295eff4dd87ade AS builder

WORKDIR /app

# Instalar certificados CA necesarios para llamadas TLS salientes
RUN apk add --no-cache ca-certificates tzdata

# Copiar dependencias de Go desde la raíz
COPY go.mod go.sum ./
RUN go mod download

# Copiar código fuente
COPY . .

# Compilar binario estático optimizado desde ./backend/cmd
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o /app/bin/api ./backend/cmd
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o /app/bin/migrate ./backend/cmd/migrate

# El frontend se compila en una etapa independiente y sólo su dist llega a producción.
FROM node:22-alpine AS frontend-builder
WORKDIR /app
COPY frontend/package.json frontend/yarn.lock ./frontend/
RUN corepack enable && yarn --cwd frontend install --frozen-lockfile
COPY frontend ./frontend
RUN yarn --cwd frontend build

# Final runtime stage (mínima y segura)
FROM alpine:3.24.2@sha256:294b683cb724975bec92580e1e685676bd4b50bda910ddb8c51d4cabeaec77e6

# Crear usuario y grupo sin privilegios
RUN addgroup -g 10001 -S appgroup && \
    adduser -u 10001 -S appuser -G appgroup

# Instalar dependencias esenciales de ejecución
RUN apk add --no-cache ca-certificates tzdata curl

WORKDIR /app

# Copiar binario compilado desde el builder
COPY --from=builder --chown=appuser:appgroup /app/bin/api /app/api
COPY --from=builder --chown=appuser:appgroup /app/bin/migrate /app/migrate
COPY --from=builder --chown=appuser:appgroup /app/backend/database/migrations /app/backend/database/migrations
COPY --from=frontend-builder --chown=appuser:appgroup /app/frontend/dist /app/frontend/dist
COPY --chown=appuser:appgroup backend/docker-entrypoint.sh /app/docker-entrypoint.sh
RUN chmod 0555 /app/docker-entrypoint.sh

# Usar usuario no-root por seguridad (OWASP)
USER appuser:appgroup

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 CMD curl -fsS http://localhost:8080/api/v1/health || exit 1
ENTRYPOINT ["/app/docker-entrypoint.sh"]
CMD ["/app/api"]
