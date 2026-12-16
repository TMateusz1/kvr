package httpapi

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"kvr/internal/ai"
	"kvr/internal/config"
)

func (s *server) aiRequest(w http.ResponseWriter, r *http.Request, input any) (config.AI, bool) {
	cfg := s.store.Settings().AI
	if !cfg.Enabled {
		writeError(w, http.StatusForbidden, "AI is disabled")
		return cfg, false
	}
	return cfg, decodeBody(w, r, input)
}

func (s *server) hint(w http.ResponseWriter, r *http.Request) {
	var in struct {
		CardID  int64 `json:"cardId"`
		Reverse bool  `json:"reverse"`
	}
	cfg, ok := s.aiRequest(w, r, &in)
	if !ok {
		return
	}
	if in.CardID < 1 {
		writeError(w, http.StatusBadRequest, "provide a card ID")
		return
	}
	card, err := s.collection.Card(r.Context(), in.CardID)
	if err != nil {
		writeStoreError(w, err, "could not load card")
		return
	}
	deck, ok := s.loadDeck(w, card.DeckID)
	if !ok {
		return
	}
	text, err := ai.Hint(r.Context(), cfg, deck, card, in.Reverse)
	writeAIText(w, text, err)
}

func (s *server) explain(w http.ResponseWriter, r *http.Request) {
	var in struct {
		CardID  int64  `json:"cardId"`
		Reverse bool   `json:"reverse"`
		Answer  string `json:"answer"`
	}
	cfg, ok := s.aiRequest(w, r, &in)
	if !ok {
		return
	}
	if in.CardID < 1 || strings.TrimSpace(in.Answer) == "" || utf8.RuneCountInString(in.Answer) > 500 {
		writeError(w, http.StatusBadRequest, "provide a card ID and an answer of up to 500 characters")
		return
	}
	card, err := s.collection.Card(r.Context(), in.CardID)
	if err != nil {
		writeStoreError(w, err, "could not load card")
		return
	}
	deck, ok := s.loadDeck(w, card.DeckID)
	if !ok {
		return
	}
	text, err := ai.Explain(r.Context(), cfg, deck, card, in.Reverse, in.Answer)
	writeAIText(w, text, err)
}

func (s *server) summary(w http.ResponseWriter, r *http.Request) {
	var in struct {
		DeckID int64 `json:"deckId"`
	}
	cfg, ok := s.aiRequest(w, r, &in)
	if !ok {
		return
	}
	deck, ok := s.loadDeck(w, in.DeckID)
	if !ok {
		return
	}
	mistakes, err := s.collection.FrequentMistakes(r.Context(), deck.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load ratings")
		return
	}
	if len(mistakes) == 0 {
		writeAIText(w, "No current cards have been rated Again or Hard yet.", nil)
		return
	}
	text, err := ai.Summary(r.Context(), cfg, deck, mistakes)
	writeAIText(w, text, err)
}

func writeAIText(w http.ResponseWriter, text string, err error) {
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"text": text})
}

func (s *server) generate(w http.ResponseWriter, r *http.Request) {
	var in struct {
		DeckID int64  `json:"deckId"`
		Count  int    `json:"count"`
		Topic  string `json:"topic"`
	}
	cfg, ok := s.aiRequest(w, r, &in)
	if !ok {
		return
	}
	in.Topic = strings.TrimSpace(in.Topic)
	if in.Count < 1 || in.Count > 30 || (in.DeckID == 0 && in.Topic == "") || utf8.RuneCountInString(in.Topic) > 1000 {
		writeError(w, http.StatusBadRequest, "choose 1–30 cards and provide a deck or focus of up to 1000 characters")
		return
	}
	deck, ok := s.loadDeck(w, in.DeckID)
	if !ok {
		return
	}
	cards, err := ai.Generate(r.Context(), cfg, deck, in.Topic, in.Count)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	saved, err := s.collection.CreateBatch(r.Context(), cards)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save generated cards")
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}
