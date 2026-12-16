package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"kvr/internal/store/db"
	"kvr/internal/study"
)

// ErrNotFound reports a card or deck ID that does not exist or is not owned by the user.
var ErrNotFound = sql.ErrNoRows

const cardColumns = `id, term, translation, notes, due, interval, ease, reviews`

const studyUpgradeColumns = `stability, difficulty, lapses, last_review, suspended, buried_until, rev_due, rev_interval, rev_ease, rev_reviews, rev_stability, rev_difficulty, rev_lapses, rev_last_review`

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

// Review reschedules the forward side of an owned card and records a review
// event in one transaction for rating 1 (again) to 4 (easy).
func (c *Collection) Review(id int64, rating int) (study.Card, error) {
	return c.ReviewDirection(id, rating, false)
}

// ReviewDirection schedules one side of an owned card. Under FSRS, a side with
// reviews but no stability is bootstrapped from its recorded review history.
func (c *Collection) ReviewDirection(id int64, rating int, reverse bool) (study.Card, error) {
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
	card := cardFromDB(r)
	scheduler := c.store.Settings().Scheduler
	now := c.store.now()
	if scheduler == study.SchedulerFSRS {
		stability, reviews := card.Stability, card.Reviews
		if reverse {
			stability, reviews = card.RevStability, card.RevReviews
		}
		if stability == 0 && reviews > 0 {
			hist, err := q.CardReviewHistory(ctx, id)
			if err != nil {
				return study.Card{}, err
			}
			events := make([]study.HistoryEvent, len(hist))
			for i, h := range hist {
				events[i] = study.HistoryEvent{At: h.At, Rating: int(h.Rating), Reverse: h.Reverse != 0}
			}
			s, d, lapses, last := study.BootstrapFSRS(events, reverse)
			if reverse {
				card.RevStability, card.RevDifficulty, card.RevLapses, card.RevLastReview = s, d, lapses, last
			} else {
				card.Stability, card.Difficulty, card.Lapses, card.LastReview = s, d, lapses, last
			}
		}
	}
	next, err := study.ScheduleWith(card, rating, now, study.ScheduleOptions{Reverse: reverse, Scheduler: scheduler})
	if err != nil {
		return study.Card{}, err
	}
	if err := q.UpdateCardSchedule(ctx, db.UpdateCardScheduleParams{
		Due:           next.Due,
		Interval:      int64(next.Interval),
		Ease:          next.Ease,
		Reviews:       int64(next.Reviews),
		Stability:     next.Stability,
		Difficulty:    next.Difficulty,
		Lapses:        int64(next.Lapses),
		LastReview:    next.LastReview,
		BuriedUntil:   next.BuriedUntil,
		RevDue:        next.RevDue,
		RevInterval:   int64(next.RevInterval),
		RevEase:       next.RevEase,
		RevReviews:    int64(next.RevReviews),
		RevStability:  next.RevStability,
		RevDifficulty: next.RevDifficulty,
		RevLapses:     int64(next.RevLapses),
		RevLastReview: next.RevLastReview,
		ID:            id,
	}); err != nil {
		return study.Card{}, err
	}
	if err := q.InsertReviewEvent(ctx, db.InsertReviewEventParams{
		CardID:  id,
		DeckID:  r.DeckID,
		At:      now,
		Rating:  int64(rating),
		Reverse: boolToInt(reverse),
	}); err != nil {
		return study.Card{}, err
	}
	if err := tx.Commit(); err != nil {
		return study.Card{}, err
	}
	return next, nil
}

func boolToInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

func cardFromDB(r db.Card) study.Card {
	c := study.Card{
		ID:            r.ID,
		DeckID:        r.DeckID,
		Term:          r.Term,
		Translation:   r.Translation,
		Notes:         r.Notes,
		Due:           r.Due,
		Interval:      int(r.Interval),
		Ease:          r.Ease,
		Reviews:       int(r.Reviews),
		Stability:     r.Stability,
		Difficulty:    r.Difficulty,
		Lapses:        int(r.Lapses),
		LastReview:    r.LastReview,
		Suspended:     r.Suspended != 0,
		BuriedUntil:   r.BuriedUntil,
		RevDue:        r.RevDue,
		RevInterval:   int(r.RevInterval),
		RevEase:       r.RevEase,
		RevReviews:    int(r.RevReviews),
		RevStability:  r.RevStability,
		RevDifficulty: r.RevDifficulty,
		RevLapses:     int(r.RevLapses),
		RevLastReview: r.RevLastReview,
	}
	c.Leech = c.IsLeech()
	return c
}

// SetSuspended toggles whether an owned card appears in study sessions.
func (c *Collection) SetSuspended(id int64, suspended bool) (study.Card, error) {
	r, err := db.New(c.store.db).SetCardSuspended(context.Background(), db.SetCardSuspendedParams{
		Suspended: boolToInt(suspended), ID: id, OwnerID: c.userID,
	})
	return cardFromDB(r), err
}

// Bury hides an owned card until a Unix time; until <= 0 means one day from now.
func (c *Collection) Bury(id int64, until int64) (study.Card, error) {
	if until <= 0 {
		until = c.store.now() + 24*60*60
	}
	r, err := db.New(c.store.db).SetCardBuried(context.Background(), db.SetCardBuriedParams{
		BuriedUntil: until, ID: id, OwnerID: c.userID,
	})
	return cardFromDB(r), err
}

// BulkAction applies delete, move, suspend or unsuspend to the owned cards in
// ids in one transaction, skipping missing or foreign IDs. Duplicate IDs are
// applied once, keeping first-occurrence order. Move requires an owned target
// deck. Delete returns no cards.
func (c *Collection) BulkAction(ids []int64, action string, targetDeckID int64) ([]study.Card, int, error) {
	switch action {
	case "delete", "move", "suspend", "unsuspend":
	default:
		return nil, 0, fmt.Errorf("invalid bulk action %q", action)
	}
	tx, err := c.store.db.Begin()
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = tx.Rollback() }()
	q := db.New(tx)
	ctx := context.Background()
	if action == "move" {
		if _, err := q.GetDeck(ctx, db.GetDeckParams{ID: targetDeckID, OwnerID: c.userID}); err != nil {
			return nil, 0, err
		}
	}
	cards := make([]study.Card, 0, len(ids))
	count := 0
	seen := make(map[int64]bool, len(ids))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		r, err := q.GetCard(ctx, db.GetCardParams{ID: id, OwnerID: c.userID})
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, 0, err
		}
		count++
		switch action {
		case "delete":
			if _, err := q.DeleteCard(ctx, db.DeleteCardParams{ID: id, OwnerID: c.userID}); err != nil {
				return nil, 0, err
			}
		case "move":
			updated, err := q.UpdateCard(ctx, db.UpdateCardParams{
				OwnerID: c.userID, DeckID: targetDeckID, Term: r.Term, Translation: r.Translation, Notes: r.Notes, ID: id,
			})
			if err != nil {
				return nil, 0, err
			}
			cards = append(cards, cardFromDB(updated))
		case "suspend", "unsuspend":
			updated, err := q.SetCardSuspended(ctx, db.SetCardSuspendedParams{
				Suspended: boolToInt(action == "suspend"), ID: id, OwnerID: c.userID,
			})
			if err != nil {
				return nil, 0, err
			}
			cards = append(cards, cardFromDB(updated))
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, 0, err
	}
	return cards, count, nil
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
