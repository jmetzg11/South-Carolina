.PHONY: fmt generate run test check migrate-up migrate-down migrate-status migration

ENV := set -a; . ./.env; set +a;

export GOOSE_DRIVER := postgres
export GOOSE_MIGRATION_DIR := migrations

fmt:
	go fmt ./...
	go tool templ fmt ui/views

generate:
	go tool templ generate

run: fmt
	$(ENV) go tool air

test: generate
	go test ./...

check: fmt generate
	go vet ./...
	go test ./...

migrate-up:
	$(ENV) GOOSE_DBSTRING="$$DATABASE_URL" go tool goose up

migrate-down:
	$(ENV) GOOSE_DBSTRING="$$DATABASE_URL" go tool goose down

migrate-status:
	$(ENV) GOOSE_DBSTRING="$$DATABASE_URL" go tool goose status

migration:
	go tool goose create $(name) sql
