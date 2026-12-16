// Package httpapi serves the flashcard JSON API and the static web client,
// restricted to local and configured hosts with same-origin writes.
package httpapi

import (
	"io"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"kvr/internal/config"
	"kvr/internal/store"
)

type server struct {
	store        *store.Store
	collection   *store.Collection
	user         store.User
	sessionToken string
}

// New mounts the JSON API and the embedded client on a host-checked router.
func New(s *store.Store, assets fs.FS, allowedHosts ...string) http.Handler {
	srv := &server{store: s}
	r := chi.NewRouter()
	hosts := proxyHosts{}
	for _, name := range allowedHosts {
		if name = strings.TrimSpace(name); name != "" {
			hosts[strings.ToLower(name)] = true
		}
	}
	r.Use(hosts.guard)

	r.Route("/api", func(api chi.Router) {
		api.Get("/health", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
		auth := newAuth(s)
		api.Post("/login", auth.credentials(false))
		api.Post("/register", auth.credentials(true))
		api.Post("/logout", srv.logout)
		api.Get("/registration", srv.registration)
		api.Put("/password", srv.signedIn(auth.password))
		api.Get("/me", srv.signedIn((*server).me))
		api.Get("/decks", srv.signedIn((*server).listDecks))
		api.Post("/decks", srv.signedIn((*server).saveDeck))
		api.Put("/decks/{id}", srv.signedIn((*server).saveDeck))
		api.Get("/cards", srv.signedIn((*server).listCards))
		api.Post("/cards", srv.signedIn((*server).createCard))
		api.Put("/cards/{id}", srv.signedIn((*server).updateCard))
		api.Delete("/cards/{id}", srv.signedIn((*server).deleteCard))
		api.Post("/cards/{id}/review", srv.signedIn((*server).reviewCard))
		api.Post("/cards/{id}/practice", srv.signedIn((*server).practiceCard))
		api.Post("/cards/{id}/suspend", srv.signedIn((*server).suspendCard))
		api.Post("/cards/{id}/bury", srv.signedIn((*server).buryCard))
		api.Post("/cards/bulk", srv.signedIn((*server).bulkCards))
		api.Post("/speech/ewa", srv.signedIn((*server).speech))
		api.Get("/stats", srv.signedIn((*server).stats))
		api.Get("/settings", srv.adminOnly((*server).getSettings))
		api.Put("/settings", srv.adminOnly((*server).updateSettings))
		api.Put("/settings/ai", srv.adminOnly((*server).updateAI))
		api.Put("/settings/registration", srv.adminOnly(auth.updateRegistration))
		api.Put("/settings/scheduler", srv.adminOnly((*server).updateScheduler))
		api.Get("/settings/backup", srv.adminOnly((*server).backupDB))
		api.Post("/ai/hint", srv.signedIn((*server).hint))
		api.Post("/ai/summary", srv.signedIn((*server).summary))
		api.Post("/ai/generate", srv.signedIn((*server).generate))
		api.Post("/ai/explain", srv.signedIn((*server).explain))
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
	events, err := s.collection.Events()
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

func (s *server) registration(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, struct {
		RequireToken bool `json:"requireToken"`
	}{s.store.Settings().Registration.RequireToken})
}

func (a *auth) updateRegistration(_ *server, w http.ResponseWriter, r *http.Request) {
	var in struct {
		RequireToken *bool  `json:"requireToken"`
		AppToken     string `json:"appToken"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if in.RequireToken == nil {
		writeError(w, http.StatusBadRequest, "requireToken is required")
		return
	}
	a.credentialsMu.Lock()
	defer a.credentialsMu.Unlock()
	if err := a.store.SetRegistration(config.Registration{RequireToken: *in.RequireToken, AppToken: in.AppToken}); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, a.store.Settings())
}

func (s *server) updateScheduler(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Scheduler string `json:"scheduler"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if err := s.store.SetScheduler(in.Scheduler); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.store.Settings())
}

func (s *server) backupDB(w http.ResponseWriter, r *http.Request) {
	tmp, err := os.CreateTemp("", "kvr-backup-*.db")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create backup")
		return
	}
	tmpPath := tmp.Name()
	_ = tmp.Close()
	// VACUUM INTO fails if the destination already exists.
	if err := os.Remove(tmpPath); err != nil {
		writeError(w, http.StatusInternalServerError, "could not create backup")
		return
	}
	defer func() { _ = os.Remove(tmpPath) }()
	if err := s.store.BackupTo(r.Context(), tmpPath); err != nil {
		writeError(w, http.StatusInternalServerError, "could not create backup")
		return
	}
	f, err := os.Open(tmpPath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create backup")
		return
	}
	defer func() { _ = f.Close() }()
	w.Header().Set("Content-Type", "application/vnd.sqlite3")
	w.Header().Set("Content-Disposition", `attachment; filename="kvr-backup-`+time.Now().UTC().Format("20060102-150405")+`.db"`)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.Copy(w, f)
}
