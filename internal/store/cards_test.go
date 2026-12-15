package store

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"kvr/internal/study"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(root, "data"))
	s, err := Open("")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestSeedOnce(t *testing.T) {
	s := openTestStore(t)
	cards, err := s.ForUser(1).List()
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 8 {
		t.Fatalf("seeded %d cards, want 8", len(cards))
	}
	if cards[0].Term != "Poland" {
		t.Errorf("first seed = %q, want Poland", cards[0].Term)
	}
	for _, c := range cards {
		if c.Translation == "" {
			t.Errorf("card %q has empty translation", c.Term)
		}
		if c.Interval != 0 || c.Reviews != 0 || c.Ease != study.DefaultEase {
			t.Errorf("card %q has non-fresh scheduling: %+v", c.Term, c)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s2, err := Open("")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s2.Close() })
	cards2, err := s2.ForUser(1).List()
	if err != nil {
		t.Fatal(err)
	}
	if len(cards2) != 8 {
		t.Fatalf("after reopen: %d cards, want 8 (no reseed)", len(cards2))
	}
}

func TestCreateUpdateDelete(t *testing.T) {
	s := openTestStore(t)
	s.now = func() int64 { return 1000 }

	c, err := s.ForUser(1).Create(study.Card{Term: "Apple", Translation: "Jabłko", Notes: "fruit"})
	if err != nil {
		t.Fatal(err)
	}
	if c.ID == 0 {
		t.Fatal("created card has no ID")
	}
	if c.Due != 1000 || c.Interval != 0 || c.Reviews != 0 || c.Ease != study.DefaultEase {
		t.Errorf("created card scheduling = %+v, want fresh", c)
	}

	upd, err := s.ForUser(1).Update(c.ID, study.Card{
		Term: "Pear", Translation: "Gruszka", Notes: "also fruit",
		Due: 999, Interval: 9, Ease: 1.1, Reviews: 99,
	})
	if err != nil {
		t.Fatal(err)
	}
	if upd.Term != "Pear" || upd.Translation != "Gruszka" || upd.Notes != "also fruit" {
		t.Errorf("text not updated: %+v", upd)
	}
	if upd.Due != 1000 || upd.Interval != 0 || upd.Reviews != 0 || upd.Ease != study.DefaultEase {
		t.Errorf("Update touched scheduling: %+v", upd)
	}

	if err := s.ForUser(1).Delete(c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ForUser(1).Update(c.ID, study.Card{}); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("Update missing: %v, want sql.ErrNoRows", err)
	}
	if err := s.ForUser(1).Delete(c.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("Delete missing: %v, want sql.ErrNoRows", err)
	}
	if _, err := s.ForUser(1).Review(c.ID, study.RatingGood); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("Review missing: %v, want sql.ErrNoRows", err)
	}
}

func TestListOrderedByDueThenID(t *testing.T) {
	s := openTestStore(t)
	clock := int64(5000)
	s.now = func() int64 { return clock }

	a, err := s.ForUser(1).Create(study.Card{Term: "a", Translation: "a"})
	if err != nil {
		t.Fatal(err)
	}
	clock = 4000
	b, err := s.ForUser(1).Create(study.Card{Term: "b", Translation: "b"})
	if err != nil {
		t.Fatal(err)
	}
	clock = 5000
	c, err := s.ForUser(1).Create(study.Card{Term: "c", Translation: "c"})
	if err != nil {
		t.Fatal(err)
	}

	cards, err := s.ForUser(1).List()
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 11 {
		t.Fatalf("got %d cards, want 11", len(cards))
	}
	for i, want := range []int64{b.ID, a.ID, c.ID} {
		if cards[i].ID != want {
			t.Errorf("position %d: id %d, want %d", i, cards[i].ID, want)
		}
	}
}

func TestReviewPersists(t *testing.T) {
	s := openTestStore(t)
	s.now = func() int64 { return 10_000 }
	c, err := s.ForUser(1).Create(study.Card{Term: "x", Translation: "y"})
	if err != nil {
		t.Fatal(err)
	}

	got, err := s.ForUser(1).Review(c.ID, study.RatingGood)
	if err != nil {
		t.Fatal(err)
	}
	if got.Interval != 3 || got.Due != 10_000+3*86400 || got.Reviews != 1 {
		t.Errorf("review result = %+v, want interval 3, due %d, reviews 1", got, 10_000+3*86400)
	}
	cards, err := s.ForUser(1).List()
	if err != nil {
		t.Fatal(err)
	}
	for _, stored := range cards {
		if stored.ID == c.ID && stored != got {
			t.Errorf("stored card %+v differs from returned %+v", stored, got)
		}
	}

	s.now = func() int64 { return 20_000 }
	got2, err := s.ForUser(1).Review(c.ID, study.RatingAgain)
	if err != nil {
		t.Fatal(err)
	}
	if got2.Due != 20_000+600 || got2.Interval != 0 || got2.Reviews != 2 {
		t.Errorf("again result = %+v, want due %d, interval 0, reviews 2", got2, 20_000+600)
	}

	for _, rating := range []int{0, 5} {
		if _, err := s.ForUser(1).Review(c.ID, rating); err == nil {
			t.Errorf("rating %d: want error", rating)
		}
	}
}

func TestCreateBatchRollsBack(t *testing.T) {
	s := openTestStore(t)
	if _, err := s.db.Exec(`CREATE TRIGGER reject_batch BEFORE INSERT ON cards WHEN NEW.term='second'
	BEGIN SELECT RAISE(ABORT, 'rejected'); END`); err != nil {
		t.Fatal(err)
	}
	_, err := s.ForUser(1).CreateBatch(t.Context(), []study.Card{{Term: "first", Translation: "pierwszy"}, {Term: "second", Translation: "drugi"}})
	if err == nil {
		t.Fatal("expected insertion failure")
	}
	cards, err := s.ForUser(1).List()
	if err != nil || len(cards) != 8 {
		t.Fatalf("expected only seed cards, got %d cards, err %v", len(cards), err)
	}
}
