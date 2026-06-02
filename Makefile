include .env

migrate-up:
	migrate -path internal/storage/postgres/migrations -database "postgresql://${DB_USER}:${DB_PASSWORD}@localhost:5332/pastor?sslmode=disable" up

migrate-down:
	migrate -path internal/storage/postgres/migrations -database "postgresql://${DB_USER}:${DB_PASSWORD}@localhost:5332/pastor?sslmode=disable" down
