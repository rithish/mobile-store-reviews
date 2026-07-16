package tagging

import "testing"

func TestValidTypeLabel(t *testing.T) {
	if !ValidType("bug") {
		t.Error("bug should be valid")
	}
	if ValidType("nonsense") {
		t.Error("nonsense should be invalid")
	}
}

func TestValidThemeLabel(t *testing.T) {
	if !ValidTheme("payment") {
		t.Error("payment should be valid")
	}
	if ValidTheme("nonsense") {
		t.Error("nonsense should be invalid")
	}
}

func TestDefaultTypeIsOther(t *testing.T) {
	if DefaultType != "other" {
		t.Errorf("DefaultType = %q, want other", DefaultType)
	}
}
