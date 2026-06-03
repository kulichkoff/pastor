package main

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kulichkoff/pastor/internal/api"
	"github.com/kulichkoff/pastor/internal/api/handler"
	"github.com/kulichkoff/pastor/internal/config"
	"github.com/kulichkoff/pastor/internal/hashclient"
	"github.com/kulichkoff/pastor/internal/storage"
	"github.com/kulichkoff/pastor/internal/storage/minio"
	"github.com/kulichkoff/pastor/internal/storage/postgres/sqlc"
)

func main() {
	config.MustLoad()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	hashClient, err := hashclient.NewClient(config.HashServiceAddr())
	if err != nil {
		slog.Error("Failed to initialize hash gRPC client", "err", err)
		return
	}
	defer hashClient.Close()

	// Init DB
	dbDSN := config.DatabaseDSN()
	pool, err := pgxpool.New(ctx, dbDSN)
	if err != nil {
		slog.Error("Failed to initialize DB connection", "err", err)
		return
	}
	defer pool.Close()
	queries := sqlc.New(pool)

	// Repositories
	pastesRepository := storage.NewPasteValkeyPostgresRepository(queries)
	pastesStore, err := minio.NewS3ContentStore()
	if err != nil {
		slog.Error("Failed to initialize pastes store", "err", err)
		return
	}

	// Handlers
	pasteHandler := handler.NewPasteHandler(pastesRepository, pastesStore, hashClient)

	// HTTP
	r := api.NewRouter(pasteHandler)
	addr := ":3010"
	slog.Info("API Service started", "addr", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		slog.Error("Server stopped", "err", err)
	}
}
