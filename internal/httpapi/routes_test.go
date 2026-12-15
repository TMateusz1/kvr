package httpapi_test

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUnknownRoutesReturnJSON404(t *testing.T) {
	h := newTestHandler(t)
	for _, tc := range []struct {
		method string
		target string
	}{
		{http.MethodGet, "/api"},
		{http.MethodGet, "/api/cards/1/unknown"},
		{http.MethodPost, "/api/unknown"},
	} {
		rec := do(t, h, tc.method, tc.target, "")
		requireError(t, rec, http.StatusNotFound)
	}
}

func TestLocalInterfaceHost(t *testing.T) {
	h := newTestHandler(t)
	for _, tc := range []struct {
		host   string
		status int
	}{
		{"192.0.2.10:9090", 200},
		{"192.0.2.11:9090", 403},
		{"untrusted.example:9090", 403},
	} {
		req := httptest.NewRequest(http.MethodGet, "/api/settings", nil)
		req.Host = tc.host
		local := &net.TCPAddr{IP: net.ParseIP("192.0.2.10"), Port: 9090}
		req = req.WithContext(context.WithValue(req.Context(), http.LocalAddrContextKey, local))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		requireStatus(t, rec, tc.status)
	}
}
