package main

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"kvr/internal/httpapi"
	"kvr/web"
)

func TestEmbeddedFrontend(t *testing.T) {
	h := httpapi.New(nil, web.Assets())
	index := httptest.NewRecorder()
	h.ServeHTTP(index, httptest.NewRequest(http.MethodGet, "http://127.0.0.1/", nil))
	if index.Code != http.StatusOK {
		t.Fatal(index.Code)
	}
	for _, ext := range []string{"js", "css"} {
		pattern := regexp.MustCompile(`/assets/[^"']+\.` + ext)
		path := pattern.FindString(index.Body.String())
		if path == "" {
			t.Fatalf("missing %s link in %s", ext, index.Body)
		}
		res := httptest.NewRecorder()
		h.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "http://127.0.0.1"+path, nil))
		if res.Code != http.StatusOK || res.Body.Len() == 0 || strings.Contains(res.Header().Get("Content-Type"), "text/html") {
			t.Fatalf("missing asset %s", path)
		}
	}

	for _, path := range []string{"/assets.go", "/main.go", "/go.mod", "/src/App.vue", "/package.json", "/app.js"} {
		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1"+path, nil)
		res := httptest.NewRecorder()
		h.ServeHTTP(res, req)
		if res.Code != http.StatusNotFound {
			t.Errorf("%s unexpectedly returned %d", path, res.Code)
		}
	}
}

func TestHealthAddress(t *testing.T) {
	for listen, expected := range map[string]string{
		"0.0.0.0:9090":   "127.0.0.1:9090",
		"[::]:9091":      "[::1]:9091",
		"127.0.0.2:9092": "127.0.0.2:9092",
	} {
		if got := healthAddress(listen); got != expected {
			t.Errorf("%s: got %s, expected %s", listen, got, expected)
		}
	}
}
