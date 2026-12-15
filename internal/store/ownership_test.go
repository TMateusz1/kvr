package store

import (
	"database/sql"
	"errors"
	"testing"

	"kvr/internal/study"
)

func insertTestUser(t *testing.T, s *Store, username string) int64 {
	t.Helper()
	res, err := s.db.Exec(`INSERT INTO users (username, password_hash, admin) VALUES (?, 'hash', 0)`, username)
	if err != nil {
		t.Fatalf("insert user %q: %v", username, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestMigrateV4ToV5(t *testing.T) {
	s := openTestStore(t)
	path := s.Settings().DBPath
	s.now = func() int64 { return 500 }

	second, err := s.ForUser(1).CreateDeck("Music", "Intervals")
	if err != nil {
		t.Fatal(err)
	}
	card, err := s.ForUser(1).Create(study.Card{DeckID: second.ID, Term: "Octave", Translation: "12 semitones"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ForUser(1).Review(card.ID, study.RatingAgain); err != nil {
		t.Fatal(err)
	}

	// Downgrade the database back to a genuine v4 shape before reopening.
	mustExec(t, s.db, "ALTER TABLE decks DROP COLUMN owner_id")
	mustExec(t, s.db, "DROP TABLE sessions")
	mustExec(t, s.db, "DROP TABLE users")
	mustExec(t, s.db, "DELETE FROM goose_db_version WHERE version_id = 3")
	mustExec(t, s.db, "PRAGMA user_version=4")
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	upgraded, err := Open(path)
	if err != nil {
		t.Fatalf("Open v4 database: %v", err)
	}
	t.Cleanup(func() { _ = upgraded.Close() })

	var version, gooseMax int
	if err := upgraded.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 5 {
		t.Fatalf("user_version = %d (%v), want 5", version, err)
	}
	if err := upgraded.db.QueryRow("SELECT MAX(version_id) FROM goose_db_version WHERE is_applied = 1").Scan(&gooseMax); err != nil || gooseMax != 3 {
		t.Fatalf("goose max version = %d (%v), want 3", gooseMax, err)
	}

	// Reserved admin row 1.
	var username, hash string
	var admin int
	if err := upgraded.db.QueryRow("SELECT username, password_hash, admin FROM users WHERE id = 1").Scan(&username, &hash, &admin); err != nil {
		t.Fatalf("read admin row: %v", err)
	}
	if username != "admin" || hash != "" || admin != 1 {
		t.Fatalf("admin row = (%q, %q, %d), want (admin, '', 1)", username, hash, admin)
	}

	// Case-insensitive username uniqueness and AUTOINCREMENT starting at 2.
	if _, err := upgraded.db.Exec(`INSERT INTO users (username, password_hash, admin) VALUES ('ADMIN', 'x', 0)`); err == nil {
		t.Fatal("users accepted case-insensitive duplicate username")
	}
	nextID := insertTestUser(t, upgraded, "alice")
	if nextID != 2 {
		t.Fatalf("next user id = %d, want 2", nextID)
	}

	// Sessions table constraints: PK on token_hash and FK to users(id).
	if _, err := upgraded.db.Exec(`INSERT INTO sessions (token_hash, user_id, expires) VALUES (X'0102', 999, 1000)`); err == nil {
		t.Fatal("sessions accepted nonexistent user_id")
	}
	if _, err := upgraded.db.Exec(`INSERT INTO sessions (token_hash, user_id, expires) VALUES (X'0102', 1, 1000)`); err != nil {
		t.Fatalf("insert valid session: %v", err)
	}
	if _, err := upgraded.db.Exec(`INSERT INTO sessions (token_hash, user_id, expires) VALUES (X'0102', 2, 2000)`); err == nil {
		t.Fatal("sessions accepted duplicate token_hash")
	}

	// Decks migrated to owner 1 with NOT NULL and FK enforced.
	if _, err := upgraded.db.Exec(`INSERT INTO decks (title, description, owner_id) VALUES ('Bad', '', NULL)`); err == nil {
		t.Fatal("decks accepted NULL owner_id")
	}
	if _, err := upgraded.db.Exec(`INSERT INTO decks (title, description, owner_id) VALUES ('Bad', '', 999)`); err == nil {
		t.Fatal("decks accepted nonexistent owner_id")
	}

	adminCol := upgraded.ForUser(1)
	decks, err := adminCol.Decks()
	if err != nil || len(decks) != 2 || decks[1] != second {
		t.Fatalf("migrated admin decks = %+v, %v", decks, err)
	}
	gotCard, err := adminCol.Card(t.Context(), card.ID)
	if err != nil || gotCard.DeckID != second.ID || gotCard.Reviews != 1 {
		t.Fatalf("migrated card = %+v, %v", gotCard, err)
	}
	events, err := adminCol.Events()
	if err != nil || len(events) != 1 || events[0].DeckID != second.ID || events[0].CardID != card.ID {
		t.Fatalf("migrated events = %+v, %v", events, err)
	}
}

func TestV4OwnershipNameConflictRejected(t *testing.T) {
	for _, tc := range []struct {
		name string
		ddl  string
	}{
		{"users table", `CREATE TABLE users (x TEXT)`},
		{"sessions view", `CREATE VIEW SESSIONS AS SELECT 1 AS x`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTestStore(t)
			path := s.Settings().DBPath
			mustExec(t, s.db, "ALTER TABLE decks DROP COLUMN owner_id")
			mustExec(t, s.db, "DROP TABLE sessions")
			mustExec(t, s.db, "DROP TABLE users")
			mustExec(t, s.db, "DELETE FROM goose_db_version WHERE version_id = 3")
			mustExec(t, s.db, tc.ddl)
			mustExec(t, s.db, "PRAGMA user_version=4")
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}

			if _, err := Open(path); err == nil {
				t.Fatalf("Open accepted v4 database with conflicting %s", tc.name)
			}

			raw, err := sql.Open("sqlite", path)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = raw.Close() }()
			var version int
			if err := raw.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 4 {
				t.Fatalf("user_version = %d (%v), want unchanged 4", version, err)
			}
		})
	}
}

func TestForUserIsolationAndDefaults(t *testing.T) {
	s := openTestStore(t)
	s.now = func() int64 { return 1000 }

	aliceID := insertTestUser(t, s, "alice")
	bobID := insertTestUser(t, s, "bob") // no decks

	admin := s.ForUser(1)
	alice := s.ForUser(aliceID)
	bob := s.ForUser(bobID)
	ctx := t.Context()

	// Empty state for new users.
	if decks, err := bob.Decks(); err != nil || decks == nil || len(decks) != 0 {
		t.Fatalf("bob decks = %#v, %v", decks, err)
	}
	if cards, err := bob.List(); err != nil || cards == nil || len(cards) != 0 {
		t.Fatalf("bob cards = %#v, %v", cards, err)
	}
	if events, err := bob.Events(); err != nil || events == nil || len(events) != 0 {
		t.Fatalf("bob events = %#v, %v", events, err)
	}
	if _, err := bob.Deck(0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("bob default deck = %v, want ErrNotFound", err)
	}
	if _, err := bob.Create(study.Card{Term: "a", Translation: "b"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("bob create without deck = %v, want ErrNotFound", err)
	}
	if _, err := bob.CreateBatch(ctx, []study.Card{{Term: "a", Translation: "b"}}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("bob batch without deck = %v, want ErrNotFound", err)
	}
	if _, err := bob.FrequentMistakes(ctx, 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("bob mistakes without deck = %v, want ErrNotFound", err)
	}
	if _, err := s.ForUser(999).CreateDeck("Orphan", ""); err == nil {
		t.Fatal("CreateDeck succeeded for nonexistent user")
	}

	// Alice creates two decks; deck 0 resolves to her first owned deck, not deck 1.
	aliceDeck1, err := alice.CreateDeck("Spanish", "Basic words")
	if err != nil {
		t.Fatal(err)
	}
	aliceDeck2, err := alice.CreateDeck("Verbs", "Infinitives")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := alice.Deck(0); err != nil || got != aliceDeck1 {
		t.Fatalf("alice Deck(0) = %+v, %v; want %+v", got, err, aliceDeck1)
	}
	if got, err := admin.Deck(0); err != nil || got.ID != study.DefaultDeckID {
		t.Fatalf("admin Deck(0) = %+v, %v; want deck 1", got, err)
	}

	// Deck isolation across users.
	if decks, err := admin.Decks(); err != nil || len(decks) != 1 || decks[0].ID != 1 {
		t.Fatalf("admin decks = %+v, %v", decks, err)
	}
	if decks, err := alice.Decks(); err != nil || len(decks) != 2 || decks[0] != aliceDeck1 || decks[1] != aliceDeck2 {
		t.Fatalf("alice decks = %+v, %v", decks, err)
	}
	if _, err := alice.Deck(1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("alice reading admin deck = %v, want ErrNotFound", err)
	}
	if _, err := admin.Deck(aliceDeck1.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("admin reading alice deck = %v, want ErrNotFound", err)
	}
	if _, err := alice.UpdateDeck(1, "Hijack", ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("alice updating admin deck = %v, want ErrNotFound", err)
	}
	if d, err := admin.Deck(1); err != nil || d.Title != "World capitals" {
		t.Fatalf("admin deck mutated: %+v, %v", d, err)
	}

	// Create and CreateBatch default DeckID=0 to first owned deck and reject foreign decks.
	aliceCard, err := alice.Create(study.Card{Term: "hola", Translation: "hello"})
	if err != nil {
		t.Fatal(err)
	}
	if aliceCard.DeckID != aliceDeck1.ID {
		t.Fatalf("alice default card deck = %d, want %d", aliceCard.DeckID, aliceDeck1.ID)
	}
	if _, err := alice.Create(study.Card{DeckID: 1, Term: "sneak", Translation: "x"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("alice creating card in admin deck = %v, want ErrNotFound", err)
	}

	batch, err := alice.CreateBatch(ctx, []study.Card{
		{Term: "adios", Translation: "bye"},
		{DeckID: aliceDeck2.ID, Term: "hablar", Translation: "speak"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(batch) != 2 || batch[0].DeckID != aliceDeck1.ID || batch[1].DeckID != aliceDeck2.ID {
		t.Fatalf("alice batch = %+v", batch)
	}
	// Batch containing a foreign deck rolls back completely.
	if _, err := alice.CreateBatch(ctx, []study.Card{
		{DeckID: aliceDeck1.ID, Term: "ok", Translation: "ok"},
		{DeckID: 1, Term: "foreign", Translation: "no"},
	}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("alice foreign batch = %v, want ErrNotFound", err)
	}

	// List and Card (AI hint) isolation.
	if cards, err := alice.List(); err != nil || len(cards) != 3 {
		t.Fatalf("alice cards = %d (%v), want 3", len(cards), err)
	}
	if cards, err := admin.List(); err != nil || len(cards) != 8 {
		t.Fatalf("admin cards = %d (%v), want 8", len(cards), err)
	}
	if _, err := alice.Card(ctx, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("alice Card(admin) = %v, want ErrNotFound", err)
	}
	if _, err := admin.Card(ctx, aliceCard.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("admin Card(alice) = %v, want ErrNotFound", err)
	}
	if got, err := alice.Card(ctx, aliceCard.ID); err != nil || got.ID != aliceCard.ID {
		t.Fatalf("alice Card(own) = %+v, %v", got, err)
	}

	// Update isolation: cannot edit foreign card or move own card to foreign/missing deck.
	if _, err := alice.Update(1, study.Card{Term: "pwn", Translation: "pwn"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("alice updating admin card = %v, want ErrNotFound", err)
	}
	if _, err := alice.Update(aliceCard.ID, study.Card{DeckID: 1, Term: "hola", Translation: "hello"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("alice moving card to admin deck = %v, want ErrNotFound", err)
	}
	if _, err := alice.Update(aliceCard.ID, study.Card{DeckID: 999, Term: "hola", Translation: "hello"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("alice moving card to missing deck = %v, want ErrNotFound", err)
	}
	// Updating own card with DeckID=0 preserves its current deck; moving to own second deck works.
	moved, err := alice.Update(aliceCard.ID, study.Card{DeckID: aliceDeck2.ID, Term: "hola!", Translation: "hello!"})
	if err != nil || moved.DeckID != aliceDeck2.ID {
		t.Fatalf("alice move to own deck = %+v, %v", moved, err)
	}
	kept, err := alice.Update(aliceCard.ID, study.Card{Term: "hola", Translation: "hello"})
	if err != nil || kept.DeckID != aliceDeck2.ID {
		t.Fatalf("alice update keeping deck = %+v, %v", kept, err)
	}
	// Move back to aliceDeck1 for mistake tests.
	if _, err := alice.Update(aliceCard.ID, study.Card{DeckID: aliceDeck1.ID, Term: "hola", Translation: "hello"}); err != nil {
		t.Fatal(err)
	}

	// Review, Practice, Events, FrequentMistakes isolation.
	if _, err := alice.Review(1, study.RatingAgain); !errors.Is(err, ErrNotFound) {
		t.Fatalf("alice reviewing admin card = %v, want ErrNotFound", err)
	}
	if _, err := alice.Practice(1, study.RatingHard, "weak"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("alice practicing admin card = %v, want ErrNotFound", err)
	}
	if err := alice.Delete(1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("alice deleting admin card = %v, want ErrNotFound", err)
	}

	if _, err := admin.Review(1, study.RatingAgain); err != nil {
		t.Fatal(err)
	}
	if _, err := alice.Review(aliceCard.ID, study.RatingAgain); err != nil {
		t.Fatal(err)
	}
	if _, err := alice.Practice(batch[1].ID, study.RatingHard, "weak"); err != nil {
		t.Fatal(err)
	}

	// FrequentMistakes (AI summary): 0 defaults to first owned deck; foreign deck returns ErrNotFound.
	aliceMistakes, err := alice.FrequentMistakes(ctx, 0)
	if err != nil || len(aliceMistakes) != 1 || aliceMistakes[0].Term != "hola" {
		t.Fatalf("alice FrequentMistakes(0) = %+v, %v", aliceMistakes, err)
	}
	aliceDeck2Mistakes, err := alice.FrequentMistakes(ctx, aliceDeck2.ID)
	if err != nil || len(aliceDeck2Mistakes) != 1 || aliceDeck2Mistakes[0].Term != "hablar" {
		t.Fatalf("alice FrequentMistakes(deck2) = %+v, %v", aliceDeck2Mistakes, err)
	}
	if _, err := alice.FrequentMistakes(ctx, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("alice FrequentMistakes(admin deck) = %v, want ErrNotFound", err)
	}
	if _, err := admin.FrequentMistakes(ctx, aliceDeck1.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("admin FrequentMistakes(alice deck) = %v, want ErrNotFound", err)
	}

	// Delete own card: events survive and stay scoped to owner.
	if err := alice.Delete(aliceCard.ID); err != nil {
		t.Fatal(err)
	}
	aliceEvents, err := alice.Events()
	if err != nil || len(aliceEvents) != 2 {
		t.Fatalf("alice events = %+v, %v", aliceEvents, err)
	}
	adminEvents, err := admin.Events()
	if err != nil || len(adminEvents) != 1 || adminEvents[0].DeckID != 1 {
		t.Fatalf("admin events = %+v, %v", adminEvents, err)
	}
}
