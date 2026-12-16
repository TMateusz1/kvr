package httpapi

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"kvr/internal/store"
	"kvr/internal/study"
)

var langTag = regexp.MustCompile(`^[A-Za-z]{2,3}(-[A-Za-z0-9]{2,8})*$`)

func validLangTag(s string) bool {
	return s == "" || (len(s) <= 35 && langTag.MatchString(s))
}

func (s *server) listDecks(w http.ResponseWriter, _ *http.Request) {
	decks, err := s.collection.Decks()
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
		KeyLang     string `json:"keyLang"`
		ValueLang   string `json:"valueLang"`
	}
	if !decodeBody(w, r, &in) {
		return
	}
	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)
	in.KeyLang = strings.TrimSpace(in.KeyLang)
	in.ValueLang = strings.TrimSpace(in.ValueLang)
	if in.Title == "" || utf8.RuneCountInString(in.Title) > 100 || utf8.RuneCountInString(in.Description) > 1000 {
		writeError(w, http.StatusBadRequest, "use a title of 1–100 characters and a description of up to 1000 characters")
		return
	}
	if !validLangTag(in.KeyLang) || !validLangTag(in.ValueLang) {
		writeError(w, http.StatusBadRequest, "use a valid BCP-47 language tag such as en-US or ja-JP")
		return
	}
	if r.Method == http.MethodPost {
		deck, err := s.collection.CreateDeckLangs(in.Title, in.Description, in.KeyLang, in.ValueLang)
		writeDeck(w, http.StatusCreated, deck, err)
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "invalid deck id")
		return
	}
	deck, err := s.collection.UpdateDeckLangs(id, in.Title, in.Description, in.KeyLang, in.ValueLang)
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
	deck, err := s.collection.Deck(id)
	if err != nil {
		writeDeckError(w, err)
		return study.Deck{}, false
	}
	return deck, true
}
