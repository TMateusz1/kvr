package store

import (
	"context"

	"kvr/internal/store/db"
	"kvr/internal/study"
)

// Decks includes empty decks owned by the user, ordered by creation.
func (c *Collection) Decks() ([]study.Deck, error) {
	rows, err := db.New(c.store.db).ListDecks(context.Background(), c.userID)
	if err != nil {
		return nil, err
	}
	decks := make([]study.Deck, len(rows))
	for i, row := range rows {
		decks[i] = study.Deck(row)
	}
	return decks, nil
}

// Deck returns an owned deck by ID, or the user's first owned deck when id is 0.
func (c *Collection) Deck(id int64) (study.Deck, error) {
	return c.deck(context.Background(), id)
}

func (c *Collection) deck(ctx context.Context, id int64) (study.Deck, error) {
	q := db.New(c.store.db)
	if id == 0 {
		row, err := q.FirstDeck(ctx, c.userID)
		return study.Deck(row), err
	}
	row, err := q.GetDeck(ctx, db.GetDeckParams{ID: id, OwnerID: c.userID})
	return study.Deck(row), err
}

func (c *Collection) CreateDeck(title, description string) (study.Deck, error) {
	return c.CreateDeckLangs(title, description, "", "")
}

func (c *Collection) CreateDeckLangs(title, description, keyLang, valueLang string) (study.Deck, error) {
	row, err := db.New(c.store.db).CreateDeck(context.Background(), db.CreateDeckParams{
		Title: title, Description: description, OwnerID: c.userID, KeyLang: keyLang, ValueLang: valueLang,
	})
	return study.Deck(row), err
}

func (c *Collection) UpdateDeck(id int64, title, description string) (study.Deck, error) {
	return c.UpdateDeckLangs(id, title, description, "", "")
}

func (c *Collection) UpdateDeckLangs(id int64, title, description, keyLang, valueLang string) (study.Deck, error) {
	row, err := db.New(c.store.db).UpdateDeck(context.Background(), db.UpdateDeckParams{
		ID: id, Title: title, Description: description, OwnerID: c.userID, KeyLang: keyLang, ValueLang: valueLang,
	})
	return study.Deck(row), err
}
