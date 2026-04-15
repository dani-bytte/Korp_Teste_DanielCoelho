ifneq (,$(wildcard .env))
include .env
export
endif

.PHONY: migrate-up migrate-down migrate-status
.PHONY: migrate-up-estoque migrate-up-faturamento
.PHONY: migrate-down-estoque migrate-down-faturamento
.PHONY: migrate-status-estoque migrate-status-faturamento
.PHONY: sqlc-generate sqlc-generate-estoque sqlc-generate-faturamento
.PHONY: build build-estoque build-faturamento
.PHONY: run-estoque run-faturamento
.PHONY: test test-quick test-estoque test-faturamento test-all
.PHONY: test-unit-estoque test-unit-faturamento
.PHONY: test-api-estoque test-api-faturamento
.PHONY: test-integration test-integration-estoque test-integration-faturamento

migrate-up: migrate-up-estoque migrate-up-faturamento

migrate-down: migrate-down-faturamento migrate-down-estoque

migrate-status: migrate-status-estoque migrate-status-faturamento

migrate-up-estoque:
	go run github.com/pressly/goose/v3/cmd/goose@latest -dir db/estoque/migrations postgres "$(ESTOQUE_DB_DSN)" up

migrate-up-faturamento:
	go run github.com/pressly/goose/v3/cmd/goose@latest -dir db/faturamento/migrations postgres "$(FATURAMENTO_DB_DSN)" up

migrate-down-estoque:
	go run github.com/pressly/goose/v3/cmd/goose@latest -dir db/estoque/migrations postgres "$(ESTOQUE_DB_DSN)" down

migrate-down-faturamento:
	go run github.com/pressly/goose/v3/cmd/goose@latest -dir db/faturamento/migrations postgres "$(FATURAMENTO_DB_DSN)" down

migrate-status-estoque:
	go run github.com/pressly/goose/v3/cmd/goose@latest -dir db/estoque/migrations postgres "$(ESTOQUE_DB_DSN)" status

migrate-status-faturamento:
	go run github.com/pressly/goose/v3/cmd/goose@latest -dir db/faturamento/migrations postgres "$(FATURAMENTO_DB_DSN)" status

sqlc-generate: sqlc-generate-estoque sqlc-generate-faturamento

sqlc-generate-estoque:
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@latest generate -f db/estoque/sqlc.yaml

sqlc-generate-faturamento:
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@latest generate -f db/faturamento/sqlc.yaml

build: build-estoque build-faturamento

build-estoque:
	cd estoque-service && go build ./...

build-faturamento:
	cd faturamento-service && go build ./...

run-estoque:
	cd estoque-service && go run ./cmd/server

run-faturamento:
	cd faturamento-service && go run ./cmd/server

test: test-quick test-integration

test-quick: test-unit-estoque test-api-estoque test-unit-faturamento test-api-faturamento

test-estoque:
	cd estoque-service && go test ./tests/unit/... && go test ./tests/api/...

test-faturamento:
	cd faturamento-service && go test ./tests/unit/... && go test ./tests/api/...

test-unit-estoque:
	cd estoque-service && go test ./tests/unit/...

test-api-estoque:
	cd estoque-service && go test ./tests/api/...

test-unit-faturamento:
	cd faturamento-service && go test ./tests/unit/...

test-api-faturamento:
	cd faturamento-service && go test ./tests/api/...

test-integration: test-integration-estoque test-integration-faturamento

test-integration-estoque:
	docker compose -f ../infra/docker-compose.yml run --rm -T -e RUN_INTEGRATION=1 estoque-service sh -c "go test -v ./tests/integration/..."

test-integration-faturamento:
	docker compose -f ../infra/docker-compose.yml run --rm -T -e RUN_INTEGRATION=1 faturamento-service sh -c "go test -v ./tests/integration/..."

test-all: test
