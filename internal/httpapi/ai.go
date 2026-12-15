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
		CardID   int64  `json:"cardId"`
		Language string `json:"language"`
	}
	cfg, ok := s.aiRequest(w, r, &in)
	if !ok {
		return
	}
	if in.CardID < 1 || (in.Language != "en" && in.Language != "pl") {
		writeError(w, http.StatusBadRequest, "provide a card ID and language (en or pl)")
		return
	}
	card, err := s.store.Card(r.Context(), in.CardID)
	if err != nil {
		writeStoreError(w, err, "could not load card")
		return
	}
	text, err := ai.Hint(r.Context(), cfg, card, in.Language)
	writeAIText(w, text, err)
}

func (s *server) summary(w http.ResponseWriter, r *http.Request) {
	cfg, ok := s.aiRequest(w, r, &struct{}{})
	if !ok {
		return
	}
	words, err := s.store.FrequentMistakes(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load ratings")
		return
	}
	if len(words) == 0 {
		writeAIText(w, "No current cards have been rated Again or Hard yet.", nil)
		return
	}
	text, err := ai.Summary(r.Context(), cfg, words)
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
		Count int    `json:"count"`
		Topic string `json:"topic"`
	}
	cfg, ok := s.aiRequest(w, r, &in)
	if !ok {
		return
	}
	in.Topic = strings.TrimSpace(in.Topic)
	if in.Count < 1 || in.Count > 30 || in.Topic == "" || utf8.RuneCountInString(in.Topic) > 1000 {
		writeError(w, http.StatusBadRequest, "choose 1–30 cards and describe a topic in 1–1000 characters")
		return
	}
	cards, err := ai.Generate(r.Context(), cfg, in.Topic, in.Count)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	saved, err := s.store.CreateBatch(r.Context(), cards)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not save generated cards")
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}
