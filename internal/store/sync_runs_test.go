package store

import (
	"context"
	"testing"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
)

func TestSyncRunLifecycle(t *testing.T) {
	st := openMigrated(t)
	defer st.Close()
	ctx := context.Background()

	id, err := st.BeginSyncRun(ctx, "google_play")
	if err != nil {
		t.Fatalf("BeginSyncRun: %v", err)
	}
	if id <= 0 {
		t.Fatalf("id = %d, want positive", id)
	}

	if err := st.FinishSyncRun(ctx, id, ingest.SyncRunResult{
		Status:        "success",
		FetchedCount:  10,
		UpsertedCount: 8,
	}); err != nil {
		t.Fatalf("FinishSyncRun: %v", err)
	}

	var status string
	var fetched, upserted int
	err = st.DB().QueryRow(
		"SELECT status, fetched_count, upserted_count FROM sync_runs WHERE id=?;", id,
	).Scan(&status, &fetched, &upserted)
	if err != nil {
		t.Fatal(err)
	}
	if status != "success" || fetched != 10 || upserted != 8 {
		t.Errorf("got status=%s fetched=%d upserted=%d", status, fetched, upserted)
	}
}

func TestLatestSyncRunReturnsNewestFinished(t *testing.T) {
	st := openTestDB(t)
	ctx := context.Background()

	// A finished run, then a newer one, then a still-running one that must be ignored.
	older, err := st.BeginSyncRun(ctx, "google_play")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.FinishSyncRun(ctx, older, ingest.SyncRunResult{Status: "success"}); err != nil {
		t.Fatal(err)
	}
	newer, err := st.BeginSyncRun(ctx, "app_store")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.FinishSyncRun(ctx, newer, ingest.SyncRunResult{Status: "success"}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.BeginSyncRun(ctx, "google_play"); err != nil {
		t.Fatal(err)
	}

	got, ok, err := st.LatestSyncRun(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if got.Source != "app_store" {
		t.Errorf("Source = %q, want app_store (the newest finished run)", got.Source)
	}
	if got.FinishedAt == "" {
		t.Error("FinishedAt is empty")
	}
}

func TestLatestSyncRunOnEmptyDatabase(t *testing.T) {
	st := openTestDB(t)

	_, ok, err := st.LatestSyncRun(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Error("ok = true, want false on a database with no sync runs")
	}
}
