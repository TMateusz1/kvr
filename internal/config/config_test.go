package config

import (
	"path/filepath"
	"testing"
)

func TestLoadCreatesConfigAndDefaults(t *testing.T) {
	root := t.TempDir()
	cfgHome := filepath.Join(root, "config")
	dataHome := filepath.Join(root, "data")
	t.Setenv("XDG_CONFIG_HOME", cfgHome)
	t.Setenv("XDG_DATA_HOME", dataHome)

	st, err := Load("")
	if err != nil {
		t.Fatal(err)
	}

	wantCfg := filepath.Join(cfgHome, "kvr", "config.toml")
	wantDB := filepath.Join(dataHome, "kvr", "flashcards.db")
	if st.ConfigPath != wantCfg {
		t.Errorf("ConfigPath = %q, want %q", st.ConfigPath, wantCfg)
	}
	if st.DBPath != wantDB || st.NextPath != wantDB {
		t.Errorf("DBPath/NextPath = %q/%q, want %q", st.DBPath, st.NextPath, wantDB)
	}
	if st.Override {
		t.Error("Override = true without -db or KVR_DB")
	}
	if cfg, err := loadOrCreateConfig(wantCfg); err != nil || cfg.DBPath != wantDB {
		t.Errorf("config db_path = %q, want %q", cfg.DBPath, wantDB)
	}
}

func TestSchedulerSettings(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(root, "data"))

	st, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if st.Scheduler != "sm2" {
		t.Fatalf("default Scheduler = %q, want sm2", st.Scheduler)
	}
	if err := st.SaveScheduler(" FSRS "); err != nil {
		t.Fatal(err)
	}
	if st.Scheduler != "fsrs" {
		t.Fatalf("SaveScheduler kept %q, want fsrs", st.Scheduler)
	}
	for _, bad := range []string{"", "bogus", "sm-2"} {
		if err := st.SaveScheduler(bad); err == nil {
			t.Errorf("SaveScheduler(%q): want error", bad)
		}
	}
	if st.Scheduler != "fsrs" {
		t.Fatalf("rejected save changed Scheduler to %q", st.Scheduler)
	}

	next := filepath.Join(root, "next.db")
	if err := st.SavePath(next, func(string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveAI(AI{Model: " demo "}); err != nil {
		t.Fatal(err)
	}
	reloaded, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Scheduler != "fsrs" {
		t.Fatalf("SavePath/SaveAI lost Scheduler: %q", reloaded.Scheduler)
	}
	if reloaded.NextPath != next || reloaded.AI.Model != "demo" {
		t.Fatalf("scheduler save lost path or AI settings: %+v", reloaded)
	}
}

func TestLoadHomeFallback(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("USERPROFILE", root)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", "")

	st, err := Load("")
	if err != nil {
		t.Fatal(err)
	}

	if want := filepath.Join(root, ".config", "kvr", "config.toml"); st.ConfigPath != want {
		t.Errorf("ConfigPath = %q, want %q", st.ConfigPath, want)
	}
	if want := filepath.Join(root, ".local", "share", "kvr", "flashcards.db"); st.DBPath != want {
		t.Errorf("DBPath = %q, want %q", st.DBPath, want)
	}
}
