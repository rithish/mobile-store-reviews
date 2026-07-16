package tagging

import "regexp"

// RulesEngine applies compiled rules to review text.
type RulesEngine struct {
	rules []Rule
}

// NewRulesEngine compiles any rules whose regex isn't already compiled.
func NewRulesEngine(rules []Rule) (*RulesEngine, error) {
	compiled := make([]Rule, len(rules))
	for i, r := range rules {
		if r.re == nil {
			re, err := regexp.Compile(r.Pattern)
			if err != nil {
				return nil, err
			}
			r.re = re
		}
		compiled[i] = r
	}
	return &RulesEngine{rules: compiled}, nil
}

// Classify returns a Classification. Type is single-value (first matching type
// rule wins); themes accumulate across all matching rules. Resolved is true
// when at least one type rule matched.
func (e *RulesEngine) Classify(text string) Classification {
	c := Classification{Type: DefaultType}
	seenTheme := map[string]bool{}
	typeMatched := false

	for _, r := range e.rules {
		if !r.re.MatchString(text) {
			continue
		}
		if r.Type != "" && !typeMatched {
			c.Type = r.Type
			typeMatched = true
		}
		if r.Theme != "" && !seenTheme[r.Theme] {
			seenTheme[r.Theme] = true
			c.Themes = append(c.Themes, r.Theme)
		}
	}
	c.Resolved = typeMatched
	if typeMatched {
		c.Confidence = 1
	}
	return c
}
