package storage

import (
	"context"
	"io"

	"github.com/kulichkoff/pastor/internal/storage/postgres/sqlc"
)

type ContentStore interface {
	Put(ctx context.Context, key string, r io.Reader) error
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
}

type PasteRepository interface {
	Save(ctx context.Context, paste sqlc.CreatePasteParams) error
	FindBySlug(ctx context.Context, slug string) (sqlc.Paste, error)
	DeleteBySlug(ctx context.Context, slug string) error
}
