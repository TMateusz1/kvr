package store

// ReviewEvent is one durable rating record. It keeps only the card ID, so
// events survive card deletion without retaining any card text.
type ReviewEvent struct {
	CardID int64 `json:"cardId"`
	At     int64 `json:"at"`
	Rating int   `json:"rating"`
}

const reviewEventColumns = `id, card_id, at, rating`

// Events returns all review events in chronological order, oldest first.
// Events recorded at the same second keep their insertion order.
func (s *Store) Events() ([]ReviewEvent, error) {
	rows, err := s.db.Query(`SELECT card_id, at, rating FROM review_events ORDER BY at, id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	events := []ReviewEvent{}
	for rows.Next() {
		var e ReviewEvent
		if err := rows.Scan(&e.CardID, &e.At, &e.Rating); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}
