package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRegistrationPersistence(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root)
	t.Setenv("XDG_DATA_HOME", root)
	st, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if st.Registration != (Registration{}) {
		t.Fatalf("registration not open by default: %+v", st.Registration)
	}
	for _, bad := range []Registration{
		{RequireToken: true},
		{RequireToken: true, AppToken: strings.Repeat("x", 257)},
		{RequireToken: true, AppToken: "  "},
		{RequireToken: true, AppToken: "bad\ntoken"},
	} {
		if err := st.SaveRegistration(bad); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
	if st.Registration != (Registration{}) {
		t.Fatal("rejected save changed registration")
	}
	gated := Registration{RequireToken: true, AppToken: "app-secret", TokenSet: true}
	if err := st.SaveRegistration(Registration{RequireToken: true, AppToken: " app-secret "}); err != nil {
		t.Fatal(err)
	}
	if st.Registration != gated {
		t.Fatalf("normalized registration = %+v", st.Registration)
	}
	next := filepath.Join(root, "next.db")
	if err := st.SavePath(next, func(string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveScheduler("fsrs"); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveAI(AI{Model: "demo"}); err != nil {
		t.Fatal(err)
	}
	reopened, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if reopened.Registration != gated || reopened.NextPath != next || reopened.Scheduler != "fsrs" || reopened.AI.Model != "demo" {
		t.Fatalf("other settings writes lost registration: %+v", reopened)
	}
	if err := reopened.SaveRegistration(Registration{RequireToken: true}); err != nil {
		t.Fatal(err)
	}
	if reopened.Registration != gated {
		t.Fatal("empty token dropped the saved one")
	}
	if err := reopened.SaveRegistration(Registration{}); err != nil {
		t.Fatal(err)
	}
	reopened, err = Load("")
	if err != nil {
		t.Fatal(err)
	}
	if reopened.Registration != (Registration{AppToken: "app-secret", TokenSet: true}) {
		t.Fatalf("disabling gating lost the saved token: %+v", reopened.Registration)
	}
}
