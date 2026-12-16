package store

import (
	"errors"
	"testing"

	"kvr/internal/study"
)

func TestReviewDirectionIndependent(t *testing.T) {
	s := openTestStore(t)
	s.now = func() int64 { return 1000 }
	c, err := s.ForUser(1).Create(study.Card{Term: "x", Translation: "y"})
	if err != nil {
		t.Fatal(err)
	}
	fwd, err := s.ForUser(1).Review(c.ID, study.RatingGood)
	if err != nil {
		t.Fatal(err)
	}
	if fwd.RevDue != 1000 || fwd.RevReviews != 0 || fwd.RevEase != study.DefaultEase {
		t.Fatalf("forward review touched reverse state: %+v", fwd)
	}

	s.now = func() int64 { return 2000 }
	rev, err := s.ForUser(1).ReviewDirection(c.ID, study.RatingGood, true)
	if err != nil {
		t.Fatal(err)
	}
	if rev.RevDue != 2000+3*86400 || rev.RevInterval != 3 || rev.RevReviews != 1 {
		t.Fatalf("reverse review = %+v, want interval 3, due %d, reviews 1", rev, 2000+3*86400)
	}
	if rev.Due != fwd.Due || rev.Interval != fwd.Interval || rev.Ease != fwd.Ease || rev.Reviews != fwd.Reviews {
		t.Fatalf("reverse review changed forward state: %+v", rev)
	}
	stored, err := s.ForUser(1).Card(t.Context(), c.ID)
	if err != nil || stored != rev {
		t.Fatalf("stored card %+v (%v) differs from returned %+v", stored, err, rev)
	}
	requireEvents(t, s, []ReviewEvent{
		{DeckID: 1, CardID: c.ID, At: 1000, Rating: study.RatingGood},
		{DeckID: 1, CardID: c.ID, At: 2000, Rating: study.RatingGood, Reverse: true},
	})
}

func TestFSRSReviewAndBootstrap(t *testing.T) {
	s := openTestStore(t)
	clock := int64(10_000)
	s.now = func() int64 { return clock }
	c, err := s.ForUser(1).Create(study.Card{Term: "x", Translation: "y"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ForUser(1).Review(c.ID, study.RatingGood); err != nil {
		t.Fatal(err)
	}
	clock += 86400
	if _, err := s.ForUser(1).Review(c.ID, study.RatingAgain); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ForUser(1).Practice(c.ID, study.RatingAgain, "weak"); err != nil {
		t.Fatal(err)
	}

	if err := s.SetScheduler("fsrs"); err != nil {
		t.Fatal(err)
	}
	clock += 86400
	got, err := s.ForUser(1).Review(c.ID, study.RatingGood)
	if err != nil {
		t.Fatal(err)
	}
	// Bootstrap replayed the two scheduled ratings (one lapse) and ignored practice.
	if got.Stability <= 0 || got.Difficulty <= 0 || got.Lapses != 1 || got.Reviews != 3 || got.LastReview != clock {
		t.Fatalf("bootstrapped FSRS review = %+v", got)
	}
	if got.Interval < 1 || got.Due != clock+int64(got.Interval)*86400 {
		t.Fatalf("FSRS schedule = %+v", got)
	}

	// The reverse side has no history: it starts fresh without forward lapses.
	rev, err := s.ForUser(1).ReviewDirection(c.ID, study.RatingGood, true)
	if err != nil {
		t.Fatal(err)
	}
	if rev.RevReviews != 1 || rev.RevLapses != 0 || rev.RevStability <= 0 {
		t.Fatalf("fresh reverse FSRS review = %+v", rev)
	}
	if rev.Due != got.Due || rev.Stability != got.Stability || rev.Lapses != got.Lapses {
		t.Fatalf("reverse review changed forward FSRS state: %+v", rev)
	}
	stored, err := s.ForUser(1).Card(t.Context(), c.ID)
	if err != nil || stored != rev {
		t.Fatalf("stored card %+v (%v) differs from returned %+v", stored, err, rev)
	}
}

func TestSetSuspendedAndBury(t *testing.T) {
	s := openTestStore(t)
	s.now = func() int64 { return 1000 }
	c, err := s.ForUser(1).Create(study.Card{Term: "x", Translation: "y"})
	if err != nil {
		t.Fatal(err)
	}
	suspended, err := s.ForUser(1).SetSuspended(c.ID, true)
	if err != nil || !suspended.Suspended {
		t.Fatalf("suspend = %+v, %v", suspended, err)
	}
	stored, err := s.ForUser(1).Card(t.Context(), c.ID)
	if err != nil || !stored.Suspended {
		t.Fatalf("suspend not persisted: %+v, %v", stored, err)
	}
	unsuspended, err := s.ForUser(1).SetSuspended(c.ID, false)
	if err != nil || unsuspended.Suspended {
		t.Fatalf("unsuspend = %+v, %v", unsuspended, err)
	}

	buried, err := s.ForUser(1).Bury(c.ID, 0)
	if err != nil || buried.BuriedUntil != 1000+86400 {
		t.Fatalf("default bury = %+v, %v, want until %d", buried, err, 1000+86400)
	}
	explicit, err := s.ForUser(1).Bury(c.ID, 5000)
	if err != nil || explicit.BuriedUntil != 5000 {
		t.Fatalf("explicit bury = %+v, %v", explicit, err)
	}

	if _, err := s.ForUser(1).SetSuspended(999, true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("suspend missing = %v, want ErrNotFound", err)
	}
	if _, err := s.ForUser(1).Bury(999, 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("bury missing = %v, want ErrNotFound", err)
	}
	alice := s.ForUser(insertTestUser(t, s, "alice"))
	if _, err := alice.SetSuspended(c.ID, true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign suspend = %v, want ErrNotFound", err)
	}
	if _, err := alice.Bury(c.ID, 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign bury = %v, want ErrNotFound", err)
	}
}

func TestBulkAction(t *testing.T) {
	s := openTestStore(t)
	s.now = func() int64 { return 1000 }
	col := s.ForUser(1)
	dest, err := col.CreateDeck("Dest", "")
	if err != nil {
		t.Fatal(err)
	}
	a, err := col.Create(study.Card{Term: "a", Translation: "a"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := col.Create(study.Card{Term: "b", Translation: "b"})
	if err != nil {
		t.Fatal(err)
	}
	aliceDeck, err := s.ForUser(insertTestUser(t, s, "alice")).CreateDeck("Alice", "")
	if err != nil {
		t.Fatal(err)
	}

	cards, n, err := col.BulkAction([]int64{a.ID, b.ID, 999}, "suspend", 0)
	if err != nil || n != 2 || len(cards) != 2 || !cards[0].Suspended || !cards[1].Suspended {
		t.Fatalf("suspend = %+v, %d, %v", cards, n, err)
	}
	cards, n, err = col.BulkAction([]int64{a.ID}, "unsuspend", 0)
	if err != nil || n != 1 || len(cards) != 1 || cards[0].Suspended {
		t.Fatalf("unsuspend = %+v, %d, %v", cards, n, err)
	}

	cards, n, err = col.BulkAction([]int64{a.ID, b.ID}, "move", dest.ID)
	if err != nil || n != 2 || len(cards) != 2 || cards[0].DeckID != dest.ID || cards[1].DeckID != dest.ID {
		t.Fatalf("move = %+v, %d, %v", cards, n, err)
	}
	if _, _, err := col.BulkAction([]int64{a.ID}, "move", 999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("move to missing deck = %v, want ErrNotFound", err)
	}
	if _, _, err := col.BulkAction([]int64{a.ID}, "move", aliceDeck.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("move to foreign deck = %v, want ErrNotFound", err)
	}
	if _, _, err := col.BulkAction([]int64{a.ID}, "bogus", 0); err == nil {
		t.Fatal("accepted invalid action")
	}

	// A failure partway through rolls back the whole batch.
	mustExec(t, s.db, `CREATE TRIGGER reject_suspend BEFORE UPDATE OF suspended ON cards WHEN NEW.term='b'
	BEGIN SELECT RAISE(ABORT, 'rejected'); END`)
	if _, _, err := col.BulkAction([]int64{a.ID, b.ID}, "suspend", 0); err == nil {
		t.Fatal("expected trigger failure")
	}
	stored, err := col.Card(t.Context(), a.ID)
	if err != nil || stored.Suspended {
		t.Fatalf("batch not rolled back: %+v, %v", stored, err)
	}
	mustExec(t, s.db, "DROP TRIGGER reject_suspend")

	cards, n, err = col.BulkAction([]int64{a.ID, b.ID, 999}, "delete", 0)
	if err != nil || n != 2 || len(cards) != 0 {
		t.Fatalf("delete = %+v, %d, %v", cards, n, err)
	}
	if _, err := col.Card(t.Context(), a.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("deleted card still readable: %v", err)
	}
}

func TestBulkActionDuplicateIDs(t *testing.T) {
	s := openTestStore(t)
	s.now = func() int64 { return 1000 }
	col := s.ForUser(1)
	dest, err := col.CreateDeck("Dest", "")
	if err != nil {
		t.Fatal(err)
	}
	a, err := col.Create(study.Card{Term: "a", Translation: "a"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := col.Create(study.Card{Term: "b", Translation: "b"})
	if err != nil {
		t.Fatal(err)
	}

	cards, n, err := col.BulkAction([]int64{b.ID, a.ID, b.ID, 999, a.ID}, "suspend", 0)
	if err != nil || n != 2 || len(cards) != 2 {
		t.Fatalf("suspend = %+v, %d, %v, want 2 affected cards", cards, n, err)
	}
	if cards[0].ID != b.ID || cards[1].ID != a.ID || !cards[0].Suspended || !cards[1].Suspended {
		t.Fatalf("suspend = %+v, want b then a, both suspended", cards)
	}

	cards, n, err = col.BulkAction([]int64{a.ID, b.ID, a.ID}, "move", dest.ID)
	if err != nil || n != 2 || len(cards) != 2 {
		t.Fatalf("move = %+v, %d, %v, want 2 affected cards", cards, n, err)
	}
	if cards[0].ID != a.ID || cards[1].ID != b.ID || cards[0].DeckID != dest.ID || cards[1].DeckID != dest.ID {
		t.Fatalf("move = %+v, want a then b, both in deck %d", cards, dest.ID)
	}

	cards, n, err = col.BulkAction([]int64{a.ID, a.ID, b.ID, b.ID, 999}, "delete", 0)
	if err != nil || n != 2 || len(cards) != 0 {
		t.Fatalf("delete = %+v, %d, %v, want 2 affected and no cards", cards, n, err)
	}
	for _, id := range []int64{a.ID, b.ID} {
		if _, err := col.Card(t.Context(), id); !errors.Is(err, ErrNotFound) {
			t.Fatalf("card %d after delete: %v, want ErrNotFound", id, err)
		}
	}
}
