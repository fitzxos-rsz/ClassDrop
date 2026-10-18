# Build stage
FROM golang:alpine AS builder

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

# Final runtime stage (mínima y segura)
FROM alpine:latest

# Crear usuario y grupo sin privilegios
RUN addgroup -g 10001 -S appgroup && \
    adduser -u 10001 -S appuser -G appgroup

# Instalar dependencias esenciales de ejecución
RUN apk add --no-cache ca-certificates tzdata curl

WORKDIR /app

# Copiar binario compilado desde el builder
COPY --from=builder --chown=appuser:appgroup /app/bin/api /app/api

# Usar usuario no-root por seguridad (OWASP)
USER appuser:appgroup

EXPOSE 8080

ENTRYPOINT ["/app/api"]
