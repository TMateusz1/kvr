package httpapi_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"kvr/internal/config"
	"kvr/internal/httpapi"
	"kvr/internal/study"
)

func TestDeckLanguages(t *testing.T) {
	h := newTestHandler(t)
	rec := do(t, h, "POST", "/api/decks", `{"title":"Japanese","keyLang":" en-US ","valueLang":"ja-JP"}`)
	requireStatus(t, rec, 201)
	var deck study.Deck
	if err := json.Unmarshal(rec.Body.Bytes(), &deck); err != nil {
		t.Fatal(err)
	}
	if deck.KeyLang != "en-US" || deck.ValueLang != "ja-JP" {
		t.Fatalf("created deck langs = %q/%q, want en-US/ja-JP", deck.KeyLang, deck.ValueLang)
	}
	path := "/api/decks/" + itoa(deck.ID)
	rec = do(t, h, "PUT", path, `{"title":"Japanese","keyLang":"aaa-abcdefgh-abcdefgh-abcdefgh-abcd","valueLang":"zh-Hant-TW"}`)
	requireStatus(t, rec, 200)
	if err := json.Unmarshal(rec.Body.Bytes(), &deck); err != nil {
		t.Fatal(err)
	}
	if deck.KeyLang != "aaa-abcdefgh-abcdefgh-abcdefgh-abcd" || deck.ValueLang != "zh-Hant-TW" {
		t.Fatalf("updated deck langs = %q/%q", deck.KeyLang, deck.ValueLang)
	}
	rec = do(t, h, "PUT", path, `{"title":"Japanese"}`)
	requireStatus(t, rec, 200)
	if err := json.Unmarshal(rec.Body.Bytes(), &deck); err != nil {
		t.Fatal(err)
	}
	if deck.KeyLang != "" || deck.ValueLang != "" {
		t.Fatalf("omitted langs = %q/%q, want cleared", deck.KeyLang, deck.ValueLang)
	}
	for _, tag := range []string{"e", "english", "en_US", "en-", "-en", "en-US-", "12", "en-abcdefghi", "aaa" + strings.Repeat("-abcdefgh", 4)} {
		requireError(t, do(t, h, "POST", "/api/decks", `{"title":"X","keyLang":`+quote(tag)+`}`), 400)
		requireError(t, do(t, h, "POST", "/api/decks", `{"title":"X","valueLang":`+quote(tag)+`}`), 400)
		requireError(t, do(t, h, "PUT", path, `{"title":"X","keyLang":`+quote(tag)+`}`), 400)
	}
}

func TestReverseReviewLeavesForwardUntouched(t *testing.T) {
	h := newTestHandler(t)
	c := createTestCard(t, h)
	path := "/api/cards/" + itoa(c.ID) + "/review"
	rec := do(t, h, "POST", path, `{"rating":3,"reverse":true}`)
	requireStatus(t, rec, 200)
	rev := decodeCard(t, rec)
	if rev.RevReviews != 1 || rev.RevInterval != 3 || rev.RevDue <= time.Now().Unix() {
		t.Fatalf("reverse schedule = %+v, want first Good review", rev)
	}
	if rev.Reviews != c.Reviews || rev.Interval != c.Interval || rev.Due != c.Due || rev.Ease != c.Ease {
		t.Fatalf("reverse review changed forward schedule: before %+v, after %+v", c, rev)
	}
	rec = do(t, h, "POST", path, `{"rating":3}`)
	requireStatus(t, rec, 200)
	fwd := decodeCard(t, rec)
	if fwd.Reviews != 1 || fwd.Interval != 3 {
		t.Fatalf("forward schedule = %+v, want first Good review", fwd)
	}
	if fwd.RevReviews != rev.RevReviews || fwd.RevInterval != rev.RevInterval || fwd.RevDue != rev.RevDue {
		t.Fatalf("forward review changed reverse schedule: before %+v, after %+v", rev, fwd)
	}
}

func TestSuspendCard(t *testing.T) {
	h := newTestHandler(t)
	c := createTestCard(t, h)
	path := "/api/cards/" + itoa(c.ID) + "/suspend"
	rec := do(t, h, "POST", path, `{"suspended":true}`)
	requireStatus(t, rec, 200)
	if got := decodeCard(t, rec); !got.Suspended {
		t.Fatalf("suspended = false, want true: %+v", got)
	}
	rec = do(t, h, "POST", path, `{"suspended":false}`)
	requireStatus(t, rec, 200)
	if got := decodeCard(t, rec); got.Suspended {
		t.Fatalf("suspended = true, want false: %+v", got)
	}
	requireError(t, do(t, h, "POST", path, `{}`), 400)
	requireError(t, do(t, h, "POST", path, `{"suspended":"yes"}`), 400)
	requireError(t, do(t, h, "POST", "/api/cards/999999/suspend", `{"suspended":true}`), 404)
	requireError(t, do(t, h, "POST", "/api/cards/abc/suspend", `{"suspended":true}`), 400)
}

func TestBuryCard(t *testing.T) {
	h := newTestHandler(t)
	c := createTestCard(t, h)
	path := "/api/cards/" + itoa(c.ID) + "/bury"
	before := time.Now().Unix()
	rec := do(t, h, "POST", path, `{}`)
	requireStatus(t, rec, 200)
	got := decodeCard(t, rec)
	if got.BuriedUntil < before+86400-5 || got.BuriedUntil > before+86400+5 {
		t.Fatalf("buriedUntil = %d, want ~%d", got.BuriedUntil, before+86400)
	}
	rec = do(t, h, "POST", path, `{"until":0}`)
	requireStatus(t, rec, 200)
	if got := decodeCard(t, rec); got.BuriedUntil < before+86400-5 {
		t.Fatalf("until 0 buriedUntil = %d, want default day", got.BuriedUntil)
	}
	rec = do(t, h, "POST", path, `{"until":`+itoa(before+3600)+`}`)
	requireStatus(t, rec, 200)
	if got := decodeCard(t, rec); got.BuriedUntil != before+3600 {
		t.Fatalf("buriedUntil = %d, want %d", got.BuriedUntil, before+3600)
	}
	requireError(t, do(t, h, "POST", "/api/cards/999999/bury", `{}`), 404)
	requireError(t, do(t, h, "POST", "/api/cards/abc/bury", `{}`), 400)
}

type bulkResult struct {
	Affected int          `json:"affected"`
	Cards    []study.Card `json:"cards"`
}

func doBulk(t *testing.T, h http.Handler, body string) bulkResult {
	t.Helper()
	rec := do(t, h, "POST", "/api/cards/bulk", body)
	requireStatus(t, rec, 200)
	var out bulkResult
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("bulk body is not JSON: %v (%s)", err, rec.Body.String())
	}
	return out
}

func TestBulkActions(t *testing.T) {
	h := newTestHandler(t)
	a, b := createTestCard(t, h), createTestCard(t, h)
	rec := do(t, h, "POST", "/api/decks", `{"title":"Target"}`)
	requireStatus(t, rec, 201)
	var deck study.Deck
	if err := json.Unmarshal(rec.Body.Bytes(), &deck); err != nil {
		t.Fatal(err)
	}
	ids := `"ids":[` + itoa(a.ID) + `,` + itoa(b.ID) + `]`
	out := doBulk(t, h, `{`+ids+`,"action":"move","deckId":`+itoa(deck.ID)+`}`)
	if out.Affected != 2 || len(out.Cards) != 2 {
		t.Fatalf("move result = %+v, want 2 affected cards", out)
	}
	for _, card := range out.Cards {
		if card.DeckID != deck.ID {
			t.Fatalf("moved card %+v, want deck %d", card, deck.ID)
		}
	}
	out = doBulk(t, h, `{`+ids+`,"action":"suspend"}`)
	if out.Affected != 2 || !out.Cards[0].Suspended || !out.Cards[1].Suspended {
		t.Fatalf("suspend result = %+v, want 2 suspended cards", out)
	}
	out = doBulk(t, h, `{`+ids+`,"action":"unsuspend"}`)
	if out.Affected != 2 || out.Cards[0].Suspended || out.Cards[1].Suspended {
		t.Fatalf("unsuspend result = %+v, want 2 active cards", out)
	}
	out = doBulk(t, h, `{"ids":[`+itoa(a.ID)+`,`+itoa(b.ID)+`,999999],"action":"delete"}`)
	if out.Affected != 2 || len(out.Cards) != 0 {
		t.Fatalf("delete result = %+v, want 2 affected and no cards", out)
	}
	rec = do(t, h, "GET", "/api/cards", "")
	requireStatus(t, rec, 200)
	var cards []study.Card
	if err := json.Unmarshal(rec.Body.Bytes(), &cards); err != nil {
		t.Fatal(err)
	}
	if len(cards) != 8 {
		t.Fatalf("list has %d cards after bulk delete, want 8", len(cards))
	}
}

func TestBulkValidation(t *testing.T) {
	h := newTestHandler(t)
	c := createTestCard(t, h)
	id := itoa(c.ID)
	for _, body := range []string{
		`{"ids":[],"action":"delete"}`,
		`{"action":"delete"}`,
		`{"ids":[` + strings.Repeat("1,", 500) + `1],"action":"delete"}`,
		`{"ids":[0],"action":"delete"}`,
		`{"ids":[-1],"action":"suspend"}`,
		`{"ids":[` + id + `],"action":"archive"}`,
		`{"ids":[` + id + `]}`,
		`{"ids":[` + id + `],"action":"move"}`,
		`{"ids":[` + id + `],"action":"move","deckId":0}`,
	} {
		requireError(t, do(t, h, "POST", "/api/cards/bulk", body), 400)
	}
	requireError(t, do(t, h, "POST", "/api/cards/bulk", `{"ids":[`+id+`],"action":"move","deckId":999}`), 404)
	if out := doBulk(t, h, `{"ids":[`+strings.Repeat("999999,", 499)+`999999],"action":"suspend"}`); out.Affected != 0 {
		t.Fatalf("500 missing IDs affected = %d, want 0", out.Affected)
	}
}

func TestBulkOwnership(t *testing.T) {
	s := newTestStore(t)
	admin := asUser(t, s, 1)
	raw := httpapi.New(s, fstest.MapFS{})
	rec := do(t, raw, "POST", "/api/register", alice)
	requireStatus(t, rec, 200)
	client := withCookie(raw, rec.Result().Cookies()[0])
	adminCard := createTestCard(t, admin)
	clientCard := createTestCard(t, client)
	if out := doBulk(t, client, `{"ids":[`+itoa(adminCard.ID)+`],"action":"suspend"}`); out.Affected != 0 {
		t.Fatalf("client suspended %d admin cards, want 0", out.Affected)
	}
	if out := doBulk(t, admin, `{"ids":[`+itoa(clientCard.ID)+`],"action":"delete"}`); out.Affected != 0 {
		t.Fatalf("admin deleted %d client cards, want 0", out.Affected)
	}
	requireError(t, do(t, client, "POST", "/api/cards/bulk", `{"ids":[`+itoa(clientCard.ID)+`],"action":"move","deckId":1}`), 404)
	requireError(t, do(t, admin, "POST", "/api/cards/bulk", `{"ids":[`+itoa(adminCard.ID)+`],"action":"move","deckId":`+itoa(clientCard.DeckID)+`}`), 404)
	rec = do(t, client, "GET", "/api/cards", "")
	requireStatus(t, rec, 200)
	var cards []study.Card
	if err := json.Unmarshal(rec.Body.Bytes(), &cards); err != nil || len(cards) != 1 {
		t.Fatalf("client cards = %s, want the untouched card", rec.Body)
	}
}

func TestAIExplain(t *testing.T) {
	var calls atomic.Int32
	var payload atomic.Value
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		body, _ := io.ReadAll(r.Body)
		payload.Store(string(body))
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"A minor typo: the expected word differs by one letter."},"finish_reason":"stop"}]}`)
	}))
	defer provider.Close()
	s := newTestStore(t)
	h := asUser(t, s, 1)
	c := createTestCard(t, h)
	body := `{"cardId":` + itoa(c.ID) + `,"reverse":true,"answer":"kat"}`
	requireError(t, do(t, h, "POST", "/api/ai/explain", body), 403)
	if err := s.SetAI(config.AI{Enabled: true, APIKey: "test-key", Model: "demo", BaseURL: provider.URL}); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []string{
		`{"cardId":0,"answer":"kat"}`,
		`{"cardId":` + itoa(c.ID) + `,"answer":""}`,
		`{"cardId":` + itoa(c.ID) + `,"answer":"   "}`,
		`{"cardId":` + itoa(c.ID) + `,"answer":"` + strings.Repeat("x", 501) + `"}`,
	} {
		requireError(t, do(t, h, "POST", "/api/ai/explain", invalid), 400)
	}
	requireError(t, do(t, h, "POST", "/api/ai/explain", `{"cardId":999999,"answer":"kat"}`), 404)
	if calls.Load() != 0 {
		t.Fatal("unexpected provider request before a valid explain")
	}
	rec := do(t, h, "POST", "/api/ai/explain", body)
	requireStatus(t, rec, 200)
	var out struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.Text == "" {
		t.Fatalf("explain body = %s", rec.Body)
	}
	if calls.Load() != 1 {
		t.Fatal("expected one provider request")
	}
	var sent struct {
		Messages []struct {
			Content string `json:"content"`
		} `json:"messages"`
	}
	if err := json.Unmarshal([]byte(payload.Load().(string)), &sent); err != nil || len(sent.Messages) != 2 {
		t.Fatalf("provider payload = %v", payload.Load())
	}
	var data map[string]string
	if err := json.Unmarshal([]byte(sent.Messages[1].Content), &data); err != nil {
		t.Fatal(err)
	}
	if data["shown"] != "cat" || data["expected"] != "kot" || data["submitted"] != "kat" {
		t.Fatalf("reverse explain data = %v, want shown cat, expected kot, submitted kat", data)
	}
}

func TestSchedulerSetting(t *testing.T) {
	s := newTestStore(t)
	h := asUser(t, s, 1)
	const path = "/api/settings/scheduler"
	rec := do(t, h, "PUT", path, `{"scheduler":"fsrs"}`)
	requireStatus(t, rec, 200)
	var settings config.Settings
	if err := json.Unmarshal(rec.Body.Bytes(), &settings); err != nil || settings.Scheduler != "fsrs" {
		t.Fatalf("scheduler settings = %s, want fsrs", rec.Body)
	}
	if got := s.Settings().Scheduler; got != "fsrs" {
		t.Fatalf("stored scheduler = %q, want fsrs", got)
	}
	for _, body := range []string{`{"scheduler":"bogus"}`, `{"scheduler":""}`, `{}`, `{"scheduler":1}`} {
		requireError(t, do(t, h, "PUT", path, body), 400)
	}
	if got := s.Settings().Scheduler; got != "fsrs" {
		t.Fatalf("invalid change mutated scheduler to %q", got)
	}
	rec = do(t, h, "PUT", path, `{"scheduler":" SM2 "}`)
	requireStatus(t, rec, 200)
	if got := s.Settings().Scheduler; got != "sm2" {
		t.Fatalf("stored scheduler = %q, want sm2", got)
	}
	raw := httpapi.New(s, fstest.MapFS{})
	rec = do(t, raw, "POST", "/api/register", alice)
	requireStatus(t, rec, 200)
	client := withCookie(raw, rec.Result().Cookies()[0])
	requireError(t, do(t, client, "PUT", path, `{"scheduler":"fsrs"}`), 403)
	requireError(t, do(t, raw, "PUT", path, `{"scheduler":"fsrs"}`), 401)
}

func TestBackupDownload(t *testing.T) {
	s := newTestStore(t)
	h := asUser(t, s, 1)
	rec := do(t, h, "GET", "/api/settings/backup", "")
	requireStatus(t, rec, 200)
	if !bytes.HasPrefix(rec.Body.Bytes(), []byte("SQLite format 3\x00")) {
		t.Fatal("backup body does not start with the SQLite header")
	}
	if got := rec.Header().Get("Content-Type"); got != "application/vnd.sqlite3" {
		t.Fatalf("Content-Type = %q, want application/vnd.sqlite3", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}
	disposition := rec.Header().Get("Content-Disposition")
	stamp, ok := strings.CutPrefix(disposition, `attachment; filename="kvr-backup-`)
	if !ok {
		t.Fatalf("Content-Disposition = %q, want attachment with kvr-backup filename", disposition)
	}
	stamp, ok = strings.CutSuffix(stamp, `.db"`)
	if !ok {
		t.Fatalf("Content-Disposition = %q, want .db filename", disposition)
	}
	if _, err := time.Parse("20060102-150405", stamp); err != nil {
		t.Fatalf("filename timestamp %q: %v", stamp, err)
	}
	raw := httpapi.New(s, fstest.MapFS{})
	rec = do(t, raw, "POST", "/api/register", alice)
	requireStatus(t, rec, 200)
	client := withCookie(raw, rec.Result().Cookies()[0])
	requireError(t, do(t, client, "GET", "/api/settings/backup", ""), 403)
	requireError(t, do(t, raw, "GET", "/api/settings/backup", ""), 401)
}
