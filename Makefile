.PHONY: build run test integration-test integration-http integration-up integration-down vet openapi-lint prod-config backup docker-up docker-down docker-logs frontend-dev health clean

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

integration-up:
	@docker compose -f docker-compose.integration.yml up -d --build

integration-down:
	@docker compose -f docker-compose.integration.yml down -v

integration-http:
	@sh scripts/integration-http.sh

vet:
	@echo "Ejecutando go vet..."
	@go vet ./...

openapi-lint:
	@docker run --rm -v "$(CURDIR)/openapi.yaml:/spec/openapi.yaml:ro" -v "$(CURDIR)/redocly.yaml:/spec/redocly.yaml:ro" redocly/cli:1.27.0 lint /spec/openapi.yaml --config /spec/redocly.yaml

prod-config:
	@docker compose -f docker-compose.prod.yml config >/dev/null

backup:
	@sh scripts/backup-postgres.sh

docker-up:
	@echo "Levantando servicios en Docker Compose..."
	@docker compose up -d --build

docker-down:
	@echo "Deteniendo servicios en Docker Compose..."
	@docker compose down

docker-logs:
	@docker compose logs -f

frontend-dev:
	@yarn --cwd frontend dev

health:
	@echo "Verificando endpoint de salud..."
	@curl -i http://localhost:8080/api/v1/health

clean:
	@rm -rf $(BIN_DIR)
