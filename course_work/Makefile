APP_NAME=job-platform-api

.PHONY: up down run build docker-build docker-up docker-down migrate-up migrate-down seed-dev test test-integration

up:
	docker compose up -d postgres

down:
	docker compose down

run:
	go run ./cmd/api

build:
	go build ./cmd/api
	go build ./cmd/migrate

docker-build:
	docker compose build api

docker-up:
	docker compose up -d postgres api

docker-down:
	docker compose down

migrate-up:
	go run ./cmd/migrate -direction up

migrate-down:
	go run ./cmd/migrate -direction down -steps 1

seed-dev:
	docker compose exec -T postgres psql -U job_platform -d job_platform < seeds/dev.sql

test:
	go test ./...

test-integration:
	@test -n "$$TEST_DATABASE_URL" || (echo "TEST_DATABASE_URL is required, for example postgres://job_platform:job_platform@localhost:5432/job_platform?sslmode=disable"; exit 1)
	MIGRATIONS_DIR=$(CURDIR)/migrations go test ./internal/transport/http -count=1
