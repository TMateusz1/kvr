package store

import (
	"errors"
	"testing"

	"kvr/internal/study"
)

func TestDeckPersistence(t *testing.T) {
	s := openTestStore(t)
	first, err := s.ForUser(1).Deck(study.DefaultDeckID)
	if err != nil || first.Title != "World capitals" || first.Description == "" {
		t.Fatalf("starter deck = %+v, %v", first, err)
	}
	second, err := s.ForUser(1).CreateDeck("Music", "Notes")
	if err != nil || second.ID == first.ID {
		t.Fatalf("new deck = %+v, %v", second, err)
	}
	second.Title, second.Description = "Intervals", "Names and semitones"
	if updated, err := s.ForUser(1).UpdateDeck(second.ID, second.Title, second.Description); err != nil || updated != second {
		t.Fatalf("updated deck = %+v, %v", updated, err)
	}
	if _, err := s.ForUser(1).UpdateDeck(999, "Missing", ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("update missing deck = %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open("")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	decks, err := reopened.ForUser(1).Decks()
	if err != nil || len(decks) != 2 || decks[0] != first || decks[1] != second {
		t.Fatalf("reopened decks = %+v, %v", decks, err)
	}
}

func TestDeckLangs(t *testing.T) {
	s := openTestStore(t)
	plain, err := s.ForUser(1).CreateDeck("Plain", "")
	if err != nil || plain.KeyLang != "" || plain.ValueLang != "" {
		t.Fatalf("plain deck = %+v, %v, want empty languages", plain, err)
	}
	d, err := s.ForUser(1).CreateDeckLangs("Polish", "Words", "pl", "en")
	if err != nil || d.KeyLang != "pl" || d.ValueLang != "en" {
		t.Fatalf("created deck = %+v, %v", d, err)
	}
	updated, err := s.ForUser(1).UpdateDeckLangs(d.ID, "Polish", "Words", "pl", "de")
	if err != nil || updated.KeyLang != "pl" || updated.ValueLang != "de" {
		t.Fatalf("updated deck = %+v, %v", updated, err)
	}
	got, err := s.ForUser(1).Deck(d.ID)
	if err != nil || got != updated {
		t.Fatalf("stored deck = %+v, %v, want %+v", got, err, updated)
	}
	if _, err := s.ForUser(1).UpdateDeckLangs(999, "x", "", "pl", "en"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("update missing deck = %v, want ErrNotFound", err)
	}
}

func TestDeckHistoryAcrossMoves(t *testing.T) {
	s := openTestStore(t)
	s.now = func() int64 { return 800 }
	deck, err := s.ForUser(1).CreateDeck("Europe", "")
	if err != nil {
		t.Fatal(err)
	}
	c, err := s.ForUser(1).Review(1, study.RatingAgain)
	if err != nil {
		t.Fatal(err)
	}
	c.DeckID = deck.ID
	if moved, err := s.ForUser(1).Update(c.ID, c); err != nil || moved != c {
		t.Fatalf("move = %+v, %v", moved, err)
	}
	if edited, err := s.ForUser(1).Update(c.ID, study.Card{Term: c.Term, Translation: c.Translation}); err != nil || edited != c {
		t.Fatalf("edit without deck = %+v, %v", edited, err)
	}
	if _, err := s.ForUser(1).Practice(c.ID, study.RatingHard, "weak"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ForUser(1).Review(c.ID, study.RatingGood); err != nil {
		t.Fatal(err)
	}
	mistakes, err := s.ForUser(1).FrequentMistakes(t.Context(), deck.ID)
	if err != nil || len(mistakes) != 1 || mistakes[0].Again != 0 || mistakes[0].Hard != 1 || mistakes[0].Reviews != 2 {
		t.Fatalf("destination mistakes = %+v, %v", mistakes, err)
	}
	if old, err := s.ForUser(1).FrequentMistakes(t.Context(), study.DefaultDeckID); err != nil || len(old) != 0 {
		t.Fatalf("source mistakes = %+v, %v", old, err)
	}
	if err := s.ForUser(1).Delete(c.ID); err != nil {
		t.Fatal(err)
	}
	requireEvents(t, s, []ReviewEvent{
		{DeckID: study.DefaultDeckID, CardID: c.ID, At: 800, Rating: study.RatingAgain},
		{DeckID: deck.ID, CardID: c.ID, At: 800, Rating: study.RatingHard, Practice: "weak"},
		{DeckID: deck.ID, CardID: c.ID, At: 800, Rating: study.RatingGood},
	})
}

func TestCardsRequireExistingDeck(t *testing.T) {
	s := openTestStore(t)
	if _, err := s.ForUser(1).Create(study.Card{DeckID: 999, Term: "x", Translation: "y"}); err == nil {
		t.Fatal("created card in absent deck")
	}
	if _, err := s.ForUser(1).Update(1, study.Card{DeckID: 999, Term: "x", Translation: "y"}); err == nil {
		t.Fatal("moved card to absent deck")
	}
}
