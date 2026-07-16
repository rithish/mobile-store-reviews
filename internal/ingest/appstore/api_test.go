package appstore

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
)

func TestNewAPISourceRequiresCredentials(t *testing.T) {
	_, err := NewAPISource(APIConfig{AppStoreID: "123"})
	if err == nil {
		t.Fatal("expected error when credentials missing")
	}
}

func TestParseAPIReviewsResponse(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "ingest", "appstore_api_reviews.json"))
	if err != nil {
		t.Fatal(err)
	}

	reviews, nextURL, err := parseAPIReviewsResponse(data)
	if err != nil {
		t.Fatalf("parseAPIReviewsResponse: %v", err)
	}
	if len(reviews) != 2 {
		t.Fatalf("len = %d, want 2", len(reviews))
	}
	if nextURL == "" {
		t.Error("expected next link")
	}

	r := reviews[0]
	if r.Store != ingest.StoreAppStore {
		t.Errorf("store = %q", r.Store)
	}
	if r.ReviewID != "9876543210" {
		t.Errorf("review_id = %q", r.ReviewID)
	}
	if r.Rating != 5 {
		t.Errorf("rating = %d", r.Rating)
	}
	if r.Title != "Excellent" {
		t.Errorf("title = %q", r.Title)
	}
	if r.Author != "API Reviewer" {
		t.Errorf("author = %q", r.Author)
	}
	if r.Country != "USA" {
		t.Errorf("country = %q", r.Country)
	}
	wantTime := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	if !r.CreatedAt.Equal(wantTime) {
		t.Errorf("created_at = %v, want %v", r.CreatedAt, wantTime)
	}
}
