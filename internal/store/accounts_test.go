package store

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestBootstrapAndExpiry(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	s, err := Open(filepath.Join(t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	if _, err = s.Login("admin", ""); !errors.Is(err, ErrCredentials) {
		t.Fatal("uninitialized admin accessible")
	}
	if _, err = s.BootstrapAdmin("weak"); !errors.Is(err, ErrPassword) {
		t.Fatal("accepted weak password")
	}
	pass, err := s.BootstrapAdmin("")
	if err != nil || pass == "" {
		t.Fatal("no generated password", err)
	}
	if again, err := s.BootstrapAdmin("changed"); err != nil || again != "" {
		t.Fatal("repeated bootstrap", err)
	}
	u, err := s.Login("ADMIN", pass)
	if err != nil || !u.Admin || u.ID != 1 {
		t.Fatal("admin login failed", err)
	}
	now := s.now()
	s.now = func() int64 { return now }
	token, err := s.NewSession(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := s.Session(token); err != nil || got != u {
		t.Fatal("bad session", err)
	}
	now += int64(SessionLifetime / time.Second)
	if _, err = s.Session(token); !errors.Is(err, ErrCredentials) {
		t.Fatal("expired session accepted")
	}
	const next = "bright orchid castle river"
	if err := s.ChangePassword(u.ID, pass, next, token); !errors.Is(err, ErrSessionExpired) {
		t.Fatal("password change with expired session", err)
	}
	fresh, err := s.NewSession(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ChangePassword(u.ID, pass, next, fresh); err != nil {
		t.Fatal(err)
	}
	if changed, err := s.Login("admin", next); err != nil || changed != u {
		t.Fatal("admin login after password change", err)
	}
}
