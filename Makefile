build:
	go build -o bin/balance-service ./cmd

run:
	go run ./cmd

compose-up:
	docker-compose up -d

compose-down:
	docker-compose down

migrate-up:
	goose -dir migration/balance postgres "postgres://db:db@localhost:5432/db?sslmode=disable" up

migrate-down:
	goose -dir migration/balance postgres "postgres://db:db@localhost:5432/db?sslmode=disable" down

.PHONY: build run compose-up compose-down migrate-up migrate-down


