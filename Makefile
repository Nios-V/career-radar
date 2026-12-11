.PHONY: dev db test test-short lint sqlc build up down

DATABASE_URL ?= postgres://radar:radar@127.0.0.1:5432/radar?sslmode=disable

db:          ## Levanta solo Postgres
	docker compose up -d db

dev: db      ## Corre la app localmente (aplica migraciones al arrancar)
	DATABASE_URL=$(DATABASE_URL) go run ./cmd/server

test:        ## Todos los tests (los de integración requieren Docker)
	go test ./...

test-short:  ## Solo tests unitarios
	go test -short ./...

lint:
	golangci-lint run

sqlc:        ## Regenera internal/store a partir de db/queries
	docker run --rm -v "$(CURDIR):/src" -w /src sqlc/sqlc generate

build:
	CGO_ENABLED=0 go build -o bin/server ./cmd/server

up:          ## App + Postgres en Docker
	docker compose up -d --build

down:
	docker compose down
