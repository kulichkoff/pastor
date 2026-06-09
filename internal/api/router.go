package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/kulichkoff/pastor/internal/api/handler"
)

func NewRouter(ph *handler.PasteHandler, mw ...func(http.Handler) http.Handler) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.StripSlashes)
	r.Use(mw...)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte("ok\n"))
	})

	r.Route("/v1/paste", func(r chi.Router) {
		r.Post("/", ph.Create)
		r.Get("/{slug}", ph.GetBySlug)
		// TODO: delete paste entrypoint
		// r.Delete("/{slug}", ph.Delete)
	})

	return r
}
