# Build stage
FROM golang:1.26-alpine AS builder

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

# Final runtime stage (mínima y segura)
FROM alpine:3.21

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
COPY --chown=appuser:appgroup backend/docker-entrypoint.sh /app/docker-entrypoint.sh
RUN chmod 0555 /app/docker-entrypoint.sh

# Usar usuario no-root por seguridad (OWASP)
USER appuser:appgroup

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 CMD curl -fsS http://localhost:8080/api/v1/health || exit 1
ENTRYPOINT ["/app/docker-entrypoint.sh"]
CMD ["/app/api"]
