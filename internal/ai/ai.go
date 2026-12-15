// Package ai implements on-demand study aids using an OpenAI-compatible provider.
package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"kvr/internal/config"
	"kvr/internal/study"
)

// Hint describes the visible side of the card. The pair disambiguates its sense.
func Hint(ctx context.Context, cfg config.AI, card study.Card, language string) (string, error) {
	var side string
	switch language {
	case "en":
		side = "English"
	case "pl":
		side = "Polish"
	default:
		return "", errors.New("unknown hint language")
	}
	prompt := fmt.Sprintf(`Describe the %s word in %s. Use the other side only to identify the intended meaning.
Return only one brief, plain-text definition. Never include either word, its translation, labels or examples.`, side, side)
	return complete(ctx, cfg, prompt, map[string]string{"English": card.Term, "Polish": card.Translation})
}

// Summary identifies patterns among cards the learner struggled with.
func Summary(ctx context.Context, cfg config.AI, words []study.Mistake) (string, error) {
	const prompt = `Write a concise plain-text summary in English for the learner.
Each word has at least one Again (forgotten) or Hard (difficult) rating. Reviews counts all attempts including practice.
Identify the parts of speech and topics or industries with the most difficulties by combined Again and Hard counts.
Distinguish forgetting from difficulty. Give supporting counts, examples and one specific study tip.
Use only these data and avoid generalizing to unseen words.`
	return complete(ctx, cfg, prompt, words)
}

// Generate accepts only complete batches of distinct English terms. Scheduling
// and IDs are assigned locally, regardless of what the provider returns.
func Generate(ctx context.Context, cfg config.AI, topic string, count int) ([]study.Card, error) {
	prompt := fmt.Sprintf(`Generate exactly %d distinct English vocabulary terms for the supplied topic or industry.
Give one natural Polish translation per term. Return only a JSON array of objects with string fields
"term" (English) and "translation" (Polish). No Markdown or commentary.`, count)
	content, err := complete(ctx, cfg, prompt, map[string]string{"topic": topic})
	if err != nil {
		return nil, err
	}
	var pairs []struct{ Term, Translation string }
	if json.Unmarshal([]byte(content), &pairs) != nil || len(pairs) != count {
		return nil, fmt.Errorf("AI did not return the requested %d cards", count)
	}
	seen := make(map[string]bool)
	cards := make([]study.Card, 0, count)
	for _, pair := range pairs {
		term := strings.TrimSpace(pair.Term)
		translation := strings.TrimSpace(pair.Translation)
		key := strings.ToLower(term)
		if !validWord(term) || !validWord(translation) || seen[key] {
			return nil, errors.New("AI returned invalid or duplicate words")
		}
		seen[key] = true
		cards = append(cards, study.Card{Term: term, Translation: translation})
	}
	return cards, nil
}

func validWord(s string) bool {
	return s != "" && utf8.RuneCountInString(s) <= 200 && strings.IndexFunc(s, unicode.IsControl) == -1
}
