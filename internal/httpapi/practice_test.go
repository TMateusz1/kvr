package httpapi_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"kvr/internal/store"
	"kvr/internal/study"
)

func TestPracticeRecordsEventWithoutScheduleChange(t *testing.T) {
	h := newTestHandler(t)
	c := createTestCard(t, h)
	before := time.Now().Unix()
	rec := do(t, h, http.MethodPost, "/api/cards/"+itoa(c.ID)+"/practice", `{"rating":2,"practice":"mistakes"}`)
	requireStatus(t, rec, http.StatusOK)
	var e store.ReviewEvent
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("practice body is not JSON: %v (%s)", err, rec.Body.String())
	}
	after := time.Now().Unix()
	if e.CardID != c.ID || e.Rating != 2 || e.Practice != "mistakes" || e.At < before || e.At > after {
		t.Fatalf("practice event = %+v, want card %d rating 2 mode mistakes in [%d, %d]", e, c.ID, before, after)
	}

	rec = do(t, h, http.MethodGet, "/api/cards", "")
	requireStatus(t, rec, http.StatusOK)
	var cards []study.Card
	if err := json.Unmarshal(rec.Body.Bytes(), &cards); err != nil {
		t.Fatal(err)
	}
	for _, stored := range cards {
		if stored.ID == c.ID && stored != c {
			t.Fatalf("practice changed the card: %+v, want %+v", stored, c)
		}
	}

	rec = do(t, h, http.MethodGet, "/api/stats", "")
	requireStatus(t, rec, http.StatusOK)
	var events []store.ReviewEvent
	if err := json.Unmarshal(rec.Body.Bytes(), &events); err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0] != e {
		t.Fatalf("stats = %+v, want the practice event %+v", events, e)
	}
	var raw []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	if len(raw[0]) != 5 || raw[0]["practice"] != "mistakes" {
		t.Fatalf("stats event fields = %v, want cardId, deckId, at, rating, practice", raw[0])
	}
}

func TestPracticeAcceptsAllModes(t *testing.T) {
	h := newTestHandler(t)
	c := createTestCard(t, h)
	for _, mode := range store.PracticeModes {
		rec := do(t, h, http.MethodPost, "/api/cards/"+itoa(c.ID)+"/practice", `{"rating":4,"practice":`+quote(mode)+`}`)
		requireStatus(t, rec, http.StatusOK)
		var e store.ReviewEvent
		if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
			t.Fatal(err)
		}
		if e.Practice != mode || e.CardID != c.ID || e.Rating != 4 {
			t.Fatalf("mode %q: event = %+v", mode, e)
		}
	}
}

func TestPracticeValidation(t *testing.T) {
	h := newTestHandler(t)
	c := createTestCard(t, h)
	target := "/api/cards/" + itoa(c.ID) + "/practice"
	for _, body := range []string{
		`{"rating":0,"practice":"weak"}`,
		`{"rating":5,"practice":"weak"}`,
		`{"rating":3}`,
		`{"rating":3,"practice":""}`,
		`{"rating":3,"practice":"bogus"}`,
		`{"rating":3,"practice":"weak","extra":1}`,
		`{"rating":"3","practice":"weak"}`,
		`{}`,
	} {
		requireError(t, do(t, h, http.MethodPost, target, body), http.StatusBadRequest)
	}
	requireError(t, do(t, h, http.MethodPost, "/api/cards/999999/practice", `{"rating":3,"practice":"weak"}`), http.StatusNotFound)
	rec := do(t, h, http.MethodGet, "/api/stats", "")
	requireStatus(t, rec, http.StatusOK)
	if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
		t.Fatalf("failed practice recorded events: %s", got)
	}
}
