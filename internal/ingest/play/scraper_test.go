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

func TestParseBatchExecuteResponse(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "ingest", "play_scraper_response.txt"))
	if err != nil {
		t.Fatal(err)
	}
	reviews, _, err := parseBatchExecuteResponse(data)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(reviews) < 1 {
		t.Fatal("expected at least one review")
	}
	if reviews[0].Store != ingest.StoreGooglePlay {
		t.Errorf("store = %q", reviews[0].Store)
	}
	if reviews[0].ReviewID == "" {
		t.Error("review_id empty")
	}
	if reviews[0].Author == "" {
		t.Error("author empty")
	}
	if reviews[0].Body == "" {
		t.Error("body empty")
	}
	if reviews[0].Title == "" {
		t.Error("title empty")
	}
	if reviews[0].Rating < 1 || reviews[0].Rating > 5 {
		t.Errorf("rating = %d, want 1-5", reviews[0].Rating)
	}
}

func TestParseBatchExecuteResponseReturnsNextToken(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "ingest", "play_scraper_response.txt"))
	if err != nil {
		t.Fatal(err)
	}
	_, nextToken, err := parseBatchExecuteResponse(data)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if nextToken != "next_page_token_abc" {
		t.Errorf("nextToken = %q", nextToken)
	}
}

func TestScraperSourceFetchUsesHTTPClient(t *testing.T) {
	fixture, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "ingest", "play_scraper_response.txt"))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %q, want POST", r.Method)
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	src := NewScraperSource(ScraperConfig{
		PackageName: "com.example.app",
		HTTPClient:  srv.Client(),
		BaseURL:     srv.URL,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	reviews, err := src.Fetch(ctx, ingest.FetchOpts{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(reviews) != 2 {
		t.Fatalf("len = %d, want 2", len(reviews))
	}
	if reviews[0].ReviewID != "gp:test-review-001" {
		t.Errorf("review_id = %q", reviews[0].ReviewID)
	}
}

func TestScraperSourceFetchRespectsSince(t *testing.T) {
	fixture, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "ingest", "play_scraper_response.txt"))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	src := NewScraperSource(ScraperConfig{
		PackageName: "com.example.app",
		HTTPClient:  srv.Client(),
		BaseURL:     srv.URL,
	})
	since := time.Unix(1734000000, 0).UTC()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	reviews, err := src.Fetch(ctx, ingest.FetchOpts{Since: &since})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(reviews) != 1 {
		t.Fatalf("len = %d, want 1 (older review filtered by Since)", len(reviews))
	}
	if reviews[0].ReviewID != "gp:test-review-001" {
		t.Errorf("review_id = %q", reviews[0].ReviewID)
	}
}
