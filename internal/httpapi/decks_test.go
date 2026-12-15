package httpapi_test

import (
	"encoding/json"
	"strings"
	"testing"

	"kvr/internal/study"
)

func TestDeckLifecycle(t *testing.T) {
	h := newTestHandler(t)
	for _, body := range []string{
		`{"title":"  "}`,
		`{"title":"` + strings.Repeat("x", 101) + `"}`,
		`{"title":"A","description":"` + strings.Repeat("x", 1001) + `"}`,
	} {
		requireError(t, do(t, h, "POST", "/api/decks", body), 400)
	}
	requireError(t, do(t, h, "PUT", "/api/decks/no", `{"title":"A"}`), 400)
	requireError(t, do(t, h, "PUT", "/api/decks/999", `{"title":"A"}`), 404)
	rec := do(t, h, "POST", "/api/decks", `{"title":" Chemistry ","description":" Element to symbol "}`)
	requireStatus(t, rec, 201)
	var deck study.Deck
	if err := json.Unmarshal(rec.Body.Bytes(), &deck); err != nil || deck.ID <= 1 || deck.Title != "Chemistry" || deck.Description != "Element to symbol" {
		t.Fatalf("unexpected deck: %s", rec.Body)
	}
	id := itoa(deck.ID)
	requireStatus(t, do(t, h, "PUT", "/api/decks/"+id, `{"title":"Elements","description":"Symbols"}`), 200)
	rec = do(t, h, "GET", "/api/decks", "")
	requireStatus(t, rec, 200)
	var decks []study.Deck
	if err := json.Unmarshal(rec.Body.Bytes(), &decks); err != nil || len(decks) != 2 || decks[1].Title != "Elements" || decks[1].Description != "Symbols" {
		t.Fatalf("unexpected decks: %s", rec.Body)
	}
	requireError(t, do(t, h, "POST", "/api/cards", `{"term":"Silver","translation":"Ag","deckId":999}`), 404)
	rec = do(t, h, "POST", "/api/cards", `{"term":"Silver","translation":"Ag","deckId":`+id+`}`)
	requireStatus(t, rec, 201)
	card := decodeCard(t, rec)
	if card.DeckID != deck.ID {
		t.Fatalf("unexpected card: %+v", card)
	}
	path := "/api/cards/" + itoa(card.ID)
	requireStatus(t, do(t, h, "POST", path+"/review", `{"rating":3}`), 200)
	rec = do(t, h, "PUT", path, `{"term":"Silver","translation":"Ag","deckId":1}`)
	requireStatus(t, rec, 200)
	if moved := decodeCard(t, rec); moved.DeckID != 1 || moved.Reviews != 1 {
		t.Fatalf("unexpected move: %+v", moved)
	}
}
