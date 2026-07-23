.PHONY: build run docker-up docker-down docker-build test

build:
	go build -o bin/api ./cmd/api

run:
	go run ./cmd/api

docker-db:
	docker compose -f docker-compose.dev.yaml up -d postgres redis

docker-up:
	docker compose -f docker-compose.dev.yaml up -d

docker-down:
	docker compose -f docker-compose.dev.yaml down

docker-build:
	docker compose -f docker-compose.dev.yaml build

docker-logs:
	docker compose -f docker-compose.dev.yaml logs -f

test:
	go test ./...

tidy:
	go mod tidy
