package report

import (
	"strings"
	"testing"
)

func TestRenderHTMLIncludesTitleAndThemes(t *testing.T) {
	html := renderHTML(Digest{
		Title: "Test digest", PeriodStart: "2026-06-01", PeriodEnd: "2026-06-07",
		PeriodReviews: 100, PriorReviews: 80, AvgRating: 4.1, PriorAvgRating: 4.0,
		TopThemes: []ThemeStat{{Label: "payment", Count: 12, Prior: 8, Change: 50}},
	})
	if html == "" {
		t.Fatal("empty html")
	}
	for _, want := range []string{"Test digest", "payment", "Top themes"} {
		if !strings.Contains(html, want) {
			t.Errorf("html missing %q", want)
		}
	}
}

func TestRenderCSV(t *testing.T) {
	csv := renderCSV(Digest{
		TopThemes: []ThemeStat{{Label: "payment", Count: 5, Prior: 2, Change: 150}},
		StoreSplit: []StoreStat{{Store: "google_play", Count: 10, AvgRating: 4.5}},
	})
	if !strings.Contains(csv, "top_theme,payment,5,2,150.0") {
		t.Errorf("csv = %q", csv)
	}
}
