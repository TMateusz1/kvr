package httpapi

import (
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"kvr/internal/store"
	"kvr/internal/study"
)

type cardInput struct {
	DeckID      int64  `json:"deckId"`
	Term        string `json:"term"`
	Translation string `json:"translation"`
	Notes       string `json:"notes"`
}

func (in *cardInput) normalize() error {
	in.Term = strings.TrimSpace(in.Term)
	in.Translation = strings.TrimSpace(in.Translation)
	if in.Term == "" {
		return errors.New("key is required")
	}
	if in.Translation == "" {
		return errors.New("value is required")
	}
	return nil
}

func (in cardInput) card() study.Card {
	return study.Card{DeckID: in.DeckID, Term: in.Term, Translation: in.Translation, Notes: in.Notes}
}

func (s *server) listCards(w http.ResponseWriter, _ *http.Request) {
	cards, err := s.collection.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list cards")
		return
	}
	writeJSON(w, http.StatusOK, cards)
}

func (s *server) createCard(w http.ResponseWriter, r *http.Request) {
	in, ok := s.decodeCardInput(w, r)
	if !ok {
		return
	}
	c, err := s.collection.Create(in.card())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create card")
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (s *server) updateCard(w http.ResponseWriter, r *http.Request) {
	id, ok := cardID(w, r)
	if !ok {
		return
	}
	in, ok := s.decodeCardInput(w, r)
	if !ok {
		return
	}
	c, err := s.collection.Update(id, in.card())
	if err != nil {
		writeStoreError(w, err, "could not update card")
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (s *server) deleteCard(w http.ResponseWriter, r *http.Request) {
	id, ok := cardID(w, r)
	if !ok {
		return
	}
	if err := s.collection.Delete(id); err != nil {
		writeStoreError(w, err, "could not delete card")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) reviewCard(w http.ResponseWriter, r *http.Request) {
	id, ok := cardID(w, r)
	if !ok {
		return
	}
	var in struct {
		Rating int `json:"rating"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if in.Rating < study.RatingAgain || in.Rating > study.RatingEasy {
		writeError(w, http.StatusBadRequest, "rating must be between 1 and 4")
		return
	}
	c, err := s.collection.Review(id, in.Rating)
	if err != nil {
		writeStoreError(w, err, "could not review card")
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (s *server) practiceCard(w http.ResponseWriter, r *http.Request) {
	id, ok := cardID(w, r)
	if !ok {
		return
	}
	var in struct {
		Rating   int    `json:"rating"`
		Practice string `json:"practice"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	if in.Rating < study.RatingAgain || in.Rating > study.RatingEasy {
		writeError(w, http.StatusBadRequest, "rating must be between 1 and 4")
		return
	}
	if !slices.Contains(store.PracticeModes, in.Practice) {
		writeError(w, http.StatusBadRequest, "invalid practice mode")
		return
	}
	e, err := s.collection.Practice(id, in.Rating, in.Practice)
	if err != nil {
		writeStoreError(w, err, "could not record practice")
		return
	}
	writeJSON(w, http.StatusOK, e)
}

func (s *server) decodeCardInput(w http.ResponseWriter, r *http.Request) (cardInput, bool) {
	var in cardInput
	if !decodeBody(w, r, &in) {
		return in, false
	}
	if err := in.normalize(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return in, false
	}
	if in.DeckID != 0 {
		_, ok := s.loadDeck(w, in.DeckID)
		return in, ok
	}
	return in, true
}

func cardID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "invalid card id")
		return 0, false
	}
	return id, true
}
