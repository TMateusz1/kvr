package store

import (
	"database/sql"
	"path/filepath"
	"testing"

	"kvr/internal/study"
)

func mustExec(t *testing.T, db *sql.DB, query string) {
	t.Helper()
	if _, err := db.Exec(query); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

func makeV1(t *testing.T, path string) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	mustExec(t, db, schema)
	mustExec(t, db, `INSERT INTO cards (term, translation, notes, due, interval, ease, reviews)
 VALUES ('old', 'stary', '', 111, 3, 2.5, 2)`)
	mustExec(t, db, "PRAGMA user_version=1")
}

func makeV2(t *testing.T, path string) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	mustExec(t, db, schema)
	mustExec(t, db, `INSERT INTO cards (term, translation, notes, due, interval, ease, reviews)
 VALUES ('old', 'stary', '', 111, 3, 2.5, 2)`)
	mustExec(t, db, reviewEventsSchema)
	mustExec(t, db, `INSERT INTO review_events (card_id, at, rating) VALUES (1, 500, 3)`)
	mustExec(t, db, "PRAGMA user_version=2")
}

func TestMigrateV1ToV5(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(root, "data"))
	path := filepath.Join(root, "v1.db")
	makeV1(t, path)

	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open v1 database: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })

	var version int
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 5 {
		t.Fatalf("user_version = %d (%v), want 5", version, err)
	}
	cards, err := s.ForUser(1).List()
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 1 {
		t.Fatalf("migration reseeded: %d cards, want the 1 existing card", len(cards))
	}
	c := cards[0]
	if c.Term != "old" || c.Translation != "stary" || c.Due != 111 || c.Interval != 3 || c.Ease != 2.5 || c.Reviews != 2 {
		t.Fatalf("migration changed scheduling: %+v", c)
	}
	events, err := s.ForUser(1).Events()
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 0 {
		t.Fatalf("migration fabricated history: %+v", events)
	}

	s.now = func() int64 { return 5000 }
	if _, err := s.ForUser(1).Review(c.ID, study.RatingGood); err != nil {
		t.Fatalf("review after migration: %v", err)
	}
	events, err = s.ForUser(1).Events()
	if err != nil {
		t.Fatal(err)
	}
	want := []ReviewEvent{{DeckID: 1, CardID: c.ID, At: 5000, Rating: study.RatingGood}}
	if len(events) != 1 || events[0] != want[0] {
		t.Fatalf("events = %+v, want %+v", events, want)
	}
}

func TestMigrateV2ToV5(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(root, "data"))
	path := filepath.Join(root, "v2.db")
	makeV2(t, path)

	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open v2 database: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })

	var version int
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 5 {
		t.Fatalf("user_version = %d (%v), want 5", version, err)
	}
	cards, err := s.ForUser(1).List()
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 1 {
		t.Fatalf("migration reseeded: %d cards, want the 1 existing card", len(cards))
	}
	c := cards[0]
	if c.Term != "old" || c.Translation != "stary" || c.Due != 111 || c.Interval != 3 || c.Ease != 2.5 || c.Reviews != 2 {
		t.Fatalf("migration changed scheduling: %+v", c)
	}
	requireEvents(t, s, []ReviewEvent{{DeckID: 1, CardID: c.ID, At: 500, Rating: study.RatingGood}})

	s.now = func() int64 { return 6000 }
	if _, err := s.ForUser(1).Practice(c.ID, study.RatingGood, "all"); err != nil {
		t.Fatalf("practice after migration: %v", err)
	}
	requireEvents(t, s, []ReviewEvent{
		{DeckID: 1, CardID: c.ID, At: 500, Rating: study.RatingGood},
		{DeckID: 1, CardID: c.ID, At: 6000, Rating: study.RatingGood, Practice: "all"},
	})
}

func TestOpenRejectsIncompatibleSchema(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*testing.T, *sql.DB)
	}{
		{"future version", func(t *testing.T, db *sql.DB) {
			mustExec(t, db, "PRAGMA user_version=6")
		}},
		{"missing owner on decks", func(t *testing.T, db *sql.DB) {
			mustExec(t, db, "ALTER TABLE decks DROP COLUMN owner_id")
		}},
		{"missing users table", func(t *testing.T, db *sql.DB) {
			mustExec(t, db, "PRAGMA foreign_keys=OFF")
			mustExec(t, db, "DROP TABLE users")
		}},
		{"missing sessions table", func(t *testing.T, db *sql.DB) {
			mustExec(t, db, "DROP TABLE sessions")
		}},
		{"missing admin user", func(t *testing.T, db *sql.DB) {
			mustExec(t, db, "PRAGMA foreign_keys=OFF")
			mustExec(t, db, "DELETE FROM users WHERE id = 1")
		}},
		{"missing deck description", func(t *testing.T, db *sql.DB) {
			mustExec(t, db, "ALTER TABLE decks DROP COLUMN description")
		}},
		{"missing deck on cards", func(t *testing.T, db *sql.DB) {
			mustExec(t, db, "ALTER TABLE cards DROP COLUMN deck_id")
		}},
		{"missing deck on events", func(t *testing.T, db *sql.DB) {
			mustExec(t, db, "ALTER TABLE review_events DROP COLUMN deck_id")
		}},
		{"missing practice column", func(t *testing.T, db *sql.DB) {
			mustExec(t, db, "ALTER TABLE review_events DROP COLUMN practice")
		}},
		{"missing events table", func(t *testing.T, db *sql.DB) {
			mustExec(t, db, "DROP TABLE review_events")
		}},
		{"missing event column", func(t *testing.T, db *sql.DB) {
			mustExec(t, db, "DROP TABLE review_events")
			mustExec(t, db, `CREATE TABLE review_events (
	id INTEGER PRIMARY KEY AUTOINCREMENT, card_id INTEGER NOT NULL, at INTEGER NOT NULL)`)
		}},
		{"missing card column", func(t *testing.T, db *sql.DB) {
			mustExec(t, db, "ALTER TABLE cards DROP COLUMN ease")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTestStore(t)
			path := s.Settings().DBPath
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			db, err := sql.Open("sqlite", path)
			if err != nil {
				t.Fatal(err)
			}
			tc.mutate(t, db)
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			if _, err := Open(path); err == nil {
				t.Fatal("Open accepted an incompatible database")
			}
		})
	}
}

func TestOpenRejectsCorruptV1(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(root, "data"))
	path := filepath.Join(root, "v1.db")
	makeV1(t, path)
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, db, "ALTER TABLE cards DROP COLUMN ease")
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path); err == nil {
		t.Fatal("Open accepted a v1 database with a missing column")
	}
}

func TestOpenRejectsForeignSchema(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(root, "data"))
	path := filepath.Join(root, "foreign.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, db, "CREATE TABLE other (x INTEGER)")
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path); err == nil {
		t.Fatal("Open accepted a non-KVR database")
	}
}

func TestSetPathAcceptsV1Database(t *testing.T) {
	s := openTestStore(t)
	path := filepath.Join(t.TempDir(), "v1.db")
	makeV1(t, path)
	if err := s.SetPath(path); err != nil {
		t.Fatalf("SetPath rejected a compatible v1 database: %v", err)
	}
}

func TestSetPathProbeRollsBack(t *testing.T) {
	s := openTestStore(t)
	next := filepath.Join(t.TempDir(), "next.db")
	if err := s.SetPath(next); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", next)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var version, objects int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow("SELECT count(*) FROM sqlite_schema").Scan(&objects); err != nil {
		t.Fatal(err)
	}
	if version != 0 || objects != 0 {
		t.Fatalf("validation probe committed: user_version %d, %d schema objects", version, objects)
	}
}
