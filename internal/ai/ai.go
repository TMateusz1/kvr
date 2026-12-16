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

// Hint provides a clue for the hidden side in the current study direction.
func Hint(ctx context.Context, cfg config.AI, deck study.Deck, card study.Card, reverse bool) (string, error) {
	shown, answer := card.Term, card.Translation
	if reverse {
		shown, answer = answer, shown
	}
	const prompt = `The learner sees "shown" and must recall "answer". Use the deck title and description to interpret the pair.
Give one indirect clue, such as a related fact, association or memory cue, that helps retrieve the hidden side.
Use the language of the shown side, or the deck's language for symbols and numbers.
Never reveal the answer, spell it out or include it in an example. Return one short plain-text sentence only.`
	text, err := complete(ctx, cfg, prompt, map[string]string{
		"title": deck.Title, "description": deck.Description, "shown": shown, "answer": answer,
	})
	if err != nil {
		return "", err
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
	if phrase == "" {
		// Symbol-only answers (for example, math operators) have no words.
		return strings.Contains(text, answer)
	}
	return strings.Contains(" "+normalize(text)+" ", " "+phrase+" ")
}

// Explain compares a learner's typed write-mode answer against the expected
// answer and explains the nuance, typo, or synonym difference.
func Explain(ctx context.Context, cfg config.AI, deck study.Deck, card study.Card, reverse bool, submitted string) (string, error) {
	if strings.TrimSpace(submitted) == "" {
		return "", errors.New("submitted answer is empty")
	}
	shown, expected := card.Term, card.Translation
	if reverse {
		shown, expected = expected, shown
	}
	const prompt = `The learner saw "shown" and submitted "submitted" instead of the expected "expected". Use the deck title and description to interpret the pair.
Explain clearly and concisely why the submitted answer differs from the expected one.
State whether it is a minor typo or accent issue, an acceptable synonym or nuance, or a different meaning, and briefly note the distinction so the learner remembers it next time.
Respond in the language of the deck description or title, or English if unclear. Use at most 80 words of plain text, without Markdown formatting.`
	data := map[string]string{
		"title": deck.Title, "description": deck.Description, "shown": shown, "expected": expected, "submitted": submitted,
	}
	if card.Notes != "" {
		data["notes"] = card.Notes
	}
	return complete(ctx, cfg, prompt, data)
}

// Summary identifies patterns among cards the learner struggled with.
func Summary(ctx context.Context, cfg config.AI, deck study.Deck, cards []study.Mistake) (string, error) {
	const prompt = `Give the learner a short plain-text study plan in the language of the deck description or title.
Use only these frequently missed cards. "term" is a key and "translation" its paired value, in any subject.
"again" counts forgotten answers, "hard" counts difficult recalls and "reviews" counts all attempts including practice.
Identify the most useful pairs to revisit, citing their counts and distinguishing forgetting from difficulty.
Use the subject to point out meaningful connections or contrasts if present. For a single card, focus on that pair.
Do not infer specific wrong answers, trends over time or performance on unseen cards. Give one concrete memory exercise. Use at most 100 words, without Markdown formatting.`
	return complete(ctx, cfg, prompt, map[string]any{
		"title": deck.Title, "description": deck.Description, "cards": cards,
	})
}

// Generate uses only the key and value from each model response. The deck,
// scheduling and IDs are assigned locally.
func Generate(ctx context.Context, cfg config.AI, deck study.Deck, topic string, count int) ([]study.Card, error) {
	prompt := fmt.Sprintf(`Generate exactly %d distinct key-value flashcards for this deck.
Infer the subject, languages and key-to-value relationship from the title and description. Use the optional focus to narrow the selection.
Follow the specified direction. If none is given, choose a consistent, useful relationship for the subject, such as country to capital,
element to symbol, event to year or acronym to expansion. Translate only for a language-learning deck.
Use the deck's language unless a different language is specified for a side.
Choose accurate, unambiguous pairs that work for recall in either direction. Keep each side to one name, number, symbol or short phrase
(up to 80 characters). No long definitions, explanations, parenthetical hints or lists.
Return only a JSON array of objects with two string fields: "term" for the key and "translation" for the value.
Keep these field names in English for every language. Quote numbers as strings.
Example of the required format for one card: [{"term":"Japan","translation":"Tokyo"}]
Your entire response must start with [ and end with ]. Output exactly %d objects. No Markdown or commentary.`, count, count)
	content, err := complete(ctx, cfg, prompt, map[string]string{
		"title": deck.Title, "description": deck.Description, "focus": topic,
	})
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
		if !validSide(term) || !validSide(translation) || seen[key] {
			return nil, errors.New("AI returned invalid cards or duplicate keys")
		}
		seen[key] = true
		cards = append(cards, study.Card{DeckID: deck.ID, Term: term, Translation: translation})
	}
	return cards, nil
}

func validSide(s string) bool {
	return s != "" && utf8.RuneCountInString(s) <= 80 && !strings.ContainsAny(s, "\u2028\u2029") && strings.IndexFunc(s, unicode.IsControl) == -1
}
