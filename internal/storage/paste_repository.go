package storage

import (
	"context"

	"github.com/kulichkoff/pastor/internal/storage/postgres/sqlc"
)

type pasteValkeyPostgresRepository struct {
	dbQuerier sqlc.Querier
}

func NewPasteValkeyPostgresRepository(querier sqlc.Querier) PasteRepository {
	return &pasteValkeyPostgresRepository{
		dbQuerier: querier,
	}
}

func (r *pasteValkeyPostgresRepository) Save(ctx context.Context, paste sqlc.CreatePasteParams) error {
	return r.dbQuerier.CreatePaste(ctx, paste)
}

func (r *pasteValkeyPostgresRepository) FindBySlug(ctx context.Context, slug string) (sqlc.Paste, error) {
	return r.dbQuerier.FindPasteBySlug(ctx, slug)
}

func (r *pasteValkeyPostgresRepository) DeleteBySlug(ctx context.Context, slug string) error {
	// TODO: implement
	return nil
}
