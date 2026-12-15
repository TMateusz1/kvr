package store

import (
	"fmt"
	"slices"

	"kvr/internal/study"
)

// ReviewEvent is one durable rating record. It keeps only the card ID, so
// events survive card deletion without retaining any card text. Practice is
// empty for scheduled reviews and otherwise names the practice mode.
type ReviewEvent struct {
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
	rows, err := s.db.Query(`SELECT card_id, at, rating, practice FROM review_events ORDER BY at, id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	events := []ReviewEvent{}
	for rows.Next() {
		var e ReviewEvent
		if err := rows.Scan(&e.CardID, &e.At, &e.Rating, &e.Practice); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

// Practice records a practice rating without changing the card's schedule.
func (s *Store) Practice(id int64, rating int, mode string) (ReviewEvent, error) {
	if rating < study.RatingAgain || rating > study.RatingEasy {
		return ReviewEvent{}, fmt.Errorf("invalid rating %d: must be 1 (again) to 4 (easy)", rating)
	}
	if !slices.Contains(PracticeModes, mode) {
		return ReviewEvent{}, fmt.Errorf("invalid practice mode %q", mode)
	}
	const query = `INSERT INTO review_events (card_id, at, rating, practice)
 SELECT ?, ?, ?, ? WHERE EXISTS (SELECT 1 FROM cards WHERE id = ?)
 RETURNING card_id, at, rating, practice`
	var e ReviewEvent
	err := s.db.QueryRow(query, id, s.now(), rating, mode, id).Scan(&e.CardID, &e.At, &e.Rating, &e.Practice)
	return e, err
}
