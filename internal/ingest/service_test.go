package ingest_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
	"git.redbus.com/platforms/mobile-store-reviews/internal/store"
)

type stubSource struct {
	name    string
	reviews []ingest.Review
	err     error
}

func (s *stubSource) Name() string { return s.name }

func (s *stubSource) Fetch(_ context.Context, _ ingest.FetchOpts) ([]ingest.Review, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.reviews, nil
}

type capturingSource struct {
	name string
	last ingest.FetchOpts
}

func (s *capturingSource) Name() string { return s.name }

func (s *capturingSource) Fetch(_ context.Context, opts ingest.FetchOpts) ([]ingest.Review, error) {
	s.last = opts
	return nil, nil
}

func openTestStore(t *testing.T) *store.Store {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	st, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := st.Migrate(context.Background()); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	return st
}

func TestServiceSyncUpsertsAndLogsRun(t *testing.T) {
	st := openTestStore(t)
	defer st.Close()

	src := &stubSource{
		name: "google_play",
		reviews: []ingest.Review{{
			Store: ingest.StoreGooglePlay, ReviewID: "x1", Rating: 5,
			CreatedAt: time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC),
		}},
	}
	svc := ingest.NewService(st, []ingest.ReviewSource{src}, 0, 12)

	result, err := svc.Sync(context.Background(), ingest.SyncOptions{})
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if result.Upserted != 1 {
		t.Errorf("upserted = %d, want 1", result.Upserted)
	}

	var count int
	st.DB().QueryRow("SELECT COUNT(*) FROM sync_runs WHERE source='google_play' AND status='success';").Scan(&count)
	if count != 1 {
		t.Errorf("sync_runs count = %d, want 1", count)
	}
}

func TestServiceBackfillUnlimitedHasNoSinceCutoff(t *testing.T) {
	st := openTestStore(t)
	defer st.Close()

	src := &capturingSource{name: "app_store"}
	svc := ingest.NewService(st, []ingest.ReviewSource{src}, 0, 0) // backfillMonths=0 => unlimited

	if _, err := svc.Backfill(context.Background()); err != nil {
		t.Fatalf("Backfill: %v", err)
	}
	if !src.last.Backfill {
		t.Error("expected Backfill=true in fetch opts")
	}
	if src.last.Since != nil {
		t.Errorf("expected nil Since for unlimited backfill, got %v", *src.last.Since)
	}
}

func TestServiceBackfillBoundedSetsSince(t *testing.T) {
	st := openTestStore(t)
	defer st.Close()

	src := &capturingSource{name: "app_store"}
	svc := ingest.NewService(st, []ingest.ReviewSource{src}, 0, 12) // 12-month window

	if _, err := svc.Backfill(context.Background()); err != nil {
		t.Fatalf("Backfill: %v", err)
	}
	if src.last.Since == nil {
		t.Fatal("expected non-nil Since for bounded backfill")
	}
	if time.Since(*src.last.Since) < 300*24*time.Hour {
		t.Errorf("Since = %v, expected ~12 months ago", *src.last.Since)
	}
}
