include .env
export

DATABASE_URL=postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable

# Plain `go install .../migrate` omits DB drivers; postgres tag is required.
MIGRATE=go run -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.3
MIGRATE_CREATE=go run github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.3
AIR=go run github.com/air-verse/air@v1.65.3

.PHONY: dev migrate-up migrate-down migrate-create

dev:
	$(AIR)

migrate-up:
	$(MIGRATE) -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	$(MIGRATE) -path migrations -database "$(DATABASE_URL)" down 1

migrate-create:
	$(MIGRATE_CREATE) create -ext sql -dir migrations -seq $(name)