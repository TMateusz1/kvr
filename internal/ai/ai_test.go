package ai

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kvr/internal/config"
	"kvr/internal/study"
)

func provider(t *testing.T, handler http.HandlerFunc) config.AI {
	t.Helper()
	s := httptest.NewServer(handler)
	t.Cleanup(s.Close)
	return config.AI{Enabled: true, Model: "custom/model", APIKey: "test-secret", BaseURL: s.URL + "/api/v1/"}
}

func answer(t *testing.T, w http.ResponseWriter, text string) {
	t.Helper()
	content, err := json.Marshal(text)
	if err != nil {
		t.Error(err)
	}
	_, _ = fmt.Fprintf(w, `{"choices":[{"message":{"content":%s},"finish_reason":"stop"}]}`, content)
}

func TestHint(t *testing.T) {
	for lang, side := range map[string]string{"en": "English", "pl": "Polish"} {
		t.Run(lang, func(t *testing.T) {
			cfg := provider(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "POST" || r.URL.Path != "/api/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer test-secret" || r.Header.Get("Content-Type") != "application/json" {
					t.Error("unexpected provider request")
				}
				var req struct {
					Model    string
					Messages []message
				}
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Messages) != 2 || req.Model != "custom/model" {
					t.Errorf("unexpected request body: %+v, %v", req, err)
					return
				}
				prompt, input := req.Messages[0], req.Messages[1]
				if prompt.Role != "system" || !strings.Contains(prompt.Content, "in "+side) || input.Role != "user" || input.Content != `{"English":"go","Polish":"iść"}` {
					t.Errorf("unexpected hint messages: %+v", req.Messages)
				}
				answer(t, w, "  A definition.\n")
			})
			got, err := Hint(t.Context(), cfg, study.Card{Term: "go", Translation: "iść", Notes: "private"}, lang)
			if err != nil || got != "A definition." {
				t.Fatalf("Hint = %q, %v", got, err)
			}
		})
	}
}

func TestGenerate(t *testing.T) {
	const one = `{"term":" go ","translation":" iść ","id":3,"notes":"ignore this","due":1}`
	cfg := provider(t, func(w http.ResponseWriter, r *http.Request) { answer(t, w, "["+one+"]") })
	cards, err := Generate(t.Context(), cfg, "travel", 1)
	if err != nil || len(cards) != 1 || cards[0] != (study.Card{Term: "go", Translation: "iść"}) {
		t.Fatalf("Generate = %+v, %v", cards, err)
	}
	fenced := provider(t, func(w http.ResponseWriter, _ *http.Request) { answer(t, w, "```json\n["+one+"]\n```") })
	if batch, err := Generate(t.Context(), fenced, "travel", 1); err != nil || len(batch) != 1 || batch[0] != cards[0] {
		t.Fatalf("fenced JSON failed: %v", err)
	}
	for name, content := range map[string]string{
		"extra prose": "```json\n[" + one + `,{"term":"fly","translation":"lecieć"}]` + "\n```\ncomment",
		"invalid":     "unstructured",
		"incomplete":  "[" + one + "]",
		"missing":     "[" + one + `,{"term":"fly"}]`,
		"blank":       "[" + one + `,{"term":"fly","translation":" "}]`,
		"duplicate":   "[" + one + `,{"term":"GO","translation":"jechać"}]`,
		"multiline":   "[" + one + `,{"term":"a\nb","translation":"c"}]`,
	} {
		t.Run(name, func(t *testing.T) {
			cfg := provider(t, func(w http.ResponseWriter, r *http.Request) { answer(t, w, content) })
			if cards, err := Generate(t.Context(), cfg, "travel", 2); err == nil || cards != nil {
				t.Fatalf("accepted invalid batch: %+v", cards)
			}
		})
	}
}

func TestProviderErrors(t *testing.T) {
	for name, handler := range map[string]http.HandlerFunc{
		"redirect": func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/other" {
				t.Error("followed redirect")
			}
			http.Redirect(w, r, "/other", http.StatusTemporaryRedirect)
		},
		"unauthorized": func(w http.ResponseWriter, r *http.Request) { http.Error(w, "test-secret", http.StatusUnauthorized) },
		"invalid":      func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("test-secret")) },
		"oversized":    func(w http.ResponseWriter, r *http.Request) { answer(t, w, strings.Repeat("x", 1<<20)) },
		"empty":        func(w http.ResponseWriter, r *http.Request) { answer(t, w, " ") },
		"partial": func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"partial"},"finish_reason":"length"}]}`))
		},
	} {
		t.Run(name, func(t *testing.T) {
			cfg := provider(t, handler)
			got, err := Hint(t.Context(), cfg, study.Card{Term: "go", Translation: "iść"}, "en")
			if err == nil || got != "" || strings.Contains(err.Error(), cfg.APIKey) {
				t.Fatalf("unsafe provider response: %q, %v", got, err)
			}
		})
	}
}

func TestDisabledOrIncompleteSettings(t *testing.T) {
	cfg := provider(t, func(w http.ResponseWriter, r *http.Request) { t.Error("unexpected provider request") })
	disabled, missingKey, missingModel := cfg, cfg, cfg
	disabled.Enabled = false
	missingKey.APIKey = ""
	missingModel.Model = ""
	for _, c := range []config.AI{disabled, missingKey, missingModel} {
		if _, err := Summary(t.Context(), c, []study.Mistake{{Term: "go", Translation: "iść", Again: 1, Reviews: 1}}); err == nil {
			t.Error("expected configuration error")
		}
	}
}

func TestHintRejectsSpoilers(t *testing.T) {
	card := study.Card{Term: "go", Translation: "iść"}
	for _, tc := range []struct{ lang, reply string }{
		{"en", "The Polish verb is IŚĆ."},
		{"pl", "Odpowiedź to “Go”."},
		{"en", "Definition.\nExample."},
		{"en", strings.Repeat("a", 301)},
	} {
		cfg := provider(t, func(w http.ResponseWriter, _ *http.Request) { answer(t, w, tc.reply) })
		if got, err := Hint(t.Context(), cfg, card, tc.lang); err == nil || got != "" {
			t.Fatal("accepted unsuitable hint")
		}
	}
	if containsAnswer("A goal", "go") || !containsAnswer("To PICK   UP!", "pick up") {
		t.Fatal("word boundary mismatch")
	}
}
