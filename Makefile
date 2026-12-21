SWAG_VERSION := v1.16.6
# The dev stack lives in dev/. Pass the root .env explicitly (if present),
# compose would otherwise look for it next to the compose file.
COMPOSE := docker compose -f dev/docker-compose.yml $(if $(wildcard .env),--env-file .env)

.PHONY: up down generate lint test backend website

## up: start the whole stack (app on :3000, grafana on :3001)
up:
	$(COMPOSE) up --build -d

down:
	$(COMPOSE) down

## generate: regenerate sqlc queries and the OpenAPI spec
generate:
	sqlc generate
	go run github.com/swaggo/swag/cmd/swag@$(SWAG_VERSION) fmt
	go run github.com/swaggo/swag/cmd/swag@$(SWAG_VERSION) init -d cmd/narfy,internal -g main.go -o api/openapi --parseInternal --parseDependencyLevel 1 --outputTypes go,json,yaml

lint:
	golangci-lint run ./...
	cd website && npm run lint && npm run format:check && npm run typecheck

test:
	go test ./...
	cd website && npm test

## backend: run the API natively with dev login, data in ./narfy.db
# Target variables instead of an inline env prefix, so it also runs under cmd.exe.
backend: export DATABASE_PATH := narfy.db
backend: export DEV_LOGIN_ENABLED := true
backend: export LOG_FORMAT := text
backend: export PUBLIC_URL := http://localhost:5173
backend:
	go run ./cmd/narfy

## website: vite dev server with hot reload, proxies /api to :8080
website:
	cd website && npm run dev
