DATABASE_URL ?= postgres://marsgrid:marsgrid@localhost:5432/marsgrid?sslmode=disable

.PHONY: run test test-race test-integration migrate-up migrate-down docker-up docker-down lint

run:
	go run ./cmd/api

test:
	go test ./...

test-race:
	go test -race ./...

test-integration:
	TEST_DATABASE_URL='$(DATABASE_URL)' go test -tags=integration ./internal/storage/postgres

migrate-up:
	migrate -path migrations -database '$(DATABASE_URL)' up

migrate-down:
	migrate -path migrations -database '$(DATABASE_URL)' down 1

docker-up:
	docker compose up --build

docker-down:
	docker compose down

lint:
	go vet ./...

