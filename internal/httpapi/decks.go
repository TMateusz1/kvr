package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"kvr/internal/store"
	"kvr/internal/study"
)

func (s *server) listDecks(w http.ResponseWriter, _ *http.Request) {
	decks, err := s.store.Decks()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list decks")
		return
	}
	writeJSON(w, http.StatusOK, decks)
}

func (s *server) saveDeck(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)
	if in.Title == "" || utf8.RuneCountInString(in.Title) > 100 || utf8.RuneCountInString(in.Description) > 1000 {
		writeError(w, http.StatusBadRequest, "use a title of 1–100 characters and a description of up to 1000 characters")
		return
	}
	if r.Method == http.MethodPost {
		deck, err := s.store.CreateDeck(in.Title, in.Description)
		writeDeck(w, http.StatusCreated, deck, err)
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "invalid deck id")
		return
	}
	deck, err := s.store.UpdateDeck(id, in.Title, in.Description)
	writeDeck(w, http.StatusOK, deck, err)
}

func writeDeck(w http.ResponseWriter, status int, deck study.Deck, err error) {
	if err != nil {
		writeDeckError(w, err)
		return
	}
	writeJSON(w, status, deck)
}

func writeDeckError(w http.ResponseWriter, err error) {
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "deck not found")
		return
	}
	writeError(w, http.StatusInternalServerError, "could not access deck")
}

func (s *server) loadDeck(w http.ResponseWriter, id int64) (study.Deck, bool) {
	if id == 0 {
		id = study.DefaultDeckID
	}
	deck, err := s.store.Deck(id)
	if err != nil {
		writeDeckError(w, err)
		return study.Deck{}, false
	}
	return deck, true
}
