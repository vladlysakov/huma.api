include configs/postgres.env

POSTGRES_URI = "postgresql://$(POSTGRESQL_USERNAME):$(POSTGRESQL_PASSWORD)@$(POSTGRESQL_HOST):$(POSTGRESQL_PORT)/$(POSTGRESQL_DATABASE)?sslmode=disable"

COMPOSE_FILE := docker/docker-compose.yaml
COMPOSE := docker compose --env-file configs/postgres.env -f $(COMPOSE_FILE)

.PHONY:dev-up
dev-up:
	APP_ENV=develop $(COMPOSE) --profile develop up -d

.PHONY:dev-down
dev-down:
	$(COMPOSE) down

# This command should be called as make add-migration name=new_migration
.PHONY: add-migration
add-migration:
	migrate create -ext sql -dir ./migrations -seq $(name)

.PHONY: seed
seed: dev-up
	APP_ENV=develop $(COMPOSE) --profile develop run --rm seed

.PHONY: sqlc-gen
sqlc-gen:
	sqlc generate

.PHONY: deps
deps:
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.4.0

.PHONY: fmt
fmt:
	golangci-lint run --fix
	go fmt ./...
	go mod tidy

.PHONY: lint
lint: deps
	golangci-lint run

.PHONY: test
test:
	go test ./... -race -count=1