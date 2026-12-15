package httpapi_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"kvr/internal/httpapi"
	"kvr/internal/store"
)

func TestStatsEmptyArray(t *testing.T) {
	h := newTestHandler(t)
	rec := do(t, h, http.MethodGet, "/api/stats", "")
	requireStatus(t, rec, http.StatusOK)
	if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
		t.Fatalf("stats body = %s, want []", got)
	}
}

func TestStatsRecordsReviews(t *testing.T) {
	h := newTestHandler(t)
	a := createTestCard(t, h)
	b := createTestCard(t, h)
	before := time.Now().Unix()
	for _, rv := range []struct {
		id     int64
		rating int
	}{
		{a.ID, 3},
		{b.ID, 1},
		{a.ID, 4},
	} {
		rec := do(t, h, http.MethodPost, "/api/cards/"+itoa(rv.id)+"/review", `{"rating":`+itoa(int64(rv.rating))+`}`)
		requireStatus(t, rec, http.StatusOK)
	}
	after := time.Now().Unix()

	rec := do(t, h, http.MethodGet, "/api/stats", "")
	requireStatus(t, rec, http.StatusOK)
	var events []store.ReviewEvent
	if err := json.Unmarshal(rec.Body.Bytes(), &events); err != nil {
		t.Fatalf("stats body is not a JSON array: %v (%s)", err, rec.Body.String())
	}
	want := []store.ReviewEvent{
		{CardID: a.ID, Rating: 3},
		{CardID: b.ID, Rating: 1},
		{CardID: a.ID, Rating: 4},
	}
	if len(events) != len(want) {
		t.Fatalf("stats has %d events, want %d: %s", len(events), len(want), rec.Body.String())
	}
	var raw []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	for i, e := range events {
		if e.CardID != want[i].CardID || e.Rating != want[i].Rating {
			t.Fatalf("event %d = %+v, want card %d rating %d", i, e, want[i].CardID, want[i].Rating)
		}
		if e.At < before || e.At > after {
			t.Fatalf("event %d at = %d, want Unix seconds in [%d, %d]", i, e.At, before, after)
		}
		if i > 0 && e.At < events[i-1].At {
			t.Fatalf("events not chronological: %d before %d", events[i-1].At, e.At)
		}
		if len(raw[i]) != 4 {
			t.Fatalf("event %d has %d fields, want cardId, deckId, at, rating: %v", i, len(raw[i]), raw[i])
		}
		for _, key := range []string{"cardId", "deckId", "at", "rating"} {
			if _, ok := raw[i][key].(float64); !ok {
				t.Fatalf("event %d field %q is not a JSON number: %v", i, key, raw[i][key])
			}
		}
	}
}

func TestStatsSurviveDeletionWithoutText(t *testing.T) {
	h := newTestHandler(t)
	c := createTestCard(t, h)
	rec := do(t, h, http.MethodPost, "/api/cards/"+itoa(c.ID)+"/review", `{"rating":3}`)
	requireStatus(t, rec, http.StatusOK)
	rec = do(t, h, http.MethodDelete, "/api/cards/"+itoa(c.ID), "")
	requireStatus(t, rec, http.StatusNoContent)

	rec = do(t, h, http.MethodGet, "/api/stats", "")
	requireStatus(t, rec, http.StatusOK)
	var events []store.ReviewEvent
	if err := json.Unmarshal(rec.Body.Bytes(), &events); err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].CardID != c.ID || events[0].Rating != 3 {
		t.Fatalf("stats after deletion = %+v, want one event for card %d", events, c.ID)
	}
	if strings.Contains(rec.Body.String(), "kot") || strings.Contains(rec.Body.String(), "cat") {
		t.Fatalf("stats retained card text: %s", rec.Body.String())
	}
}

func TestStatsPersistAcrossRestart(t *testing.T) {
	s := newTestStore(t)
	h := httpapi.New(s, fstest.MapFS{})
	c := createTestCard(t, h)
	rec := do(t, h, http.MethodPost, "/api/cards/"+itoa(c.ID)+"/review", `{"rating":2}`)
	requireStatus(t, rec, http.StatusOK)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := store.Open("")
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	h2 := httpapi.New(reopened, fstest.MapFS{})
	rec = do(t, h2, http.MethodGet, "/api/stats", "")
	requireStatus(t, rec, http.StatusOK)
	var events []store.ReviewEvent
	if err := json.Unmarshal(rec.Body.Bytes(), &events); err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].CardID != c.ID || events[0].Rating != 2 {
		t.Fatalf("stats after restart = %+v, want one event for card %d", events, c.ID)
	}
}
