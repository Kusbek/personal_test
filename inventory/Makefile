DB_DSN="host=localhost user=postgres port=5432 password=postgres dbname=inventory sslmode=disable TimeZone=UTC"

migrate-up: ## Run DB migrations
	@goose -dir=./db/migrations postgres $(DB_DSN) up

migrate-down: ## Roll back one DB migration
	@goose -dir=./db/migrations postgres $(DB_DSN) down

migrate-down-all: ## Roll back all DB migrations
	@goose -dir=./db/migrations postgres $(DB_DSN) down-to 0
proto-gen:
	protoc --proto_path=./docs/proto \
    --go_out=./pb/inventory --go_opt=paths=source_relative \
    --go-grpc_out=./pb/inventory --go-grpc_opt=paths=source_relative \
    inventory.proto