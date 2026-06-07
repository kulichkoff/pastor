package storage

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/kulichkoff/pastor/internal/storage/postgres/sqlc"
	"github.com/valkey-io/valkey-go"
)

type pasteValkeyPostgresRepository struct {
	dbQuerier sqlc.Querier
	cache     valkey.Client
	ttl       time.Duration
}

func metaCacheKey(slug string) string { return "paste:meta:" + slug }

func NewPasteValkeyPostgresRepository(querier sqlc.Querier, cache valkey.Client, ttl time.Duration) PasteRepository {
	return &pasteValkeyPostgresRepository{
		dbQuerier: querier,
		cache:     cache,
		ttl:       ttl,
	}
}

func (r *pasteValkeyPostgresRepository) Save(ctx context.Context, paste sqlc.CreatePasteParams) error {
	if err := r.dbQuerier.CreatePaste(ctx, paste); err != nil {
		return err
	}
	if data, err := json.Marshal(paste); err == nil {
		err = r.cache.Do(
			ctx,
			r.cache.B().Set().Key(metaCacheKey(paste.Slug)).Value(string(data)).Ex(r.ttl).Build(),
		).Error()
		if err != nil {
			slog.Warn("Failed to cache paste meta", "slug", paste.Slug, "err", err)
		}
	} else {
		slog.Warn("Failed to encode paste meta", "slug", paste.Slug, "err", err)
	}
	return nil
}

func (r *pasteValkeyPostgresRepository) FindBySlug(ctx context.Context, slug string) (sqlc.Paste, error) {
	var paste sqlc.Paste
	err := r.cache.Do(
		ctx,
		r.cache.B().Get().Key(metaCacheKey(slug)).Build(),
	).DecodeJSON(&paste)
	if err == nil {
		return paste, nil
	}

	// Cache miss: select from DB
	paste, err = r.dbQuerier.FindPasteBySlug(ctx, slug)
	if err != nil {
		return paste, err
	}

	// Populate cache
	if data, err := json.Marshal(paste); err == nil {
		err = r.cache.Do(
			ctx,
			r.cache.B().Set().Key(metaCacheKey(paste.Slug)).Value(string(data)).Ex(r.ttl).Build(),
		).Error()
		if err != nil {
			slog.Warn("Failed to populate paste meta cache", "slug", paste.Slug, "err", err)
		}
	}

	return paste, nil
}

func (r *pasteValkeyPostgresRepository) DeleteBySlug(ctx context.Context, slug string) error {
	// TODO: implement
	return nil
}
