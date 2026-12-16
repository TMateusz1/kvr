package httpapi_test

import (
	"testing"
	"testing/fstest"

	"kvr/internal/httpapi"
)

func TestChangePassword(t *testing.T) {
	s := newTestStore(t)
	h := httpapi.New(s, fstest.MapFS{})
	rec := do(t, h, "POST", "/api/register", alice)
	requireStatus(t, rec, 200)
	current := withCookie(h, rec.Result().Cookies()[0])
	rec = do(t, h, "POST", "/api/login", alice)
	requireStatus(t, rec, 200)
	other := withCookie(h, rec.Result().Cookies()[0])
	rec = do(t, h, "POST", "/api/register", `{"username":"Bob","password":"indigo marble coast spruce"}`)
	requireStatus(t, rec, 200)
	bob := withCookie(h, rec.Result().Cookies()[0])

	const next = "cobalt lantern meadow ridge"
	change := `{"currentPassword":"indigo marble coast spruce","newPassword":"` + next + `"}`
	requireError(t, do(t, h, "PUT", "/api/password", change), 401)
	requireError(t, do(t, current, "PUT", "/api/password", `{"currentPassword":"wrong password entirely","newPassword":"`+next+`"}`), 403)
	requireStatus(t, do(t, other, "GET", "/api/me", ""), 200)
	requireError(t, do(t, current, "PUT", "/api/password", `{"currentPassword":"indigo marble coast spruce","newPassword":"aaaaaaaaaaaaaaaaaa"}`), 400)
	rec = do(t, current, "PUT", "/api/password", change)
	requireStatus(t, rec, 204)
	if rec.Body.Len() != 0 {
		t.Fatalf("204 has body: %s", rec.Body.String())
	}
	requireStatus(t, do(t, current, "GET", "/api/me", ""), 200)
	requireError(t, do(t, other, "GET", "/api/me", ""), 401)
	requireStatus(t, do(t, bob, "GET", "/api/me", ""), 200)
	requireError(t, do(t, h, "POST", "/api/login", alice), 401)
	requireStatus(t, do(t, h, "POST", "/api/login", `{"username":"Alice","password":"`+next+`"}`), 200)
}
