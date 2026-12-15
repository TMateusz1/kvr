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
}

// PracticeModes lists the practice session names accepted by Practice.
var PracticeModes = []string{"weak", "mistakes", "ahead", "random", "reverse", "endless", "all"}

const reviewEventColumns = `id, card_id, at, rating, practice`

// Events returns all review events in chronological order, oldest first.
// Events recorded at the same second keep their insertion order.
func (s *Store) Events() ([]ReviewEvent, error) {
	rows, err := db.New(s.db).ListReviewEvents(context.Background())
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
		})
	}
	return events, nil
}

// Practice records a practice rating without changing the card's schedule. The
// guarded insert reports a missing card as zero rows, so no read is needed.
func (s *Store) Practice(id int64, rating int, mode string) (ReviewEvent, error) {
	if rating < study.RatingAgain || rating > study.RatingEasy {
		return ReviewEvent{}, fmt.Errorf("invalid rating %d: must be 1 (again) to 4 (easy)", rating)
	}
	if !slices.Contains(PracticeModes, mode) {
		return ReviewEvent{}, fmt.Errorf("invalid practice mode %q", mode)
	}
	now := s.now()
	deckID, err := db.New(s.db).InsertPracticeEvent(context.Background(), db.InsertPracticeEventParams{
		CardID:   id,
		At:       now,
		Rating:   int64(rating),
		Practice: mode,
	})
	if err != nil {
		return ReviewEvent{}, err
	}
	return ReviewEvent{DeckID: deckID, CardID: id, At: now, Rating: rating, Practice: mode}, nil
}

// FrequentMistakes includes scheduled and practice ratings for current cards.
func (s *Store) FrequentMistakes(ctx context.Context, deckID int64) ([]study.Mistake, error) {
	rows, err := db.New(s.db).FrequentMistakes(ctx, deckID)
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
