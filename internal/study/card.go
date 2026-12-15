// Package study defines flashcards and their scheduling rules.
package study

// DefaultDeckID holds legacy cards and cards created without a deck.
const DefaultDeckID int64 = 1

// Deck describes the shared subject and conventions of a set of cards.
type Deck struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

// Card is one flashcard; Due is Unix seconds and Interval is days.
type Card struct {
	DeckID      int64   `json:"deckId"`
	ID          int64   `json:"id"`
	Term        string  `json:"term"`
	Translation string  `json:"translation"`
	Notes       string  `json:"notes"`
	Due         int64   `json:"due"`
	Interval    int     `json:"interval"`
	Ease        float64 `json:"ease"`
	Reviews     int     `json:"reviews"`
}

// Mistake groups all ratings for a card rated Again or Hard at least once.
type Mistake struct {
	Term        string `json:"term"`
	Translation string `json:"translation"`
	Again       int    `json:"again"`
	Hard        int    `json:"hard"`
	Reviews     int    `json:"reviews"`
}
