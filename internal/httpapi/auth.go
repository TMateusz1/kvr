package httpapi

import (
	"errors"
	"net/http"
	"sync"
	"time"

	"kvr/internal/store"
)

const cookieName = "kvr_session"

type action func(*server, http.ResponseWriter, *http.Request)

func (s *server) signedIn(next action) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(cookieName)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "sign in required")
			return
		}
		u, err := s.store.Session(cookie.Value)
		if errors.Is(err, store.ErrCredentials) {
			writeError(w, http.StatusUnauthorized, "sign in required")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not load session")
			return
		}
		// Bind the collection to this request only.
		next(&server{store: s.store, user: u, collection: s.store.ForUser(u.ID)}, w, r)
	}
}

func (s *server) adminOnly(next action) http.HandlerFunc {
	return s.signedIn(func(current *server, w http.ResponseWriter, r *http.Request) {
		if !current.user.Admin {
			writeError(w, http.StatusForbidden, "admin required")
			return
		}
		next(current, w, r)
	})
}

func (s *server) me(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, struct {
		store.User
		AIEnabled bool `json:"aiEnabled"`
	}{s.user, s.store.Settings().AI.Enabled})
}

func setSession(w http.ResponseWriter, r *http.Request, token string) {
	age := int(store.SessionLifetime / time.Second)
	if token == "" {
		age = -1
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: token, Path: "/api", HttpOnly: true, Secure: r.URL.Scheme == "https", SameSite: http.SameSiteStrictMode, MaxAge: age})
}

func (s *server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		if err := s.store.Logout(c.Value); err != nil {
			writeError(w, http.StatusInternalServerError, "could not end session")
			return
		}
	}
	setSession(w, r, "")
	w.WriteHeader(http.StatusNoContent)
}

// Bound concurrent Argon2 memory and credential attempts for this local server.
type auth struct {
	store    *store.Store
	slots    chan struct{}
	mu       sync.Mutex
	until    time.Time
	attempts int
}

func newAuth(s *store.Store) *auth { return &auth{store: s, slots: make(chan struct{}, 2)} }

func (a *auth) allow() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if time.Now().After(a.until) {
		a.attempts = 0
		a.until = time.Now().Add(time.Minute)
	}
	a.attempts++
	return a.attempts <= 30
}

func (a *auth) credentials(register bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		if !decodeBody(w, r, &in) {
			return
		}
		if !a.allow() {
			writeError(w, http.StatusTooManyRequests, "too many attempts, try again in a minute")
			return
		}
		select {
		case a.slots <- struct{}{}:
			defer func() { <-a.slots }()
		case <-r.Context().Done():
			return
		}
		authenticate := a.store.Login
		if register {
			authenticate = a.store.Register
		}
		u, err := authenticate(in.Username, in.Password)
		switch {
		case errors.Is(err, store.ErrUsername), errors.Is(err, store.ErrPassword):
			writeError(w, http.StatusBadRequest, err.Error())
			return
		case errors.Is(err, store.ErrTaken):
			writeError(w, http.StatusConflict, err.Error())
			return
		case errors.Is(err, store.ErrCredentials):
			writeError(w, http.StatusUnauthorized, err.Error())
			return
		case err != nil:
			writeError(w, http.StatusInternalServerError, "could not authenticate")
			return
		}
		token, err := a.store.NewSession(u.ID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not start session")
			return
		}
		setSession(w, r, token)
		(&server{store: a.store, user: u}).me(w, r)
	}
}
