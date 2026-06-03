package handler

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/kulichkoff/pastor/internal/storage"
	"github.com/kulichkoff/pastor/internal/storage/postgres/sqlc"
	"github.com/kulichkoff/pastor/pkg/httperr"
)

type hashClient interface {
	AcquireHash(ctx context.Context) (hash string, err error)
}

func sha256Sum(text string) string {
	// Compute the SHA256 checksum
	bytesHash := sha256.Sum256([]byte(text))

	// Convert the byte array into a hex-encoded string
	return hex.EncodeToString(bytesHash[:])
}

type PasteHandler struct {
	pastes     storage.PasteRepository
	store      storage.ContentStore
	hashClient hashClient
}

func NewPasteHandler(pastes storage.PasteRepository, store storage.ContentStore, hash hashClient) *PasteHandler {
	return &PasteHandler{
		pastes:     pastes,
		store:      store,
		hashClient: hash,
	}
}

type createPasteParams struct {
	Title     *string    `json:"title"`
	Tags      []string   `json:"tags"`
	Category  *string    `json:"category"`
	ExpiresAt *time.Time `json:"expiresAt"`
	Content   string     `json:"content"`
}

func (h *PasteHandler) Create(w http.ResponseWriter, r *http.Request) {
	var dto createPasteParams
	if err := render.DecodeJSON(r.Body, &dto); err != nil {
		render.Render(w, r, httperr.ErrInvalidRequest(err))
		return
	}
	ctx := r.Context()

	// Calculate contents hash and size
	contentSize := len(dto.Content)
	contentHashSum := sha256Sum(dto.Content)

	// Calculate slug
	slug, err := h.hashClient.AcquireHash(ctx)
	if err != nil {
		slog.Error("Failed to acquire hash from hash service", "err", err)
		render.Render(w, r, httperr.ErrInternalServerError(fmt.Errorf("cannot generate slug for contents")))
		return
	}

	// Persist metadata
	err = h.pastes.Save(ctx, sqlc.CreatePasteParams{
		Slug:        slug,
		Title:       dto.Title,
		ContentHash: contentHashSum,
		ContentSize: int64(contentSize),
		Tags:        dto.Tags,
		Category:    dto.Category,
		ExpiresAt:   dto.ExpiresAt,
	})
	if err != nil {
		slog.Error("Failed to save paste metadata", "err", err)
		render.Render(w, r, httperr.ErrInternalServerError(fmt.Errorf("cannot save paste metadata")))
		return
	}

	// Persist contents
	rdr := strings.NewReader(dto.Content)
	err = h.store.Put(ctx, contentHashSum, rdr)
	if err != nil {
		slog.Error("Failed to save paste contents", "err", err)
		render.Render(w, r, httperr.ErrInternalServerError(fmt.Errorf("cannot save paste contents")))
		return
	}

	render.JSON(w, r, map[string]string{
		"slug": slug,
	})
}

func (h *PasteHandler) GetBySlug(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	if slug == "" {
		render.Render(w, r, httperr.ErrInvalidRequest(fmt.Errorf("empty slug request")))
		return
	}
	ctx := r.Context()

	paste, err := h.pastes.FindBySlug(ctx, slug)
	if err != nil {
		slog.Error("Failed to find paste by slug", "slug", slug, "err", err)
		render.Render(w, r, httperr.ErrNotFound())
		return
	}

	pasteContents, err := h.store.Get(ctx, paste.ContentHash)
	if err != nil {
		slog.Error("Failed to find paste contents", "slug", slug, "contentHash", paste.ContentHash, "err", err)
		render.Render(w, r, httperr.ErrNotFound())
		return
	}

	contents, _ := io.ReadAll(pasteContents)
	contentsString := string(contents)
	render.JSON(w, r, createPasteParams{
		Title:     paste.Title,
		Tags:      paste.Tags,
		Category:  paste.Category,
		ExpiresAt: paste.ExpiresAt,
		Content:   contentsString,
	})
}
