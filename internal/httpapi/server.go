// Package httpapi serves the flashcard JSON API and the static web client,
// restricted to local hosts with same-origin writes.
package httpapi

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"kvr/internal/config"
	"kvr/internal/store"
)

type server struct {
	store *store.Store
}

// New mounts the JSON API and the embedded client on a host-checked router.
func New(s *store.Store, assets fs.FS) http.Handler {
	srv := &server{store: s}
	r := chi.NewRouter()
	r.Use(guardLocalHost)

	r.Route("/api", func(api chi.Router) {
		api.Get("/decks", srv.listDecks)
		api.Post("/decks", srv.saveDeck)
		api.Put("/decks/{id}", srv.saveDeck)
		api.Get("/cards", srv.listCards)
		api.Post("/cards", srv.createCard)
		api.Put("/cards/{id}", srv.updateCard)
		api.Delete("/cards/{id}", srv.deleteCard)
		api.Post("/cards/{id}/review", srv.reviewCard)
		api.Post("/cards/{id}/practice", srv.practiceCard)
		api.Get("/stats", srv.stats)
		api.Get("/settings", srv.getSettings)
		api.Put("/settings", srv.updateSettings)
		api.Put("/settings/ai", srv.updateAI)
		api.Post("/ai/hint", srv.hint)
		api.Post("/ai/summary", srv.summary)
		api.Post("/ai/generate", srv.generate)
		api.NotFound(func(w http.ResponseWriter, _ *http.Request) {
			writeError(w, http.StatusNotFound, "not found")
		})
		api.MethodNotAllowed(func(w http.ResponseWriter, req *http.Request) {
			// Derive Allow from the same routes that dispatch valid requests.
			path := chi.RouteContext(req.Context()).RoutePath
			var allowed []string
			for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete} {
				if api.Match(chi.NewRouteContext(), method, path) {
					allowed = append(allowed, method)
				}
			}
			w.Header().Set("Allow", strings.Join(allowed, ", "))
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		})
	})
	files := http.FileServerFS(assets)
	r.Get("/*", files.ServeHTTP)
	r.Head("/*", files.ServeHTTP)
	return r
}

func (s *server) stats(w http.ResponseWriter, _ *http.Request) {
	events, err := s.store.Events()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list stats")
		return
	}
	writeJSON(w, http.StatusOK, events)
}

func (s *server) getSettings(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Settings())
}

func (s *server) updateSettings(w http.ResponseWriter, r *http.Request) {
	var in struct {
		DBPath string `json:"dbPath"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if strings.TrimSpace(in.DBPath) == "" {
		writeError(w, http.StatusBadRequest, "dbPath is required")
		return
	}
	if err := s.store.SetPath(in.DBPath); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.store.Settings())
}

func (s *server) updateAI(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Enabled *bool  `json:"enabled"`
		APIKey  string `json:"apiKey"`
		Model   string `json:"model"`
		BaseURL string `json:"baseURL"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if in.Enabled == nil {
		writeError(w, http.StatusBadRequest, "enabled is required")
		return
	}
	if err := s.store.SetAI(config.AI{
		Enabled: *in.Enabled, APIKey: in.APIKey, Model: in.Model, BaseURL: in.BaseURL,
	}); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.store.Settings())
}
