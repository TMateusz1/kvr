package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"testing/fstest"

	"kvr/internal/config"
	"kvr/internal/httpapi"
)

func TestAIRequestGates(t *testing.T) {
	var calls atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer provider.Close()
	s := newTestStore(t)
	h := httpapi.New(s, fstest.MapFS{})
	cfg := config.AI{APIKey: "test-key", Model: "demo", BaseURL: provider.URL}
	if err := s.SetAI(cfg); err != nil {
		t.Fatal(err)
	}
	for path, body := range map[string]string{
		"hint":     `{"cardId":1,"reverse":false}`,
		"summary":  `{}`,
		"generate": `{"count":3,"topic":"Accounting"}`,
	} {
		requireError(t, do(t, h, "POST", "/api/ai/"+path, body), 403)
	}
	cfg.Enabled = true
	if err := s.SetAI(cfg); err != nil {
		t.Fatal(err)
	}
	requireStatus(t, do(t, h, "POST", "/api/ai/summary", `{}`), 200)
	requireError(t, do(t, h, "POST", "/api/ai/hint", `{"cardId":1,"reverse":"xx"}`), 400)
	requireError(t, do(t, h, "POST", "/api/ai/hint", `{"cardId":999,"reverse":true}`), 404)
	for _, body := range []string{`{"count":0,"topic":"math"}`, `{"count":31,"topic":"math"}`, `{"count":2,"topic":" "}`} {
		requireError(t, do(t, h, "POST", "/api/ai/generate", body), 400)
	}
	requireError(t, do(t, h, "POST", "/api/ai/generate", `{"count":3,"deckId":999}`), 404)
	requireError(t, do(t, h, "POST", "/api/ai/summary", `{"deckId":999}`), 404)
	if calls.Load() != 0 {
		t.Fatal("unexpected provider request")
	}
	requireError(t, do(t, h, "POST", "/api/ai/generate", `{"count":3,"topic":"math"}`), 502)
	if calls.Load() != 1 {
		t.Fatal("expected one provider request")
	}
}
