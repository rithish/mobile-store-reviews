package play

import "testing"

func TestTitleFromBody(t *testing.T) {
	if got := titleFromBody(""); got != "" {
		t.Errorf("empty body = %q", got)
	}
	if got := titleFromBody("Single line review"); got != "Single line review" {
		t.Errorf("single line = %q", got)
	}
	if got := titleFromBody("First line\nSecond line"); got != "First line" {
		t.Errorf("multiline = %q", got)
	}
}
