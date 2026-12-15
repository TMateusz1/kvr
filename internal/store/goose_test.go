package store

import (
	"testing"

	"kvr/internal/study"
)

// requireBaseline asserts that a start recorded the v3 baseline exactly once, left the
// schema marked at version 3 and holds len(seeds) cards, adopted or freshly seeded.
func requireBaseline(t *testing.T, s *Store) {
	t.Helper()
	const query = `SELECT (SELECT count(*) FROM goose_db_version WHERE version_id = 1 AND is_applied = 1), (SELECT * FROM pragma_user_version()), (SELECT count(*) FROM cards)`
	var rows, version, cards int
	if err := s.db.QueryRow(query).Scan(&rows, &version, &cards); err != nil {
		t.Fatal(err)
	}
	if rows != 1 || version != 3 || cards != len(seeds) {
		t.Fatalf("baseline rows = %d, user_version = %d, cards = %d, want 1, 3 and %d", rows, version, cards, len(seeds))
	}
}

// TestGooseAdoptsLegacyV3 covers a collection from a release that only tracked
// user_version. Adoption records the baseline without DDL, reseeding or data loss.
func TestGooseAdoptsLegacyV3(t *testing.T) {
	s := openTestStore(t)
	path := s.Settings().DBPath
	mustExec(t, s.db, `INSERT INTO review_events (card_id, at, rating, practice) VALUES (1, 700, 2, 'weak')`)
	mustExec(t, s.db, "DROP TABLE goose_db_version")
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	adopted, err := Open(path)
	if err != nil {
		t.Fatalf("Open a pre-Goose database: %v", err)
	}
	requireBaseline(t, adopted)
	adopted.now = func() int64 { return 800 }
	if _, err := adopted.Practice(2, study.RatingAgain, "mistakes"); err != nil {
		t.Fatalf("practice after adoption: %v", err)
	}
	requireEvents(t, adopted, []ReviewEvent{
		{CardID: 1, At: 700, Rating: study.RatingHard, Practice: "weak"},
		{CardID: 2, At: 800, Rating: study.RatingAgain, Practice: "mistakes"},
	})
	if err := adopted.Close(); err != nil {
		t.Fatal(err)
	}
}

// TestGooseRecoversInterruptedBaseline covers a start that died after Goose wrote its
// bookkeeping but before the baseline committed.
func TestGooseRecoversInterruptedBaseline(t *testing.T) {
	s := openTestStore(t)
	path := s.Settings().DBPath
	mustExec(t, s.db, "DROP TABLE review_events")
	mustExec(t, s.db, "DROP TABLE cards")
	mustExec(t, s.db, "DELETE FROM goose_db_version WHERE version_id = 1")
	mustExec(t, s.db, "PRAGMA user_version=0")
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	// The second start proves a recovered baseline is never replayed or reseeded.
	for _, start := range []string{"recovery", "restart"} {
		fresh, err := Open(path)
		if err != nil {
			t.Fatalf("Open after an interrupted baseline (%s): %v", start, err)
		}
		requireBaseline(t, fresh)
		requireEvents(t, fresh, nil)
		if err := fresh.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
