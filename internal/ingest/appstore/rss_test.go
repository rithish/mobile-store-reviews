package appstore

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

func TestParseRSSFeed(t *testing.T) {
	path := filepath.Join("..", "..", "..", "testdata", "ingest", "appstore_rss_page1.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	reviews, err := parseRSSJSON(data)
	if err != nil {
		t.Fatalf("parseRSSJSON: %v", err)
	}
	if len(reviews) != 1 {
		t.Fatalf("len = %d, want 1", len(reviews))
	}
	r := reviews[0]
	if r.Store != ingest.StoreAppStore {
		t.Errorf("store = %q", r.Store)
	}
	if r.ReviewID != "1234567890" {
		t.Errorf("review_id = %q", r.ReviewID)
	}
	if r.Rating != 4 {
		t.Errorf("rating = %d", r.Rating)
	}
	if r.Author != "Test User" {
		t.Errorf("author = %q", r.Author)
	}
}

func TestRSSSourceFetchUsesHTTPClient(t *testing.T) {
	fixture, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "ingest", "appstore_rss_page1.json"))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	src := NewRSSSource(RSSConfig{
		AppID:      "999",
		Country:    "in",
		HTTPClient: srv.Client(),
		BaseURL:    srv.URL + "/",
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	reviews, err := src.Fetch(ctx, ingest.FetchOpts{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(reviews) != 1 {
		t.Fatalf("len = %d, want 1", len(reviews))
	}
}
