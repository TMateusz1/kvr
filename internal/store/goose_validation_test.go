package store

import "testing"

// TestOpenRejectsForeignGooseHistory forges bookkeeping that Goose could not have written
// by a closed store and checks that neither Open nor SetPath accepts the file.
func TestOpenRejectsForeignGooseHistory(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stmts []string
	}{
		{"newer release", []string{`INSERT INTO goose_db_version (version_id, is_applied) VALUES (5, 1)`}},
		{"migration 4 missing", []string{`DELETE FROM goose_db_version WHERE version_id = 4`}},
		{"version 0 absent", []string{`DELETE FROM goose_db_version WHERE version_id = 0`}},
		{"foreign columns", []string{`ALTER TABLE goose_db_version RENAME COLUMN tstamp TO ts`}},
		{"view instead of table", []string{
			"DROP TABLE goose_db_version",
			`CREATE VIEW goose_db_version AS SELECT 1 AS id, 1 AS version_id, 1 AS is_applied, 0 AS tstamp`,
		}},
		{"history ahead of schema", []string{`PRAGMA user_version=1`}},
		{"sequence without goose", []string{
			"DROP TABLE goose_db_version", "DROP TABLE cards", "DROP TABLE review_events", "DROP TABLE decks", "DROP TABLE sessions", "DROP TABLE users", "PRAGMA user_version=0",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTestStore(t)
			path := s.Settings().DBPath
			for _, stmt := range tc.stmts {
				mustExec(t, s.db, stmt)
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}

			if _, err := Open(path); err == nil {
				t.Fatal("Open accepted a database Goose never migrated")
			}
			other := openTestStore(t)
			if err := other.SetPath(path); err == nil {
				t.Fatal("SetPath accepted a database Goose never migrated")
			}
		})
	}
}
