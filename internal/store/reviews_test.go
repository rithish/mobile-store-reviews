package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
)

func TestUpsertReviewsInsertsAndUpdates(t *testing.T) {
	st := openMigrated(t)
	defer st.Close()
	ctx := context.Background()

	created := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	reviews := []ingest.Review{{
		Store: ingest.StoreGooglePlay, ReviewID: "r1", Author: "alice",
		Rating: 4, Title: "Good", Body: "Works fine", AppVersion: "10.1",
		Country: "IN", CreatedAt: created,
	}}

	n, err := st.UpsertReviews(ctx, reviews)
	if err != nil {
		t.Fatalf("UpsertReviews: %v", err)
	}
	if n != 1 {
		t.Fatalf("upserted = %d, want 1", n)
	}

	// Update same review_id with edited body
	reviews[0].Body = "Works fine after update"
	n, err = st.UpsertReviews(ctx, reviews)
	if err != nil {
		t.Fatalf("second UpsertReviews: %v", err)
	}
	if n != 1 {
		t.Fatalf("second upserted = %d, want 1", n)
	}

	var count int
	if err := st.DB().QueryRow("SELECT COUNT(*) FROM reviews;").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("row count = %d, want 1 (no duplicate)", count)
	}

	var body string
	if err := st.DB().QueryRow(
		"SELECT body FROM reviews WHERE store=? AND review_id=?;",
		string(ingest.StoreGooglePlay), "r1",
	).Scan(&body); err != nil {
		t.Fatal(err)
	}
	if body != "Works fine after update" {
		t.Errorf("body = %q, want updated text", body)
	}
}

func TestLatestReviewTime(t *testing.T) {
	st := openMigrated(t)
	defer st.Close()
	ctx := context.Background()

	older := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	_, err := st.UpsertReviews(ctx, []ingest.Review{
		{Store: ingest.StoreAppStore, ReviewID: "a", Rating: 5, CreatedAt: older},
		{Store: ingest.StoreAppStore, ReviewID: "b", Rating: 3, CreatedAt: newer},
	})
	if err != nil {
		t.Fatal(err)
	}

	latest, ok, err := st.LatestReviewTime(ctx, ingest.StoreAppStore)
	if err != nil {
		t.Fatalf("LatestReviewTime: %v", err)
	}
	if !ok {
		t.Fatal("expected ok=true")
	}
	if !latest.Equal(newer) {
		t.Errorf("latest = %v, want %v", latest, newer)
	}
}

func openMigrated(t *testing.T) *Store {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := st.Migrate(context.Background()); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	return st
}
