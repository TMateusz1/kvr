package store

import (
	"errors"
	"testing"

	"kvr/internal/study"
)

func requireEvents(t *testing.T, s *Store, want []ReviewEvent) {
	t.Helper()
	events, err := s.ForUser(1).Events()
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != len(want) {
		t.Fatalf("events = %+v, want %+v", events, want)
	}
	for i, e := range events {
		if e != want[i] {
			t.Fatalf("event %d = %+v, want %+v", i, e, want[i])
		}
	}
}

func TestReviewRecordsEventAtReviewTime(t *testing.T) {
	s := openTestStore(t)
	clock := int64(1000)
	s.now = func() int64 { return clock }
	c, err := s.ForUser(1).Create(study.Card{Term: "x", Translation: "y"})
	if err != nil {
		t.Fatal(err)
	}
	clock = 2000
	if _, err := s.ForUser(1).Review(c.ID, study.RatingGood); err != nil {
		t.Fatal(err)
	}
	clock = 3000
	if _, err := s.ForUser(1).Review(c.ID, study.RatingAgain); err != nil {
		t.Fatal(err)
	}
	requireEvents(t, s, []ReviewEvent{
		{DeckID: 1, CardID: c.ID, At: 2000, Rating: study.RatingGood},
		{DeckID: 1, CardID: c.ID, At: 3000, Rating: study.RatingAgain},
	})
}

func TestEventsChronologicalAcrossCards(t *testing.T) {
	s := openTestStore(t)
	clock := int64(900)
	s.now = func() int64 { return clock }
	a, err := s.ForUser(1).Create(study.Card{Term: "a", Translation: "a"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.ForUser(1).Create(study.Card{Term: "b", Translation: "b"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ForUser(1).Review(b.ID, study.RatingHard); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ForUser(1).Review(a.ID, study.RatingEasy); err != nil {
		t.Fatal(err)
	}
	clock = 700
	if _, err := s.ForUser(1).Review(a.ID, study.RatingAgain); err != nil {
		t.Fatal(err)
	}
	requireEvents(t, s, []ReviewEvent{
		{DeckID: 1, CardID: a.ID, At: 700, Rating: study.RatingAgain},
		{DeckID: 1, CardID: b.ID, At: 900, Rating: study.RatingHard},
		{DeckID: 1, CardID: a.ID, At: 900, Rating: study.RatingEasy},
	})
}

func TestEventsSurviveCardDeletionWithoutText(t *testing.T) {
	s := openTestStore(t)
	s.now = func() int64 { return 42 }
	c, err := s.ForUser(1).Create(study.Card{Term: "secret", Translation: "sekret"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ForUser(1).Review(c.ID, study.RatingEasy); err != nil {
		t.Fatal(err)
	}
	if err := s.ForUser(1).Delete(c.ID); err != nil {
		t.Fatal(err)
	}
	requireEvents(t, s, []ReviewEvent{{DeckID: 1, CardID: c.ID, At: 42, Rating: study.RatingEasy}})

	rows, err := s.db.Query("PRAGMA table_info(review_events)")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var columns []string
	for rows.Next() {
		var cid, notnull, pk int
		var name, typ string
		var dflt any
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			t.Fatal(err)
		}
		columns = append(columns, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	want := []string{"id", "card_id", "at", "rating", "practice", "deck_id", "reverse"}
	if len(columns) != len(want) {
		t.Fatalf("review_events columns = %v, want %v", columns, want)
	}
	for i, name := range columns {
		if name != want[i] {
			t.Fatalf("review_events columns = %v, want %v", columns, want)
		}
	}
}

func TestEventsPersistAcrossReopen(t *testing.T) {
	s := openTestStore(t)
	s.now = func() int64 { return 100 }
	c, err := s.ForUser(1).Create(study.Card{Term: "x", Translation: "y"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ForUser(1).Review(c.ID, study.RatingGood); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ForUser(1).Practice(c.ID, study.RatingHard, "mistakes"); err != nil {
		t.Fatal(err)
	}
	if err := s.ForUser(1).Delete(c.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s2, err := Open("")
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	t.Cleanup(func() { _ = s2.Close() })
	var version int
	if err := s2.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 6 {
		t.Fatalf("user_version after reopen = %d (%v), want 6", version, err)
	}
	cards, err := s2.ForUser(1).List()
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 8 {
		t.Fatalf("reopen reseeded: %d cards, want 8", len(cards))
	}
	requireEvents(t, s2, []ReviewEvent{
		{DeckID: 1, CardID: c.ID, At: 100, Rating: study.RatingGood},
		{DeckID: 1, CardID: c.ID, At: 100, Rating: study.RatingHard, Practice: "mistakes"},
	})
}

func TestFailedReviewRecordsNoEvent(t *testing.T) {
	s := openTestStore(t)
	s.now = func() int64 { return 100 }
	c, err := s.ForUser(1).Create(study.Card{Term: "x", Translation: "y"})
	if err != nil {
		t.Fatal(err)
	}
	for _, rating := range []int{0, 5} {
		if _, err := s.ForUser(1).Review(c.ID, rating); err == nil {
			t.Fatalf("rating %d: want error", rating)
		}
	}
	if _, err := s.ForUser(1).Review(999999, study.RatingGood); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing card: %v, want ErrNotFound", err)
	}
	requireEvents(t, s, nil)
	cards, err := s.ForUser(1).List()
	if err != nil {
		t.Fatal(err)
	}
	for _, stored := range cards {
		if stored.ID == c.ID && stored.Reviews != 0 {
			t.Fatalf("failed review changed the card: %+v", stored)
		}
	}
}

func TestReviewRollsBackWhenEventInsertFails(t *testing.T) {
	s := openTestStore(t)
	s.now = func() int64 { return 100 }
	c, err := s.ForUser(1).Create(study.Card{Term: "x", Translation: "y"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("DROP TABLE review_events"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ForUser(1).Review(c.ID, study.RatingGood); err == nil {
		t.Fatal("Review succeeded without the events table, want error")
	}
	cards, err := s.ForUser(1).List()
	if err != nil {
		t.Fatal(err)
	}
	for _, stored := range cards {
		if stored.ID == c.ID {
			if stored.Due != 100 || stored.Interval != 0 || stored.Reviews != 0 || stored.Ease != study.DefaultEase {
				t.Fatalf("card update not rolled back: %+v", stored)
			}
			return
		}
	}
	t.Fatal("created card missing from list")
}

func TestPracticeRecordsEventWithoutScheduleChange(t *testing.T) {
	s := openTestStore(t)
	s.now = func() int64 { return 700 }
	c, err := s.ForUser(1).Create(study.Card{Term: "x", Translation: "y"})
	if err != nil {
		t.Fatal(err)
	}
	e, err := s.ForUser(1).Practice(c.ID, study.RatingHard, "weak")
	if err != nil {
		t.Fatal(err)
	}
	want := ReviewEvent{DeckID: 1, CardID: c.ID, At: 700, Rating: study.RatingHard, Practice: "weak"}
	if e != want {
		t.Fatalf("practice event = %+v, want %+v", e, want)
	}
	requireEvents(t, s, []ReviewEvent{want})
	cards, err := s.ForUser(1).List()
	if err != nil {
		t.Fatal(err)
	}
	for _, stored := range cards {
		if stored.ID == c.ID && stored != c {
			t.Fatalf("practice changed the card: %+v, want %+v", stored, c)
		}
	}
	if _, err := s.ForUser(1).Review(c.ID, study.RatingGood); err != nil {
		t.Fatal(err)
	}
	requireEvents(t, s, []ReviewEvent{want, {DeckID: 1, CardID: c.ID, At: 700, Rating: study.RatingGood}})
}

func TestPracticeValidation(t *testing.T) {
	s := openTestStore(t)
	s.now = func() int64 { return 100 }
	c, err := s.ForUser(1).Create(study.Card{Term: "x", Translation: "y"})
	if err != nil {
		t.Fatal(err)
	}
	for _, rating := range []int{0, 5} {
		if _, err := s.ForUser(1).Practice(c.ID, rating, "weak"); err == nil {
			t.Fatalf("rating %d: want error", rating)
		}
	}
	for _, mode := range []string{"", "bogus", "Weak"} {
		if _, err := s.ForUser(1).Practice(c.ID, study.RatingGood, mode); err == nil {
			t.Fatalf("mode %q: want error", mode)
		}
	}
	if _, err := s.ForUser(1).Practice(999999, study.RatingGood, "weak"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing card: %v, want ErrNotFound", err)
	}
	requireEvents(t, s, nil)
}

func TestFrequentMistakes(t *testing.T) {
	s := openTestStore(t)
	for _, id := range []int64{1, 2, 3} {
		if _, err := s.ForUser(1).Review(id, 1); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.ForUser(1).Delete(3); err != nil {
		t.Fatal(err)
	}
	for _, rating := range []int{2, 4} {
		if _, err := s.ForUser(1).Practice(2, rating, "weak"); err != nil {
			t.Fatal(err)
		}
	}
	words, err := s.ForUser(1).FrequentMistakes(t.Context(), 1)
	if err != nil || len(words) != 2 {
		t.Fatalf("words %v err %v", words, err)
	}
	if w := words[0]; w.Term != "Japan" || w.Again != 1 || w.Hard != 1 || w.Reviews != 3 {
		t.Fatalf("unexpected leading word: %+v", w)
	}
}
