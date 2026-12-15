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

func TestLoadHomeFallback(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", root)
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
