package store

import (
	"database/sql"

	"kvr/internal/study"
)

// ErrNotFound reports a card ID that no longer exists.
var ErrNotFound = sql.ErrNoRows

const cardColumns = `id, term, translation, notes, due, interval, ease, reviews`

// List returns all cards ordered by due, then id.
func (s *Store) List() ([]study.Card, error) {
	rows, err := s.db.Query(`SELECT ` + cardColumns + ` FROM cards ORDER BY due, id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	cards := []study.Card{}
	for rows.Next() {
		c, err := scanCard(rows)
		if err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return cards, rows.Err()
}

// Create inserts a card with fresh scheduling state, ignoring any scheduling
// fields set on c.
func (s *Store) Create(c study.Card) (study.Card, error) {
	const query = `INSERT INTO cards (term, translation, notes, due, interval, ease, reviews)
 VALUES (?, ?, ?, ?, 0, ?, 0) RETURNING ` + cardColumns
	return scanCard(s.db.QueryRow(query, c.Term, c.Translation, c.Notes, s.now(), study.DefaultEase))
}

func (s *Store) Update(id int64, c study.Card) (study.Card, error) {
	const query = `UPDATE cards SET term=?, translation=?, notes=? WHERE id=? RETURNING ` + cardColumns
	return scanCard(s.db.QueryRow(query, c.Term, c.Translation, c.Notes, id))
}

func (s *Store) Delete(id int64) error {
	return s.db.QueryRow("DELETE FROM cards WHERE id=? RETURNING id", id).Scan(&id)
}

// Review reschedules a card and records a review event in one transaction
// for rating 1 (again) to 4 (easy).
func (s *Store) Review(id int64, rating int) (study.Card, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return study.Card{}, err
	}
	defer func() { _ = tx.Rollback() }()
	c, err := scanCard(tx.QueryRow(`SELECT `+cardColumns+` FROM cards WHERE id = ?`, id))
	if err != nil {
		return study.Card{}, err
	}
	now := s.now()
	next, err := study.Schedule(c, rating, now)
	if err != nil {
		return study.Card{}, err
	}
	if _, err := tx.Exec(`UPDATE cards SET due = ?, interval = ?, ease = ?, reviews = ? WHERE id = ?`,
		next.Due, next.Interval, next.Ease, next.Reviews, id); err != nil {
		return study.Card{}, err
	}
	if _, err := tx.Exec(`INSERT INTO review_events (card_id, at, rating) VALUES (?, ?, ?)`, id, now, rating); err != nil {
		return study.Card{}, err
	}
	if err := tx.Commit(); err != nil {
		return study.Card{}, err
	}
	return next, nil
}

func scanCard(sc interface{ Scan(...any) error }) (study.Card, error) {
	var c study.Card
	err := sc.Scan(&c.ID, &c.Term, &c.Translation, &c.Notes, &c.Due, &c.Interval, &c.Ease, &c.Reviews)
	return c, err
}
