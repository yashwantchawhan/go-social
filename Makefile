MIGRATIONS_PATH = ./cmd/migrate/migrations

.PHONY: migration migrate-up migrate-down migrate-version
.PHONY: seed


migration:
	@test -n "$(name)" || (echo "Migration name is required"; exit 1)
	@migrate create -seq -ext sql -dir $(MIGRATIONS_PATH) $(name)

migrate-up:
	@migrate -path=$(MIGRATIONS_PATH) -database="$(DB_ADDR)" up

migrate-down:
	@migrate -path=$(MIGRATIONS_PATH) -database="$(DB_ADDR)" down 1

migrate-version:
	@migrate -path=$(MIGRATIONS_PATH) -sdatabase="$(DB_ADDR)" version

seed:
	go run ./cmd/seed