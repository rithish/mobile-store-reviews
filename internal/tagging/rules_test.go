package tagging

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadRulesParsesAndValidates(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "rules.toml")
	content := `
[[rule]]
name = "payment_terms"
pattern = "(?i)payment|upi|refund failed"
theme = "payment"

[[rule]]
name = "crash_terms"
pattern = "(?i)crash|force close|anr"
type = "bug"
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	rules, err := LoadRules(path)
	if err != nil {
		t.Fatalf("LoadRules: %v", err)
	}
	if len(rules) != 2 {
		t.Fatalf("len = %d, want 2", len(rules))
	}
	if rules[0].Theme != "payment" {
		t.Errorf("rule0 theme = %q", rules[0].Theme)
	}
}

func TestLoadRulesMissingFileReturnsEmpty(t *testing.T) {
	rules, err := LoadRules(filepath.Join(t.TempDir(), "none.toml"))
	if err != nil {
		t.Fatalf("LoadRules: %v", err)
	}
	if len(rules) != 0 {
		t.Errorf("expected empty rules, got %d", len(rules))
	}
}

func TestLoadRulesRejectsInvalidLabel(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "rules.toml")
	content := `
[[rule]]
name = "bad"
pattern = "x"
type = "not_a_type"
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadRules(path); err == nil {
		t.Fatal("expected error for invalid type label")
	}
}
