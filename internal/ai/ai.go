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
	text, err := complete(ctx, cfg, prompt, map[string]string{"English": card.Term, "Polish": card.Translation})
	if err != nil {
		return "", err
	}
	answer := card.Translation
	if language == "pl" {
		answer = card.Term
	}
	if utf8.RuneCountInString(text) > 300 || strings.ContainsAny(text, "\r\n") || containsAnswer(text, answer) {
		return "", errors.New("AI did not provide a short hint without the answer")
	}
	return text, nil
}

// Match whole words, so an answer like "go" does not reject "goal".
func containsAnswer(text, answer string) bool {
	normalize := func(s string) string {
		return strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r)
		}), " ")
	}
	phrase := normalize(answer)
	return phrase != "" && strings.Contains(" "+normalize(text)+" ", " "+phrase+" ")
}

// Summary identifies patterns among cards the learner struggled with.
func Summary(ctx context.Context, cfg config.AI, words []study.Mistake) (string, error) {
	const prompt = `Write a concise plain-text summary in English for the learner.
Each word has at least one Again (forgotten) or Hard (difficult) rating. Reviews counts all attempts including practice.
Group by part of speech and separately by industry, using general vocabulary for words without a clear industry.
Rank each group by combined Again and Hard counts. Describe only this selection of frequently missed cards.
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
	// Some compatible models wrap a valid array in a Markdown code block.
	if header, body, ok := strings.Cut(content, "\n"); ok {
		switch strings.ToLower(strings.TrimSpace(header)) {
		case "```json", "```":
			if inner, closed := strings.CutSuffix(body, "```"); closed {
				content = strings.TrimSpace(inner)
			}
		}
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
