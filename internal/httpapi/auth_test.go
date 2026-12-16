package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"kvr/internal/config"
	"kvr/internal/httpapi"
	"kvr/internal/store"
)

const alice = `{"username":"Alice","password":"indigo marble coast spruce"}`

func TestAccounts(t *testing.T) {
	s := newTestStore(t)
	h := httpapi.New(s, fstest.MapFS{})
	for _, path := range []string{"me", "settings", "cards", "decks", "stats"} {
		requireError(t, do(t, h, "GET", "/api/"+path, ""), 401)
	}
	for _, body := range []string{
		`{"username":"abc","password":"aaaaaaaaaaaaaaaaaa"}`,
		`{"username":"abc","password":"monkeymonkeymonkey"}`,
		`{"username":"abc","password":"password123456789!"}`,
		`{"username":"_","password":"indigo marble coast spruce"}`,
		`{"username":"Alice","password":"indigo marble coast spruce","admin":true}`,
	} {
		requireError(t, do(t, h, "POST", "/api/register", body), 400)
	}
	rec := do(t, h, "POST", "/api/register", alice)
	requireStatus(t, rec, 200)
	cookie := rec.Result().Cookies()[0]
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode || cookie.MaxAge <= 0 || cookie.Path != "/api" {
		t.Fatal("missing session cookie attributes")
	}
	client := withCookie(h, cookie)
	requireStatus(t, do(t, client, "GET", "/api/me", ""), 200)
	requireError(t, do(t, h, "POST", "/api/register", strings.ToLower(alice)), 409)
	requireError(t, do(t, h, "POST", "/api/register", strings.Replace(alice, "Alice", "ADMIN", 1)), 409)
	requireError(t, do(t, h, "POST", "/api/login", strings.Replace(alice, "coast", "other", 1)), 401)
	requireStatus(t, do(t, client, "POST", "/api/logout", ""), 204)
	requireError(t, do(t, client, "GET", "/api/me", ""), 401)
	rec = do(t, h, "POST", "/api/login", strings.ToLower(alice))
	requireStatus(t, rec, 200)
	if rec.Result().Cookies()[0].Value == cookie.Value {
		t.Fatal("session token reused")
	}
}

func TestAccountBoundaries(t *testing.T) {
	s := newTestStore(t)
	if err := s.SetAI(config.AI{Enabled: true, Model: "demo", APIKey: "private-key", BaseURL: "http://127.0.0.1:1"}); err != nil {
		t.Fatal(err)
	}
	h := httpapi.New(s, fstest.MapFS{})
	rec := do(t, h, "POST", "/api/register", alice)
	requireStatus(t, rec, 200)
	if strings.Contains(rec.Body.String(), "private-key") || !strings.Contains(rec.Body.String(), `"aiEnabled":true`) {
		t.Fatal(rec.Body.String())
	}
	client := withCookie(h, rec.Result().Cookies()[0])
	admin := asUser(t, s, 1)
	for _, tc := range []struct {
		method, path, body string
		status             int
	}{
		{"GET", "settings", "", 403},
		{"PUT", "settings", `{}`, 403},
		{"PUT", "settings/ai", `{}`, 403},
		{"PUT", "settings/registration", `{}`, 403},
		{"PUT", "decks/1", `{"title":"mine"}`, 404},
		{"POST", "cards", `{"term":"x","translation":"y","deckId":1}`, 404},
		{"PUT", "cards/1", `{"term":"x","translation":"y"}`, 404},
		{"DELETE", "cards/1", "", 404},
		{"POST", "cards/1/review", `{"rating":2}`, 404},
		{"POST", "cards/1/practice", `{"rating":2,"practice":"weak"}`, 404},
		{"POST", "ai/hint", `{"cardId":1}`, 404},
		{"POST", "ai/summary", `{"deckId":1}`, 404},
		{"POST", "ai/generate", `{"deckId":1,"count":1}`, 404},
	} {
		t.Run(tc.method+tc.path, func(t *testing.T) {
			requireError(t, do(t, client, tc.method, "/api/"+tc.path, tc.body), tc.status)
		})
	}
	requireStatus(t, do(t, client, "POST", "/api/ai/summary", `{}`), 200)
	if got := do(t, client, "GET", "/api/cards", "").Body.String(); strings.TrimSpace(got) != "[]" {
		t.Fatal(got)
	}
	card := createTestCard(t, client)
	if card.DeckID == 1 {
		t.Fatal("created in admin deck")
	}
	path := "/api/cards/" + itoa(card.ID)
	requireError(t, do(t, client, "PUT", path, `{"term":"x","translation":"y","deckId":1}`), 404)
	requireError(t, do(t, admin, "DELETE", path, ""), 404)
	requireStatus(t, do(t, client, "POST", path+"/review", `{"rating":3}`), 200)
	requireStatus(t, do(t, client, "DELETE", path, ""), 204)
	for _, tc := range []struct {
		h    http.Handler
		want int
	}{{client, 1}, {admin, 0}} {
		var events []store.ReviewEvent
		rec := do(t, tc.h, "GET", "/api/stats", "")
		requireStatus(t, rec, 200)
		if err := json.Unmarshal(rec.Body.Bytes(), &events); err != nil || len(events) != tc.want {
			t.Fatal(rec.Body.String())
		}
	}
}

func TestSecureCookieAndAttemptLimit(t *testing.T) {
	h := httpapi.New(newTestStore(t), fstest.MapFS{})
	req := httptest.NewRequest("POST", "https://localhost/api/register", strings.NewReader(alice))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://localhost")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	requireStatus(t, rec, 200)
	if !rec.Result().Cookies()[0].Secure {
		t.Fatal("missing Secure cookie on TLS")
	}
	for range 29 {
		requireError(t, do(t, h, "POST", "/api/register", `{}`), 400)
	}
	requireError(t, do(t, h, "POST", "/api/login", alice), 429)
}

func TestProxyLogin(t *testing.T) {
	s := newTestStore(t)
	h := httpapi.New(s, fstest.MapFS{}, "study.example", "cards.example")
	requireStatus(t, do(t, h, "POST", "/api/register", alice), 200)
	for _, tc := range []struct {
		host, proto, origin string
		status              int
		secure              bool
	}{
		{"study.example", "https", "https://study.example", 200, true},
		{"CARDS.example:8080", "http", "http://cards.example:8080", 200, false},
		{"study.example.evil", "https", "https://study.example.evil", 403, false},
		{"study.example", "https", "https://cards.example", 403, false},
		{"study.example", "https", "http://study.example", 403, false},
		{"study.example", "https", "https://study.example:444", 403, false},
		{"localhost", "https", "https://localhost", 403, false},
	} {
		t.Run(tc.host+" "+tc.origin, func(t *testing.T) {
			r := httptest.NewRequest("POST", "http://"+tc.host+"/api/login", strings.NewReader(alice))
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("X-Forwarded-Proto", tc.proto)
			r.Header.Set("Origin", tc.origin)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			requireStatus(t, w, tc.status)
			if tc.status == 200 && w.Result().Cookies()[0].Secure != tc.secure {
				t.Fatal("incorrect Secure cookie flag")
			}
		})
	}
}
