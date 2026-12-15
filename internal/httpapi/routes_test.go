package httpapi_test

import (
	"net/http"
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
