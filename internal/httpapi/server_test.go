package httpapi_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"kvr/internal/config"
	"kvr/internal/httpapi"
	"kvr/internal/store"
	"kvr/internal/study"
)

func newTestStore(t *testing.T) *store.Store {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(t.TempDir(), "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(t.TempDir(), "data"))
	s, err := store.Open("")
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	return asUser(t, newTestStore(t), 1)
}

func do(t *testing.T, h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, target, rd)
	req.Host = "127.0.0.1:8787"
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func requireStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("status = %d, want %d, body: %s", rec.Code, want, rec.Body.String())
	}
}

func requireError(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	requireStatus(t, rec, want)
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("error body is not JSON: %v (%s)", err, rec.Body.String())
	}
	msg, ok := body["error"].(string)
	if !ok || msg == "" {
		t.Fatalf("missing error message: %s", rec.Body.String())
	}
}

func decodeCard(t *testing.T, rec *httptest.ResponseRecorder) study.Card {
	t.Helper()
	var c study.Card
	if err := json.Unmarshal(rec.Body.Bytes(), &c); err != nil {
		t.Fatalf("card body is not JSON: %v (%s)", err, rec.Body.String())
	}
	return c
}

func createTestCard(t *testing.T, h http.Handler) study.Card {
	t.Helper()
	rec := do(t, h, http.MethodPost, "/api/cards", `{"term":"kot","translation":"cat"}`)
	requireStatus(t, rec, http.StatusCreated)
	return decodeCard(t, rec)
}

func TestListSeededCards(t *testing.T) {
	h := newTestHandler(t)
	rec := do(t, h, http.MethodGet, "/api/cards", "")
	requireStatus(t, rec, http.StatusOK)
	var cards []study.Card
	if err := json.Unmarshal(rec.Body.Bytes(), &cards); err != nil {
		t.Fatalf("list body is not a JSON array: %v (%s)", err, rec.Body.String())
	}
	if len(cards) != 8 {
		t.Fatalf("seeded %d cards, want 8", len(cards))
	}
	if cards[0].Term != "Poland" {
		t.Fatalf("first seeded term = %q, want Poland", cards[0].Term)
	}
}

func TestCreateCard(t *testing.T) {
	h := newTestHandler(t)
	rec := do(t, h, http.MethodPost, "/api/cards", `{"term":"jabłko","translation":"apple","notes":"fruit"}`)
	requireStatus(t, rec, http.StatusCreated)
	c := decodeCard(t, rec)
	if c.ID < 1 {
		t.Fatalf("created card ID = %d, want positive", c.ID)
	}
	if c.Term != "jabłko" || c.Translation != "apple" || c.Notes != "fruit" {
		t.Fatalf("created card = %+v, want text echoed back", c)
	}
	rec = do(t, h, http.MethodGet, "/api/cards", "")
	requireStatus(t, rec, http.StatusOK)
	var cards []study.Card
	if err := json.Unmarshal(rec.Body.Bytes(), &cards); err != nil {
		t.Fatal(err)
	}
	if len(cards) != 9 {
		t.Fatalf("list has %d cards after create, want 9", len(cards))
	}
}

func TestCreateCardWithoutNotes(t *testing.T) {
	h := newTestHandler(t)
	rec := do(t, h, http.MethodPost, "/api/cards", `{"term":"pies","translation":"dog"}`)
	requireStatus(t, rec, http.StatusCreated)
	c := decodeCard(t, rec)
	if c.Notes != "" {
		t.Fatalf("notes = %q, want empty", c.Notes)
	}
}

func TestCreateCardValidation(t *testing.T) {
	h := newTestHandler(t)
	bodies := []string{
		`{"translation":"apple"}`,
		`{"term":"   ","translation":"apple"}`,
		`{"term":"jabłko"}`,
		`{"term":"jabłko","translation":"  "}`,
		`{"term":"jabłko","translation":"apple","extra":1}`,
		`{"term":`,
		`{"term":"a","translation":"b"} {"term":"c","translation":"d"}`,
		`{"term":1,"translation":"apple"}`,
	}
	for _, body := range bodies {
		rec := do(t, h, http.MethodPost, "/api/cards", body)
		requireError(t, rec, http.StatusBadRequest)
	}
}

func TestWriteRequiresJSONContentType(t *testing.T) {
	h := newTestHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/cards", strings.NewReader(`term=a&translation=b`))
	req.Host = "127.0.0.1:8787"
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	requireError(t, rec, http.StatusUnsupportedMediaType)
}

func TestOversizedBody(t *testing.T) {
	h := newTestHandler(t)
	body := `{"term":"` + strings.Repeat("x", 2<<20) + `","translation":"y"}`
	rec := do(t, h, http.MethodPost, "/api/cards", body)
	requireError(t, rec, http.StatusBadRequest)
}

func TestUpdateCardTextOnly(t *testing.T) {
	h := newTestHandler(t)
	created := createTestCard(t, h)
	rec := do(t, h, http.MethodPut, "/api/cards/"+itoa(created.ID), `{"term":"kotek","translation":"kitten","notes":"small"}`)
	requireStatus(t, rec, http.StatusOK)
	updated := decodeCard(t, rec)
	if updated.ID != created.ID || updated.Term != "kotek" || updated.Translation != "kitten" || updated.Notes != "small" {
		t.Fatalf("updated card = %+v", updated)
	}
	if updated.Due != created.Due || updated.Interval != created.Interval || updated.Ease != created.Ease || updated.Reviews != created.Reviews {
		t.Fatalf("update changed scheduling: before %+v, after %+v", created, updated)
	}
}

func TestUpdateMissingCard(t *testing.T) {
	h := newTestHandler(t)
	rec := do(t, h, http.MethodPut, "/api/cards/999999", `{"term":"a","translation":"b"}`)
	requireError(t, rec, http.StatusNotFound)
}

func TestInvalidCardID(t *testing.T) {
	h := newTestHandler(t)
	for _, id := range []string{"abc", "0", "-2", "1.5"} {
		requireError(t, do(t, h, http.MethodPut, "/api/cards/"+id, `{"term":"a","translation":"b"}`), http.StatusBadRequest)
		requireError(t, do(t, h, http.MethodDelete, "/api/cards/"+id, ""), http.StatusBadRequest)
		requireError(t, do(t, h, http.MethodPost, "/api/cards/"+id+"/review", `{"rating":3}`), http.StatusBadRequest)
		requireError(t, do(t, h, http.MethodPost, "/api/cards/"+id+"/practice", `{"rating":3,"practice":"weak"}`), http.StatusBadRequest)
	}
}

func TestDeleteCard(t *testing.T) {
	h := newTestHandler(t)
	c := createTestCard(t, h)
	rec := do(t, h, http.MethodDelete, "/api/cards/"+itoa(c.ID), "")
	requireStatus(t, rec, http.StatusNoContent)
	if rec.Body.Len() != 0 {
		t.Fatalf("204 has body: %s", rec.Body.String())
	}
	requireError(t, do(t, h, http.MethodDelete, "/api/cards/"+itoa(c.ID), ""), http.StatusNotFound)
	rec = do(t, h, http.MethodGet, "/api/cards", "")
	requireStatus(t, rec, http.StatusOK)
	var cards []study.Card
	if err := json.Unmarshal(rec.Body.Bytes(), &cards); err != nil {
		t.Fatal(err)
	}
	if len(cards) != 8 {
		t.Fatalf("list has %d cards after delete, want 8", len(cards))
	}
}

func TestReviewInitialIntervals(t *testing.T) {
	h := newTestHandler(t)
	for _, tc := range []struct {
		rating   int
		interval int
	}{
		{2, 1},
		{3, 3},
		{4, 5},
	} {
		c := createTestCard(t, h)
		rec := do(t, h, http.MethodPost, "/api/cards/"+itoa(c.ID)+"/review", `{"rating":`+itoa(int64(tc.rating))+`}`)
		requireStatus(t, rec, http.StatusOK)
		reviewed := decodeCard(t, rec)
		if reviewed.Interval != tc.interval {
			t.Fatalf("rating %d: interval = %d, want %d", tc.rating, reviewed.Interval, tc.interval)
		}
		if reviewed.Reviews != c.Reviews+1 {
			t.Fatalf("rating %d: reviews = %d, want %d", tc.rating, reviewed.Reviews, c.Reviews+1)
		}
		if reviewed.Due <= time.Now().Unix() {
			t.Fatalf("rating %d: due %d not in the future", tc.rating, reviewed.Due)
		}
	}
}

func TestReviewAgainInTenMinutes(t *testing.T) {
	h := newTestHandler(t)
	c := createTestCard(t, h)
	before := time.Now().Unix()
	rec := do(t, h, http.MethodPost, "/api/cards/"+itoa(c.ID)+"/review", `{"rating":1}`)
	requireStatus(t, rec, http.StatusOK)
	reviewed := decodeCard(t, rec)
	if reviewed.Due < before+590 || reviewed.Due > before+630 {
		t.Fatalf("again due = %d, want ~%d", reviewed.Due, before+600)
	}
}

func TestReviewGrowsInterval(t *testing.T) {
	h := newTestHandler(t)
	c := createTestCard(t, h)
	rec := do(t, h, http.MethodPost, "/api/cards/"+itoa(c.ID)+"/review", `{"rating":3}`)
	requireStatus(t, rec, http.StatusOK)
	first := decodeCard(t, rec)
	rec = do(t, h, http.MethodPost, "/api/cards/"+itoa(c.ID)+"/review", `{"rating":3}`)
	requireStatus(t, rec, http.StatusOK)
	second := decodeCard(t, rec)
	if second.Interval <= first.Interval {
		t.Fatalf("interval did not grow: %d then %d", first.Interval, second.Interval)
	}
}

func TestReviewValidation(t *testing.T) {
	h := newTestHandler(t)
	c := createTestCard(t, h)
	target := "/api/cards/" + itoa(c.ID) + "/review"
	for _, body := range []string{`{"rating":0}`, `{"rating":5}`, `{"rating":-1}`, `{}`, `{"rating":"3"}`, `{"rating":2.5}`, `{"rating":3,"extra":1}`} {
		requireError(t, do(t, h, http.MethodPost, target, body), http.StatusBadRequest)
	}
}

func TestReviewMissingCard(t *testing.T) {
	h := newTestHandler(t)
	requireError(t, do(t, h, http.MethodPost, "/api/cards/999999/review", `{"rating":3}`), http.StatusNotFound)
}

func TestGetSettings(t *testing.T) {
	h := newTestHandler(t)
	rec := do(t, h, http.MethodGet, "/api/settings", "")
	requireStatus(t, rec, http.StatusOK)
	var settings config.Settings
	if err := json.Unmarshal(rec.Body.Bytes(), &settings); err != nil {
		t.Fatalf("settings body is not JSON: %v (%s)", err, rec.Body.String())
	}
	if settings.Override {
		t.Fatal("override = true without -db override")
	}
	if settings.ConfigPath == "" || settings.DBPath == "" {
		t.Fatalf("settings paths empty: %+v", settings)
	}
}

func TestPutSettingsSwitchesOnRestart(t *testing.T) {
	s := newTestStore(t)
	h := asUser(t, s, 1)
	next := filepath.Join(t.TempDir(), "next.db")
	rec := do(t, h, http.MethodPut, "/api/settings", `{"dbPath":`+quote(next)+`}`)
	requireStatus(t, rec, http.StatusOK)
	var settings config.Settings
	if err := json.Unmarshal(rec.Body.Bytes(), &settings); err != nil {
		t.Fatal(err)
	}
	if settings.NextPath != next {
		t.Fatalf("nextPath = %q, want %q", settings.NextPath, next)
	}
	if settings.DBPath == next {
		t.Fatal("dbPath switched immediately, want switch on restart")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := store.Open("")
	if err != nil {
		t.Fatalf("reopen after SetPath: %v", err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	if got := reopened.Settings().DBPath; got != next {
		t.Fatalf("after restart dbPath = %q, want %q", got, next)
	}
}

func TestPutSettingsValidation(t *testing.T) {
	h := newTestHandler(t)
	for _, body := range []string{`{"dbPath":"relative.db"}`, `{"dbPath":""}`, `{"dbPath":"   "}`, `{}`, `{"dbPath":1}`, `{"other":"x"}`} {
		requireError(t, do(t, h, http.MethodPut, "/api/settings", body), http.StatusBadRequest)
	}
}

func TestOverrideRejectsSettingsChange(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(t.TempDir(), "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(t.TempDir(), "data"))
	s, err := store.Open(filepath.Join(t.TempDir(), "override.db"))
	if err != nil {
		t.Fatalf("store.Open with override: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	h := asUser(t, s, 1)

	rec := do(t, h, http.MethodGet, "/api/settings", "")
	requireStatus(t, rec, http.StatusOK)
	var settings config.Settings
	if err := json.Unmarshal(rec.Body.Bytes(), &settings); err != nil {
		t.Fatal(err)
	}
	if !settings.Override {
		t.Fatal("override = false with -db override")
	}

	next := filepath.Join(t.TempDir(), "next.db")
	requireError(t, do(t, h, http.MethodPut, "/api/settings", `{"dbPath":`+quote(next)+`}`), http.StatusBadRequest)
}

func TestHostValidation(t *testing.T) {
	h := newTestHandler(t)
	for _, tc := range []struct {
		host string
		want int
	}{
		{"127.0.0.1:8787", http.StatusOK},
		{"127.0.0.1", http.StatusOK},
		{"localhost:8787", http.StatusOK},
		{"localhost", http.StatusOK},
		{"[::1]:8787", http.StatusOK},
		{"127.0.0.2:8787", http.StatusOK},
		{"evil.com", http.StatusForbidden},
		{"evil.com:8787", http.StatusForbidden},
		{"192.168.1.10:8787", http.StatusForbidden},
		{"", http.StatusForbidden},
	} {
		req := httptest.NewRequest(http.MethodGet, "/api/cards", nil)
		req.Host = tc.host
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Fatalf("host %q: status = %d, want %d", tc.host, rec.Code, tc.want)
		}
	}
}

func TestCrossOriginWritesRejected(t *testing.T) {
	h := newTestHandler(t)
	for _, origin := range []string{"http://127.0.0.1:9999", "http://evil.com", "https://evil.com:8443", "null", "file://"} {
		req := httptest.NewRequest(http.MethodPost, "/api/cards", strings.NewReader(`{"term":"a","translation":"b"}`))
		req.Host = "127.0.0.1:8787"
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", origin)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		requireError(t, rec, http.StatusForbidden)
	}

	c := createTestCard(t, h)
	req := httptest.NewRequest(http.MethodDelete, "/api/cards/"+itoa(c.ID), nil)
	req.Host = "127.0.0.1:8787"
	req.Header.Set("Origin", "http://evil.com")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	requireError(t, rec, http.StatusForbidden)
}

func TestSecFetchSiteCrossSiteRejected(t *testing.T) {
	h := newTestHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/cards", strings.NewReader(`{"term":"a","translation":"b"}`))
	req.Host = "127.0.0.1:8787"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	requireError(t, rec, http.StatusForbidden)
}

func TestLoopbackOriginsAllowed(t *testing.T) {
	h := newTestHandler(t)
	for _, origin := range []string{"http://localhost:5173", "http://127.0.0.1:8787", "http://[::1]:8787"} {
		req := httptest.NewRequest(http.MethodPost, "/api/cards", strings.NewReader(`{"term":"a","translation":"b"}`))
		req.Host = strings.TrimPrefix(origin, "http://")
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", origin)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		requireStatus(t, rec, http.StatusCreated)
	}
}

func TestCrossOriginReadAllowed(t *testing.T) {
	h := newTestHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/cards", nil)
	req.Host = "127.0.0.1:8787"
	req.Header.Set("Origin", "http://evil.com")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	requireStatus(t, rec, http.StatusOK)
}

func TestMethodNotAllowed(t *testing.T) {
	h := newTestHandler(t)
	for _, tc := range []struct {
		method string
		target string
		allow  string
	}{
		{http.MethodPatch, "/api/cards", "GET, POST"},
		{http.MethodDelete, "/api/cards", "GET, POST"},
		{http.MethodGet, "/api/cards/1", "PUT, DELETE"},
		{http.MethodPost, "/api/cards/1", "PUT, DELETE"},
		{http.MethodGet, "/api/cards/1/review", "POST"},
		{http.MethodGet, "/api/cards/1/practice", "POST"},
		{http.MethodPost, "/api/stats", "GET"},
		{http.MethodPost, "/api/settings", "GET, PUT"},
		{http.MethodDelete, "/api/settings", "GET, PUT"},
	} {
		rec := do(t, h, tc.method, tc.target, "")
		requireError(t, rec, http.StatusMethodNotAllowed)
		if got := rec.Header().Get("Allow"); got != tc.allow {
			t.Fatalf("%s %s: Allow = %q, want %q", tc.method, tc.target, got, tc.allow)
		}
	}
}

func TestUnknownAPIRoute(t *testing.T) {
	h := newTestHandler(t)
	requireError(t, do(t, h, http.MethodGet, "/api/unknown", ""), http.StatusNotFound)
}

func itoa(n int64) string {
	return strconv.FormatInt(n, 10)
}

func quote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func asUser(t *testing.T, s *store.Store, id int64) http.Handler {
	t.Helper()
	token, err := s.NewSession(id)
	if err != nil {
		t.Fatal(err)
	}
	return withCookie(httpapi.New(s, fstest.MapFS{}), &http.Cookie{Name: "kvr_session", Value: token})
}

func withCookie(h http.Handler, c *http.Cookie) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.AddCookie(c)
		h.ServeHTTP(w, r)
	})
}
