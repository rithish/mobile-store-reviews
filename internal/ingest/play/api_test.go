package play

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
)

func TestNewAPISourceRequiresCredentialsPath(t *testing.T) {
	_, err := NewAPISource(APIConfig{PackageName: "com.example.app"})
	if err == nil {
		t.Fatal("expected error when service account path empty")
	}
}

func TestParseAPIReviewsResponse(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "ingest", "play_api_reviews.json"))
	if err != nil {
		t.Fatal(err)
	}

	reviews, nextToken, err := parseAPIReviewsResponse(data)
	if err != nil {
		t.Fatalf("parseAPIReviewsResponse: %v", err)
	}
	if len(reviews) != 2 {
		t.Fatalf("len = %d, want 2", len(reviews))
	}
	if nextToken != "next_api_token" {
		t.Errorf("nextToken = %q", nextToken)
	}

	r := reviews[0]
	if r.Store != ingest.StoreGooglePlay {
		t.Errorf("store = %q", r.Store)
	}
	if r.ReviewID != "gp:api-review-001" {
		t.Errorf("review_id = %q", r.ReviewID)
	}
	if r.Author != "API User" {
		t.Errorf("author = %q", r.Author)
	}
	if r.Rating != 5 {
		t.Errorf("rating = %d", r.Rating)
	}
	if r.Body != "Great app from API" {
		t.Errorf("body = %q", r.Body)
	}
	if r.AppVersion != "9.0.0" {
		t.Errorf("app_version = %q", r.AppVersion)
	}
	wantTime := time.Unix(1735689600, 0).UTC()
	if !r.CreatedAt.Equal(wantTime) {
		t.Errorf("created_at = %v, want %v", r.CreatedAt, wantTime)
	}
}
