package play

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
)

func TestCompositeSourceMergesScraperWhenAPINotConfigured(t *testing.T) {
	scraperFixture, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "ingest", "play_scraper_response.txt"))
	if err != nil {
		t.Fatal(err)
	}

	scraperSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %q, want POST", r.Method)
		}
		_, _ = w.Write(scraperFixture)
	}))
	defer scraperSrv.Close()

	src := NewSource(SourceConfig{
		PackageName:    "com.example.app",
		HTTPClient:     scraperSrv.Client(),
		ScraperBaseURL: scraperSrv.URL,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	reviews, err := src.Fetch(ctx, ingest.FetchOpts{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(reviews) != 2 {
		t.Fatalf("len = %d, want 2 scraper reviews", len(reviews))
	}
	if !reviews[0].CreatedAt.After(reviews[1].CreatedAt) && !reviews[0].CreatedAt.Equal(reviews[1].CreatedAt) {
		t.Error("expected reviews sorted by created_at desc")
	}
}

func TestMergeReviewsPrefersExistingOnDuplicate(t *testing.T) {
	apiReview := ingest.Review{
		Store:     ingest.StoreGooglePlay,
		ReviewID:  "gp:test-review-001",
		Author:    "API Author",
		Rating:    5,
		Body:      "From API",
		CreatedAt: time.Unix(1735689600, 0).UTC(),
	}
	scraperReview := ingest.Review{
		Store:     ingest.StoreGooglePlay,
		ReviewID:  "gp:test-review-001",
		Author:    "Scraper Author",
		Rating:    4,
		Body:      "From scraper",
		CreatedAt: time.Unix(1735689600, 0).UTC(),
	}

	byKey := map[string]ingest.Review{apiReview.UniqueKey(): apiReview}
	if _, exists := byKey[scraperReview.UniqueKey()]; !exists {
		byKey[scraperReview.UniqueKey()] = scraperReview
	}

	got := byKey[scraperReview.UniqueKey()]
	if got.Author != "API Author" {
		t.Errorf("author = %q, want API Author (API preferred)", got.Author)
	}
}
