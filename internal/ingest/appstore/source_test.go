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

func TestCompositeSourceUsesWebWhenAPINotConfigured(t *testing.T) {
	fixture, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "ingest", "appstore_web_page.html"))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	src := NewSource(SourceConfig{
		AppStoreID:   "999",
		AppStoreSlug: "test-app",
		Country:      "in",
		HTTPClient:   srv.Client(),
		WebBaseURL:   srv.URL,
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
	if reviews[0].ReviewID != "1234567890" {
		t.Errorf("review_id = %q", reviews[0].ReviewID)
	}
}
