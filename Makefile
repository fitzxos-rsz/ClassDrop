.PHONY: build run test integration-test vet docker-up docker-down docker-logs health clean

APP_NAME=plataforma-web
BIN_DIR=bin

build:
	@echo "Compilando binario..."
	@go build -o $(BIN_DIR)/api ./backend/cmd

run: build
	@echo "Ejecutando aplicación localmente..."
	@./$(BIN_DIR)/api

test:
	@echo "Ejecutando pruebas unitarias..."
	@go test -v -race ./...

integration-test:
	@echo "Ejecutando integración contra PostgreSQL y Redis reales..."
	@RUN_INTEGRATION=1 go test -tags=integration -v ./backend/database

vet:
	@echo "Ejecutando go vet..."
	@go vet ./...

docker-up:
	@echo "Levantando servicios en Docker Compose..."
	@docker compose up -d --build

docker-down:
	@echo "Deteniendo servicios en Docker Compose..."
	@docker compose down

docker-logs:
	@docker compose logs -f

health:
	@echo "Verificando endpoint de salud..."
	@curl -i http://localhost:8080/api/v1/health

clean:
	@rm -rf $(BIN_DIR)
