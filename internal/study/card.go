// Package study defines flashcards and their scheduling rules.
package study

// DefaultDeckID holds legacy cards and cards created without a deck.
const DefaultDeckID int64 = 1

// Deck describes the shared subject and conventions of a set of cards.
// KeyLang and ValueLang are optional BCP-47 language tags.
type Deck struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	KeyLang     string `json:"keyLang"`
	ValueLang   string `json:"valueLang"`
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

	// Forward FSRS & status fields
	Stability   float64 `json:"stability"`
	Difficulty  float64 `json:"difficulty"`
	Lapses      int     `json:"lapses"`
	LastReview  int64   `json:"lastReview"`
	Suspended   bool    `json:"suspended"`
	BuriedUntil int64   `json:"buriedUntil"`
	Leech       bool    `json:"leech"`

	// Reverse (Value -> Key) independent scheduling state
	RevDue        int64   `json:"revDue"`
	RevInterval   int     `json:"revInterval"`
	RevEase       float64 `json:"revEase"`
	RevReviews    int     `json:"revReviews"`
	RevStability  float64 `json:"revStability"`
	RevDifficulty float64 `json:"revDifficulty"`
	RevLapses     int     `json:"revLapses"`
	RevLastReview int64   `json:"revLastReview"`
}

// LeechThreshold is the lapse count at which a card becomes a leech.
const LeechThreshold = 8

// IsLeech reports whether either direction has lapsed enough times.
func (c Card) IsLeech() bool {
	return c.Lapses >= LeechThreshold || c.RevLapses >= LeechThreshold
}

// HistoryEvent is one past rating, used to bootstrap FSRS state.
type HistoryEvent struct {
	At      int64
	Rating  int
	Reverse bool
}

// Mistake groups all ratings for a card rated Again or Hard at least once.
type Mistake struct {
	Term        string `json:"term"`
	Translation string `json:"translation"`
	Again       int    `json:"again"`
	Hard        int    `json:"hard"`
	Reviews     int    `json:"reviews"`
}
