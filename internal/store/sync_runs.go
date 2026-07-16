package store

import (
	"context"
	"fmt"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
)

// BeginSyncRun inserts a running sync_runs row and returns its id.
func (s *Store) BeginSyncRun(ctx context.Context, source string) (int64, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO sync_runs (source, started_at, status) VALUES (?, ?, 'running');`,
		source, now,
	)
	if err != nil {
		return 0, fmt.Errorf("store: begin sync run: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("store: sync run id: %w", err)
	}
	return id, nil
}

// FinishSyncRun updates a sync_runs row with final counts and status.
func (s *Store) FinishSyncRun(ctx context.Context, id int64, result ingest.SyncRunResult) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.ExecContext(ctx, `
		UPDATE sync_runs SET
			finished_at=?,
			status=?,
			fetched_count=?,
			upserted_count=?,
			error_message=?
		WHERE id=?;
	`, now, result.Status, result.FetchedCount, result.UpsertedCount, result.ErrorMessage, id)
	if err != nil {
		return fmt.Errorf("store: finish sync run: %w", err)
	}
	return nil
}
