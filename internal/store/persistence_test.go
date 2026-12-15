package store_test

import (
	"os"
	"path/filepath"
	"testing"

	"kvr/internal/store"
	"kvr/internal/study"
)

func TestSwitchAndReturn(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(root, "data"))
	open := func(path string) *store.Store {
		t.Helper()
		db, err := store.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		return db
	}
	closeStore := func(db *store.Store) {
		t.Helper()
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
	}
	db := open("")
	orig := db.Settings()
	if orig.DBPath != filepath.Join(root, "data", "kvr", "flashcards.db") || orig.ConfigPath != filepath.Join(root, "config", "kvr", "config.toml") {
		t.Fatal(orig)
	}
	card, err := db.ForUser(1).Create(study.Card{Term: "żółć", Translation: "bile"})
	if err != nil {
		t.Fatal(err)
	}
	reviewed, err := db.ForUser(1).Review(card.ID, 3)
	if err != nil {
		t.Fatal(err)
	}
	next := filepath.Join(root, "Google Drive", "słówka #1.db")
	if err := db.SetPath(next); err != nil {
		t.Fatal(err)
	}
	if db.Settings().DBPath != orig.DBPath || db.Settings().NextPath != next {
		t.Fatal(db.Settings())
	}
	for _, bad := range []string{"relative.db", root, filepath.Join(orig.ConfigPath, "x.db")} {
		if err := db.SetPath(bad); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	closeStore(db)
	if _, err := os.Stat(next); err != nil {
		t.Fatal(err)
	}
	db = open("")
	if db.Settings().DBPath != next {
		t.Fatal(db.Settings())
	}
	cards, err := db.ForUser(1).List()
	if err != nil || len(cards) != 8 {
		t.Fatalf("new database: %v %v", cards, err)
	}
	closeStore(db)
	db = open(orig.DBPath)
	defer closeStore(db)
	if !db.Settings().Override || db.SetPath(next) == nil {
		t.Fatal("override must lock settings")
	}
	cards, err = db.ForUser(1).List()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cards {
		if c.ID == card.ID && c.Term == card.Term && c.Reviews == 1 && c.Due == reviewed.Due {
			return
		}
	}
	t.Fatal("review did not persist")
}
