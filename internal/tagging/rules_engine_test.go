package tagging

import "testing"

func mustRules(t *testing.T) []Rule {
	t.Helper()
	rules := []Rule{
		{Name: "pay", Pattern: "(?i)payment|upi", Theme: "payment"},
		{Name: "crash", Pattern: "(?i)crash|anr", Type: "bug"},
		{Name: "feat", Pattern: "(?i)please add", Type: "feature"},
	}
	eng, err := NewRulesEngine(rules)
	if err != nil {
		t.Fatalf("NewRulesEngine: %v", err)
	}
	_ = eng
	return rules
}

func TestRulesEngineClassifiesTypeAndTheme(t *testing.T) {
	eng, err := NewRulesEngine([]Rule{
		{Name: "pay", Pattern: "(?i)payment|upi", Theme: "payment"},
		{Name: "crash", Pattern: "(?i)crash|anr", Type: "bug"},
	})
	if err != nil {
		t.Fatal(err)
	}
	c := eng.Classify("UPI payment failed and the app crash on retry")
	if c.Type != "bug" {
		t.Errorf("type = %q, want bug", c.Type)
	}
	if len(c.Themes) != 1 || c.Themes[0] != "payment" {
		t.Errorf("themes = %v, want [payment]", c.Themes)
	}
	if !c.Resolved {
		t.Error("expected Resolved=true when a type rule matched")
	}
}

func TestRulesEngineNoMatchIsUnresolved(t *testing.T) {
	eng, err := NewRulesEngine([]Rule{
		{Name: "pay", Pattern: "(?i)payment", Theme: "payment"},
	})
	if err != nil {
		t.Fatal(err)
	}
	c := eng.Classify("great app, love it")
	if c.Resolved {
		t.Error("expected Resolved=false with no type match")
	}
	if c.Type != DefaultType {
		t.Errorf("type = %q, want default other", c.Type)
	}
}
