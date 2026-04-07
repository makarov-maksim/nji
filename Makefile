.PHONY: build build-server build-cli test lint dev migrate-up migrate-down docker-up docker-down clean

BINARY_SERVER=bin/nji-server
BINARY_CLI=bin/nji
GO=go
GOFLAGS=-trimpath
LDFLAGS=-s -w

## Сборка

build: build-server build-cli

build-server:
	$(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(BINARY_SERVER) ./cmd/server

build-cli:
	$(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(BINARY_CLI) ./cmd/cli

## Тестирование и линтинг

test:
	$(GO) test ./... -v -race -count=1

lint:
	golangci-lint run ./...

## Разработка

dev:
	$(GO) run ./cmd/server

## Миграции

migrate-up:
	goose -dir internal/repository/migrations postgres "$$NJI_DATABASE_URL" up

migrate-down:
	goose -dir internal/repository/migrations postgres "$$NJI_DATABASE_URL" down

## Docker

docker-up:
	docker compose -f deploy/docker-compose.yml up -d

docker-down:
	docker compose -f deploy/docker-compose.yml down

## Очистка

clean:
	rm -rf bin/
