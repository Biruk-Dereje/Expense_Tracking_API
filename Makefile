include .env

.PHONY: migrate-up migrate-down migrate-create migrate-version lint swagger sqlc

export POSTGRES_DB POSTGRES_USER POSTGRES_PASSWORD

MIGRATIONS_DIR := internal/constant/query/schemas
DB_HOST ?= localhost
DB_PORT ?= 5432

DB_URL = postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(POSTGRES_DB)?sslmode=disable

migrate-up:
	@test -n "$(POSTGRES_DB)" || (echo "POSTGRES_DB is missing"; exit 1)
	@test -n "$(POSTGRES_USER)" || (echo "POSTGRES_USER is missing"; exit 1)
	@test -n "$(POSTGRES_PASSWORD)" || (echo "POSTGRES_PASSWORD is missing"; exit 1)
	@echo "Applying database migrations..."
	@migrate -path "$(MIGRATIONS_DIR)" -database "$(DB_URL)" up

migrate-version:
	@migrate -path "$(MIGRATIONS_DIR)" -database "$(DB_URL)" version

migrate-down:
	@test -n "$(POSTGRES_DB)" || (echo "POSTGRES_DB is missing"; exit 1)
	@echo "Rolling back database migrations..."
	@migrate -path "$(MIGRATIONS_DIR)" -database "$(DB_URL)" down

migrate-create:
	migrate create -ext sql -dir "$(MIGRATIONS_DIR)" -tz "UTC" $(name)
lint:
	- golangci-lint run --timeout 5m --verbose

swagger:
	-swag fmt && swag init -g cmd/main.go
sqlc:
	cd ./config && sqlc generate

.PHONY: migrate-force

migrate-force:
	@test -n "$(version)" || (echo "Specify version"; exit 1)
	@echo "Resetting migration version to $(version)..."
	@migrate -path "$(MIGRATIONS_DIR)" -database "$(DB_URL)" force "$(version)"