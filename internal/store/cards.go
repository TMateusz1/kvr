package store

import (
	"context"
	"database/sql"

	"kvr/internal/store/db"
	"kvr/internal/study"
)

// ErrNotFound reports a card or deck ID that does not exist or is not owned by the user.
var ErrNotFound = sql.ErrNoRows

const cardColumns = `id, term, translation, notes, due, interval, ease, reviews`

// List returns all cards owned by the user ordered by due, then id.
func (c *Collection) List() ([]study.Card, error) {
	rows, err := db.New(c.store.db).ListCards(context.Background(), c.userID)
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
// fields set on card. A zero DeckID defaults to the user's first owned deck.
func (c *Collection) Create(card study.Card) (study.Card, error) {
	return insertCard(context.Background(), db.New(c.store.db), c.userID, card, c.store.now())
}

func insertCard(ctx context.Context, q *db.Queries, ownerID int64, card study.Card, due int64) (study.Card, error) {
	if card.DeckID == 0 {
		deck, err := q.FirstDeck(ctx, ownerID)
		if err != nil {
			return study.Card{}, err
		}
		card.DeckID = deck.ID
	}
	r, err := q.CreateCard(ctx, db.CreateCardParams{
		OwnerID:     ownerID,
		DeckID:      card.DeckID,
		Term:        card.Term,
		Translation: card.Translation,
		Notes:       card.Notes,
		Due:         due,
		Ease:        study.DefaultEase,
	})
	if err != nil {
		return study.Card{}, err
	}
	return cardFromDB(r), nil
}

// Update edits an owned card's text and optional destination deck. Moving to a
// missing or unowned deck fails with ErrNotFound.
func (c *Collection) Update(id int64, card study.Card) (study.Card, error) {
	r, err := db.New(c.store.db).UpdateCard(context.Background(), db.UpdateCardParams{
		OwnerID:     c.userID,
		DeckID:      card.DeckID,
		Term:        card.Term,
		Translation: card.Translation,
		Notes:       card.Notes,
		ID:          id,
	})
	if err != nil {
		return study.Card{}, err
	}
	return cardFromDB(r), nil
}

func (c *Collection) Delete(id int64) error {
	_, err := db.New(c.store.db).DeleteCard(context.Background(), db.DeleteCardParams{
		ID:      id,
		OwnerID: c.userID,
	})
	return err
}

// Review reschedules an owned card and records a review event in one transaction
// for rating 1 (again) to 4 (easy).
func (c *Collection) Review(id int64, rating int) (study.Card, error) {
	tx, err := c.store.db.Begin()
	if err != nil {
		return study.Card{}, err
	}
	defer func() { _ = tx.Rollback() }()
	q := db.New(tx)
	ctx := context.Background()
	r, err := q.GetCard(ctx, db.GetCardParams{ID: id, OwnerID: c.userID})
	if err != nil {
		return study.Card{}, err
	}
	now := c.store.now()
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

// Card returns a single owned card without changing its schedule.
func (c *Collection) Card(ctx context.Context, id int64) (study.Card, error) {
	r, err := db.New(c.store.db).GetCard(ctx, db.GetCardParams{ID: id, OwnerID: c.userID})
	return cardFromDB(r), err
}

// CreateBatch saves all cards together with the same initial due time.
// Cards with a zero DeckID default to the user's first owned deck.
func (c *Collection) CreateBatch(ctx context.Context, cards []study.Card) ([]study.Card, error) {
	tx, err := c.store.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	q := db.New(tx)
	due := c.store.now()
	saved := make([]study.Card, len(cards))
	for i, card := range cards {
		saved[i], err = insertCard(ctx, q, c.userID, card, due)
		if err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return saved, nil
}
