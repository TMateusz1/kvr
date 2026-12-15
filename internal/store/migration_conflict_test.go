package store

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestV1ReviewEventsNameConflictRejected(t *testing.T) {
	for _, tc := range []struct {
		name string
		ddl  string
	}{
		{"table", `CREATE TABLE review_events (unrelated TEXT)`},
		{"view", `CREATE VIEW REVIEW_EVENTS AS SELECT 1 AS unrelated`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "v1.db")
			dsn := "file:" + path
			db, err := sql.Open("sqlite", dsn)
			if err != nil {
				t.Fatal(err)
			}
			for _, stmt := range []string{
				schema,
				`INSERT INTO cards (term, translation, due, interval, ease, reviews) VALUES ('t', 'x', 0, 0, 2.5, 0)`,
				tc.ddl,
				`PRAGMA user_version=1`,
			} {
				if _, err := db.Exec(stmt); err != nil {
					t.Fatal(err)
				}
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}

			if _, err := openDB(path); err == nil {
				t.Fatal("openDB accepted a v1 database with a conflicting review_events name")
			}

			db, err = sql.Open("sqlite", dsn)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = db.Close() }()
			var version, objects int
			if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
				t.Fatal(err)
			}
			if version != 1 {
				t.Errorf("user_version = %d, want 1 (database must stay unchanged)", version)
			}
			if err := db.QueryRow("SELECT count(*) FROM sqlite_schema WHERE name = 'review_events' COLLATE NOCASE").Scan(&objects); err != nil {
				t.Fatal(err)
			}
			if objects != 1 {
				t.Errorf("conflicting object count = %d, want 1 (object must survive)", objects)
			}
		})
	}
}
