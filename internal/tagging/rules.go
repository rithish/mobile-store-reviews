package tagging

import (
	"errors"
	"fmt"
	"io/fs"
	"regexp"

	"github.com/BurntSushi/toml"
)

// Rule maps a regex over review text to a type and/or theme.
type Rule struct {
	Name    string `toml:"name"`
	Pattern string `toml:"pattern"`
	Type    string `toml:"type"`
	Theme   string `toml:"theme"`

	re *regexp.Regexp
}

type rulesFile struct {
	Rules []Rule `toml:"rule"`
}

// LoadRules reads and compiles rules. A missing file yields zero rules (no error).
func LoadRules(path string) ([]Rule, error) {
	var rf rulesFile
	if _, err := toml.DecodeFile(path, &rf); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("tagging: decode rules %s: %w", path, err)
	}

	for i := range rf.Rules {
		r := &rf.Rules[i]
		if r.Name == "" || r.Pattern == "" {
			return nil, fmt.Errorf("tagging: rule %d missing name or pattern", i)
		}
		if r.Type != "" && !ValidType(r.Type) {
			return nil, fmt.Errorf("tagging: rule %q invalid type %q", r.Name, r.Type)
		}
		if r.Theme != "" && !ValidTheme(r.Theme) {
			return nil, fmt.Errorf("tagging: rule %q invalid theme %q", r.Name, r.Theme)
		}
		if r.Type == "" && r.Theme == "" {
			return nil, fmt.Errorf("tagging: rule %q must set type or theme", r.Name)
		}
		re, err := regexp.Compile(r.Pattern)
		if err != nil {
			return nil, fmt.Errorf("tagging: rule %q bad pattern: %w", r.Name, err)
		}
		r.re = re
	}
	return rf.Rules, nil
}
