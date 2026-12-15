package store

import (
	"context"

	"kvr/internal/store/db"
	"kvr/internal/study"
)

// Decks includes empty decks, ordered by creation.
func (s *Store) Decks() ([]study.Deck, error) {
	rows, err := db.New(s.db).ListDecks(context.Background())
	if err != nil {
		return nil, err
	}
	decks := make([]study.Deck, len(rows))
	for i, row := range rows {
		decks[i] = study.Deck(row)
	}
	return decks, nil
}

func (s *Store) Deck(id int64) (study.Deck, error) {
	row, err := db.New(s.db).GetDeck(context.Background(), id)
	return study.Deck(row), err
}

func (s *Store) CreateDeck(title, description string) (study.Deck, error) {
	row, err := db.New(s.db).CreateDeck(context.Background(), db.CreateDeckParams{
		Title: title, Description: description,
	})
	return study.Deck(row), err
}

func (s *Store) UpdateDeck(id int64, title, description string) (study.Deck, error) {
	row, err := db.New(s.db).UpdateDeck(context.Background(), db.UpdateDeckParams{
		ID: id, Title: title, Description: description,
	})
	return study.Deck(row), err
}
