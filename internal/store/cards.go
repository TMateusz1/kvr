package store

import (
	"context"
	"database/sql"

	"kvr/internal/store/db"
	"kvr/internal/study"
)

// ErrNotFound reports a card or deck ID that no longer exists.
var ErrNotFound = sql.ErrNoRows

const cardColumns = `id, term, translation, notes, due, interval, ease, reviews`

// List returns all cards ordered by due, then id.
func (s *Store) List() ([]study.Card, error) {
	rows, err := db.New(s.db).ListCards(context.Background())
	if err != nil {
		return nil, err
	}
	cards := make([]study.Card, 0, len(rows))
	for _, r := range rows {
		cards = append(cards, cardFromDB(r))
	}
	return cards, nil
}

// Create inserts a card with fresh scheduling state, ignoring any scheduling
// fields set on c.
func (s *Store) Create(c study.Card) (study.Card, error) {
	return insertCard(context.Background(), db.New(s.db), c, s.now())
}

func insertCard(ctx context.Context, q *db.Queries, c study.Card, due int64) (study.Card, error) {
	if c.DeckID == 0 {
		c.DeckID = study.DefaultDeckID
	}
	r, err := q.CreateCard(ctx, db.CreateCardParams{
		DeckID:      c.DeckID,
		Term:        c.Term,
		Translation: c.Translation,
		Notes:       c.Notes,
		Due:         due,
		Ease:        study.DefaultEase,
	})
	if err != nil {
		return study.Card{}, err
	}
	return cardFromDB(r), nil
}

func (s *Store) Update(id int64, c study.Card) (study.Card, error) {
	r, err := db.New(s.db).UpdateCard(context.Background(), db.UpdateCardParams{
		DeckID:      c.DeckID,
		Term:        c.Term,
		Translation: c.Translation,
		Notes:       c.Notes,
		ID:          id,
	})
	if err != nil {
		return study.Card{}, err
	}
	return cardFromDB(r), nil
}

func (s *Store) Delete(id int64) error {
	_, err := db.New(s.db).DeleteCard(context.Background(), id)
	return err
}

// Review reschedules a card and records a review event in one transaction
// for rating 1 (again) to 4 (easy).
func (s *Store) Review(id int64, rating int) (study.Card, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return study.Card{}, err
	}
	defer func() { _ = tx.Rollback() }()
	q := db.New(tx)
	ctx := context.Background()
	r, err := q.GetCard(ctx, id)
	if err != nil {
		return study.Card{}, err
	}
	now := s.now()
	next, err := study.Schedule(cardFromDB(r), rating, now)
	if err != nil {
		return study.Card{}, err
	}
	if err := q.UpdateCardSchedule(ctx, db.UpdateCardScheduleParams{
		Due:      next.Due,
		Interval: int64(next.Interval),
		Ease:     next.Ease,
		Reviews:  int64(next.Reviews),
		ID:       id,
	}); err != nil {
		return study.Card{}, err
	}
	if err := q.InsertReviewEvent(ctx, db.InsertReviewEventParams{
		CardID: id,
		DeckID: r.DeckID,
		At:     now,
		Rating: int64(rating),
	}); err != nil {
		return study.Card{}, err
	}
	if err := tx.Commit(); err != nil {
		return study.Card{}, err
	}
	return next, nil
}

func cardFromDB(r db.Card) study.Card {
	return study.Card{
		ID:          r.ID,
		DeckID:      r.DeckID,
		Term:        r.Term,
		Translation: r.Translation,
		Notes:       r.Notes,
		Due:         r.Due,
		Interval:    int(r.Interval),
		Ease:        r.Ease,
		Reviews:     int(r.Reviews),
	}
}

// Card returns a single card without changing its schedule.
func (s *Store) Card(ctx context.Context, id int64) (study.Card, error) {
	r, err := db.New(s.db).GetCard(ctx, id)
	return cardFromDB(r), err
}

// CreateBatch saves all cards together with the same initial due time.
func (s *Store) CreateBatch(ctx context.Context, cards []study.Card) ([]study.Card, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	q := db.New(tx)
	due := s.now()
	saved := make([]study.Card, len(cards))
	for i, c := range cards {
		saved[i], err = insertCard(ctx, q, c, due)
		if err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return saved, nil
}
