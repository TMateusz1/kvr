package store

import (
	"context"
	"fmt"
	"slices"

	"kvr/internal/store/db"
	"kvr/internal/study"
)

// ReviewEvent is one rating in the deck used at review time. Events
// survive card deletion. Practice is empty for scheduled reviews.
type ReviewEvent struct {
	DeckID   int64  `json:"deckId"`
	CardID   int64  `json:"cardId"`
	At       int64  `json:"at"`
	Rating   int    `json:"rating"`
	Practice string `json:"practice,omitempty"`
	Reverse  bool   `json:"reverse,omitempty"`
}

// PracticeModes lists the practice session names accepted by Practice.
var PracticeModes = []string{"weak", "mistakes", "ahead", "random", "reverse", "endless", "all"}

const reviewEventColumns = `id, card_id, at, rating, practice`

// Events returns all review events in the user's decks in chronological order,
// oldest first. Events recorded at the same second keep their insertion order.
func (c *Collection) Events() ([]ReviewEvent, error) {
	rows, err := db.New(c.store.db).ListReviewEvents(context.Background(), c.userID)
	if err != nil {
		return nil, err
	}
	events := make([]ReviewEvent, 0, len(rows))
	for _, r := range rows {
		events = append(events, ReviewEvent{
			CardID:   r.CardID,
			DeckID:   r.DeckID,
			At:       r.At,
			Rating:   int(r.Rating),
			Practice: r.Practice,
			Reverse:  r.Reverse != 0,
		})
	}
	return events, nil
}

// Practice records a practice rating without changing the card's schedule. The
// guarded insert reports a missing or unowned card as ErrNotFound.
func (c *Collection) Practice(id int64, rating int, mode string) (ReviewEvent, error) {
	if rating < study.RatingAgain || rating > study.RatingEasy {
		return ReviewEvent{}, fmt.Errorf("invalid rating %d: must be 1 (again) to 4 (easy)", rating)
	}
	if !slices.Contains(PracticeModes, mode) {
		return ReviewEvent{}, fmt.Errorf("invalid practice mode %q", mode)
	}
	now := c.store.now()
	deckID, err := db.New(c.store.db).InsertPracticeEvent(context.Background(), db.InsertPracticeEventParams{
		CardID:   id,
		OwnerID:  c.userID,
		At:       now,
		Rating:   int64(rating),
		Practice: mode,
	})
	if err != nil {
		return ReviewEvent{}, err
	}
	return ReviewEvent{DeckID: deckID, CardID: id, At: now, Rating: rating, Practice: mode}, nil
}

// FrequentMistakes includes scheduled and practice ratings for current cards in
// an owned deck. A zero deckID defaults to the user's first owned deck.
func (c *Collection) FrequentMistakes(ctx context.Context, deckID int64) ([]study.Mistake, error) {
	deck, err := c.deck(ctx, deckID)
	if err != nil {
		return nil, err
	}
	rows, err := db.New(c.store.db).FrequentMistakes(ctx, db.FrequentMistakesParams{
		DeckID:  deck.ID,
		OwnerID: c.userID,
	})
	if err != nil {
		return nil, err
	}
	words := make([]study.Mistake, len(rows))
	for i, r := range rows {
		words[i] = study.Mistake{
			Term: r.Term, Translation: r.Translation, Again: int(r.Again), Hard: int(r.Hard), Reviews: int(r.Reviews),
		}
	}
	return words, nil
}
