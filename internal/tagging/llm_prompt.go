package tagging

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// Classifier turns review text into a Classification using an LLM.
type Classifier interface {
	Classify(ctx context.Context, text string) (Classification, error)
	Model() string
}

func buildPrompt(text string) string {
	return fmt.Sprintf(
		"Classify this app review.\n"+
			"Reply with ONLY a JSON object. The first character must be '{'. No prose, no markdown.\n"+
			"Schema: {\"type\":<one of %s>,\"themes\":[subset of %s],\"confidence\":0..1}\n"+
			"Review:\n%s",
		strings.Join(AllTypes(), "|"),
		strings.Join(AllThemes(), ","),
		text,
	)
}

type llmContent struct {
	Type       string   `json:"type"`
	Themes     []string `json:"themes"`
	Confidence float64  `json:"confidence"`
}

// parseLLMContent parses the model's JSON content and constrains it to the
// known label set (invalid labels are dropped; invalid type → default).
func parseLLMContent(content string) (Classification, error) {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)
	if content == "" {
		return Classification{}, fmt.Errorf("tagging: parse llm content: empty response")
	}

	obj, ok := extractJSONObject(content)
	if !ok {
		preview := content
		if len(preview) > 120 {
			preview = preview[:120] + "..."
		}
		return Classification{}, fmt.Errorf("tagging: parse llm content: no JSON object found (got %q)", preview)
	}
	obj = repairTruncatedJSON(obj)

	var raw llmContent
	dec := json.NewDecoder(strings.NewReader(obj))
	if err := dec.Decode(&raw); err != nil {
		preview := obj
		if len(preview) > 120 {
			preview = preview[:120] + "..."
		}
		return Classification{}, fmt.Errorf("tagging: parse llm content: %w (got %q)", err, preview)
	}

	c := Classification{Type: DefaultType, Confidence: raw.Confidence}
	if ValidType(raw.Type) {
		c.Type = raw.Type
		c.Resolved = true
	}
	for _, th := range raw.Themes {
		if ValidTheme(th) {
			c.Themes = append(c.Themes, th)
		}
	}
	return c, nil
}

// extractJSONObject returns the first top-level {...} span in s.
func extractJSONObject(s string) (string, bool) {
	start := strings.Index(s, "{")
	if start < 0 {
		return "", false
	}
	brace := 0
	inString := false
	escape := false
	for i := start; i < len(s); i++ {
		c := s[i]
		if escape {
			escape = false
			continue
		}
		if c == '\\' && inString {
			escape = true
			continue
		}
		if c == '"' {
			inString = !inString
			continue
		}
		if inString {
			continue
		}
		switch c {
		case '{':
			brace++
		case '}':
			brace--
			if brace == 0 {
				return s[start : i+1], true
			}
		}
	}
	// Unclosed object — return from '{' so repairTruncatedJSON can finish it.
	return s[start:], true
}

// repairTruncatedJSON closes unbalanced braces/brackets that Gemini sometimes
// drops at the end of an otherwise complete classification object.
func repairTruncatedJSON(s string) string {
	var brace, bracket int
	inString := false
	escape := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if escape {
			escape = false
			continue
		}
		if c == '\\' && inString {
			escape = true
			continue
		}
		if c == '"' {
			inString = !inString
			continue
		}
		if inString {
			continue
		}
		switch c {
		case '{':
			brace++
		case '}':
			brace--
		case '[':
			bracket++
		case ']':
			bracket--
		}
	}
	if brace < 0 || bracket < 0 {
		return s
	}
	var b strings.Builder
	b.WriteString(s)
	for bracket > 0 {
		b.WriteByte(']')
		bracket--
	}
	for brace > 0 {
		b.WriteByte('}')
		brace--
	}
	return b.String()
}
