package appstore

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
)

func TestParseWebPageReviews(t *testing.T) {
	html, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "ingest", "appstore_web_page.html"))
	if err != nil {
		t.Fatal(err)
	}

	reviews, err := parseWebPageReviews(string(html), "in")
	if err != nil {
		t.Fatalf("parseWebPageReviews: %v", err)
	}
	if len(reviews) != 1 {
		t.Fatalf("len = %d, want 1", len(reviews))
	}
	r := reviews[0]
	if r.ReviewID != "1234567890" || r.Title != "Great app" || r.Body != "Love booking buses" {
		t.Errorf("unexpected review: %+v", r)
	}
	if r.Store != ingest.StoreAppStore || r.Rating != 4 || r.Author != "Test User" {
		t.Errorf("unexpected fields: %+v", r)
	}
}

func TestWebSourceFetchUsesHTTPClient(t *testing.T) {
	fixture, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "ingest", "appstore_web_page.html"))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	src := NewWebSource(WebConfig{
		AppID:      "733712604",
		Slug:       "redbus-bus-train-booking-app",
		Country:    "in",
		HTTPClient: srv.Client(),
		BaseURL:    srv.URL,
	})
	reviews, err := src.Fetch(context.Background(), ingest.FetchOpts{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(reviews) != 1 {
		t.Fatalf("len = %d, want 1", len(reviews))
	}
}
