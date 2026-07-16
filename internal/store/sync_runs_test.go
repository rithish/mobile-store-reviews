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
