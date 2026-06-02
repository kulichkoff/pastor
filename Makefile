include .env

.PHONY: migrate-up
migrate-up:
	migrate -path internal/storage/postgres/migrations -database "postgresql://${DB_USER}:${DB_PASSWORD}@localhost:5332/pastor?sslmode=disable" up

.PHONY: migrate-down
migrate-down:
	migrate -path internal/storage/postgres/migrations -database "postgresql://${DB_USER}:${DB_PASSWORD}@localhost:5332/pastor?sslmode=disable" down

.PHONY: lint
lint:
	golangci-lint run

.PHONY: test
test:
	go test ./...

.PHONY: proto
proto:
	protoc \
	  --go_out=gen --go_opt=paths=source_relative \
	  --go-grpc_out=gen --go-grpc_opt=paths=source_relative \
	  -I proto \
	  proto/hashsvc/v1/hash.proto
