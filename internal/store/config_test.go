package store

import (
	"os"
	"path/filepath"
	"testing"

	"kvr/internal/study"

	"github.com/pelletier/go-toml/v2"
)

type diskConfig struct {
	DBPath string `toml:"db_path"`
}

func readConfig(t *testing.T, path string) diskConfig {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	var cfg diskConfig
	if err := toml.Unmarshal(data, &cfg); err != nil {
		t.Fatalf("parse config: %v", err)
	}
	return cfg
}

func TestOverrideBlocksSetPath(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(root, "data"))
	override := filepath.Join(root, "override", "cards.db")

	s, err := Open(override)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })

	st := s.Settings()
	if !st.Override {
		t.Error("Override = false with override path")
	}
	if st.DBPath != override {
		t.Errorf("DBPath = %q, want %q", st.DBPath, override)
	}
	if want := filepath.Join(root, "data", "kvr", "flashcards.db"); st.NextPath != want {
		t.Errorf("NextPath = %q, want config default %q", st.NextPath, want)
	}
	if err := s.SetPath(filepath.Join(root, "other.db")); err == nil {
		t.Error("SetPath during override: want error")
	}
	if cfg := readConfig(t, st.ConfigPath); cfg.DBPath != st.NextPath {
		t.Errorf("config changed during override: %q", cfg.DBPath)
	}
}

func TestSetPathSwitchesOnRestartWithoutCopy(t *testing.T) {
	s := openTestStore(t)
	if _, err := s.ForUser(1).Create(study.Card{Term: "custom", Translation: "x"}); err != nil {
		t.Fatal(err)
	}
	active := s.Settings().DBPath
	next := filepath.Join(t.TempDir(), "next", "cards.db")

	if err := s.SetPath(next); err != nil {
		t.Fatal(err)
	}
	st := s.Settings()
	if st.DBPath != active {
		t.Errorf("DBPath changed before restart: %q, want %q", st.DBPath, active)
	}
	if st.NextPath != next {
		t.Errorf("NextPath = %q, want %q", st.NextPath, next)
	}
	if cfg := readConfig(t, st.ConfigPath); cfg.DBPath != next {
		t.Errorf("config db_path = %q, want %q", cfg.DBPath, next)
	}

	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s2, err := Open("")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s2.Close() })
	if got := s2.Settings().DBPath; got != next {
		t.Errorf("after restart DBPath = %q, want %q", got, next)
	}
	cards, err := s2.ForUser(1).List()
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 8 {
		t.Fatalf("new database has %d cards, want 8 fresh seeds", len(cards))
	}
	for _, c := range cards {
		if c.Term == "custom" {
			t.Error("card copied to new database; switch must not copy")
		}
	}
}

func TestSetPathRejectsInvalidPaths(t *testing.T) {
	s := openTestStore(t)
	root := t.TempDir()

	garbage := filepath.Join(root, "garbage.db")
	if err := os.WriteFile(garbage, []byte("this is definitely not a sqlite database"), 0o644); err != nil {
		t.Fatal(err)
	}
	readOnly := filepath.Join(root, "readonly.db")
	if err := os.WriteFile(readOnly, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.SetPath(readOnly); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(readOnly, 0o444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(readOnly, 0o644) })

	dir := filepath.Join(root, "adir")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}

	before := s.Settings().NextPath
	for _, path := range []string{
		"relative.db",
		"/",
		dir + string(filepath.Separator),
		dir,
		garbage,
		readOnly,
	} {
		if err := s.SetPath(path); err == nil {
			t.Errorf("SetPath(%q): want error", path)
		}
		if got := s.Settings().NextPath; got != before {
			t.Errorf("SetPath(%q) changed NextPath to %q", path, got)
		}
	}
	if cfg := readConfig(t, s.Settings().ConfigPath); cfg.DBPath != readOnly {
		t.Errorf("config db_path = %q, want last valid path %q", cfg.DBPath, readOnly)
	}
}

func TestDatabasePragmasAndSettingsConcurrency(t *testing.T) {
	s := openTestStore(t)
	for name, want := range map[string]string{"journal_mode": "delete", "synchronous": "2", "busy_timeout": "5000", "user_version": "6"} {
		var got string
		if err := s.db.QueryRow("PRAGMA " + name).Scan(&got); err != nil || got != want {
			t.Fatalf("%s = %s, expected %s (%v)", name, got, want, err)
		}
	}
	path := filepath.Join(t.TempDir(), "next.db")
	done := make(chan error, 1)
	go func() { done <- s.SetPath(path) }()
	for range 500 {
		_ = s.Settings()
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestSetSchedulerPersists(t *testing.T) {
	s := openTestStore(t)
	if got := s.Settings().Scheduler; got != "sm2" {
		t.Fatalf("default scheduler = %q, want sm2", got)
	}
	if err := s.SetScheduler("fsrs"); err != nil {
		t.Fatal(err)
	}
	if got := s.Settings().Scheduler; got != "fsrs" {
		t.Fatalf("scheduler = %q, want fsrs", got)
	}
	if err := s.SetScheduler("bogus"); err == nil {
		t.Fatal("accepted invalid scheduler")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open("")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	if got := reopened.Settings().Scheduler; got != "fsrs" {
		t.Fatalf("scheduler after reopen = %q, want fsrs", got)
	}
}
