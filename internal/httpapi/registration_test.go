package httpapi_test

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"kvr/internal/httpapi"
	"kvr/internal/store"
)

func TestRegistrationGating(t *testing.T) {
	s := newTestStore(t)
	h := httpapi.New(s, fstest.MapFS{})
	admin := asUser(t, s, 1)
	rec := do(t, h, "GET", "/api/registration", "")
	requireStatus(t, rec, 200)
	if strings.TrimSpace(rec.Body.String()) != `{"requireToken":false}` {
		t.Fatal(rec.Body.String())
	}
	requireStatus(t, do(t, h, "POST", "/api/register", alice), 200)

	const endpoint = "/api/settings/registration"
	requireError(t, do(t, admin, "PUT", endpoint, `{}`), 400)
	requireError(t, do(t, admin, "PUT", endpoint, `{"requireToken":true}`), 400)
	requireError(t, do(t, admin, "PUT", endpoint, `{"requireToken":true,"appToken":"  "}`), 400)
	if s.Settings().Registration.RequireToken {
		t.Fatal("rejected save enabled gating")
	}
	rec = do(t, admin, "PUT", endpoint, `{"requireToken":true,"appToken":"app-secret"}`)
	requireStatus(t, rec, 200)
	for _, response := range []string{rec.Body.String(), do(t, admin, "GET", "/api/settings", "").Body.String()} {
		if strings.Contains(response, "app-secret") || strings.Contains(response, "appToken") || !strings.Contains(response, `"requireToken":true`) || !strings.Contains(response, `"tokenSet":true`) {
			t.Fatal("settings must expose only the presence of the saved token")
		}
	}
	rec = do(t, h, "GET", "/api/registration", "")
	requireStatus(t, rec, 200)
	if strings.TrimSpace(rec.Body.String()) != `{"requireToken":true}` {
		t.Fatal(rec.Body.String())
	}

	register := func(name, token string) string {
		body := `{"username":"` + name + `","password":"indigo marble coast spruce"`
		if token != "" {
			body += `,"appToken":"` + token + `"`
		}
		return body + `}`
	}
	requireError(t, do(t, h, "POST", "/api/register", register("Bob", "")), 403)
	requireError(t, do(t, h, "POST", "/api/register", register("Bob", "wrong")), 403)
	requireStatus(t, do(t, h, "POST", "/api/register", register("Bob", "app-secret")), 200)
	requireStatus(t, do(t, admin, "PUT", endpoint, `{"requireToken":true,"appToken":""}`), 200)
	requireStatus(t, do(t, h, "POST", "/api/register", register("Carol", "app-secret")), 200)
	requireStatus(t, do(t, admin, "PUT", endpoint, `{"requireToken":true,"appToken":"replacement"}`), 200)
	requireError(t, do(t, h, "POST", "/api/register", register("Eve", "app-secret")), 403)
	requireStatus(t, do(t, h, "POST", "/api/register", register("Eve", "replacement")), 200)
	requireStatus(t, do(t, admin, "PUT", endpoint, `{"requireToken":false}`), 200)
	requireStatus(t, do(t, h, "POST", "/api/register", register("Dave", "")), 200)
}

func TestRegistrationFailsClosed(t *testing.T) {
	s := newTestStore(t)
	if err := os.WriteFile(s.Settings().ConfigPath, []byte("[registration]\nrequire_token = true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := store.Open("")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	if reg := reopened.Settings().Registration; !reg.RequireToken || reg.TokenSet {
		t.Fatalf("blank token opened gating: %+v", reg)
	}
	h := httpapi.New(reopened, fstest.MapFS{})
	requireError(t, do(t, h, "POST", "/api/register", alice), 403)
	requireError(t, do(t, h, "POST", "/api/register", strings.Replace(alice, `}`, `,"appToken":"anything"}`, 1)), 403)
}
