package main

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kulichkoff/pastor/internal/api"
	"github.com/kulichkoff/pastor/internal/api/handler"
	"github.com/kulichkoff/pastor/internal/config"
	"github.com/kulichkoff/pastor/internal/hashclient"
	"github.com/kulichkoff/pastor/internal/storage"
	"github.com/kulichkoff/pastor/internal/storage/minio"
	"github.com/kulichkoff/pastor/internal/storage/postgres/sqlc"
	"github.com/valkey-io/valkey-go"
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

	// Caches
	pasteMetaCache, err := valkey.NewClient(valkey.ClientOption{
		InitAddress: []string{config.PasteMetaCacheAddr()},
	})
	if err != nil {
		slog.Error("Failed to initialize Valkey meta cache", "err", err)
		return
	}
	defer pasteMetaCache.Close()
	pasteContentCache, err := valkey.NewClient(valkey.ClientOption{
		InitAddress: []string{config.PasteMetaCacheAddr()},
	})
	if err != nil {
		slog.Error("Failed to initialize Valkey content cache", "err", err)
		return
	}
	defer pasteContentCache.Close()

	// Repositories
	pastesRepository := storage.NewPasteValkeyPostgresRepository(
		queries,
		pasteMetaCache,
		time.Hour, // Metadata is tiny, reads are frequent, immutable after write. 1h bounds the stale-after-delete window acceptably
	)
	pastesStore, err := minio.NewS3ContentStore(pasteContentCache, time.Minute*15)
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
