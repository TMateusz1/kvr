package httpapi_test

import (
	"net/http"
	"strings"
	"testing"
	"testing/fstest"

	"kvr/internal/httpapi"
)

func TestAISettings(t *testing.T) {
	s := newTestStore(t)
	h := httpapi.New(s, fstest.MapFS{})
	const endpoint = "/api/settings/ai"
	for _, body := range []string{
		`{}`,
		`{"enabled":true,"model":"example","apiKey":" "}`,
		`{"enabled":true,"model":" ","apiKey":"test-secret"}`,
		`{"enabled":true,"model":"example","apiKey":"test-secret","baseURL":"http://example.com"}`,
	} {
		requireError(t, do(t, h, http.MethodPut, endpoint, body), http.StatusBadRequest)
	}
	rec := do(t, h, http.MethodPut, endpoint, `{"enabled":true,"model":"example","apiKey":"test-secret"}`)
	requireStatus(t, rec, http.StatusOK)
	for _, response := range []string{rec.Body.String(), do(t, h, http.MethodGet, "/api/settings", "").Body.String()} {
		if strings.Contains(response, "test-secret") || strings.Contains(response, "apiKey") || !strings.Contains(response, `"keySet":true`) {
			t.Fatal("settings must expose only the presence of the saved key")
		}
	}
	before := s.Settings().AI
	requireError(t, do(t, h, http.MethodPut, endpoint, `{"enabled":true,"model":"example","baseURL":"https://other.example.com"}`), http.StatusBadRequest)
	if s.Settings().AI != before {
		t.Fatal("invalid provider change mutated settings")
	}
	requireStatus(t, do(t, h, http.MethodPut, endpoint, `{"enabled":false,"baseURL":"https://other.example.com"}`), http.StatusOK)
	if got := s.Settings().AI; got.Enabled || got.KeySet || got.APIKey != "" {
		t.Fatal("saved key carried over to a different provider")
	}
}
