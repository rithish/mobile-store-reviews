package store

import (
	"context"
	"database/sql"
	"errors"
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

// SyncRunStatus is the freshness summary the dashboard shows.
type SyncRunStatus struct {
	Source     string `json:"source"`
	FinishedAt string `json:"finished_at"`
	Status     string `json:"status"`
}

// LatestSyncRun returns the most recently finished sync run.
// ok is false when no run has finished yet.
func (s *Store) LatestSyncRun(ctx context.Context) (SyncRunStatus, bool, error) {
	var out SyncRunStatus
	err := s.db.QueryRowContext(ctx, `
		SELECT source, COALESCE(finished_at, ''), status
		FROM sync_runs
		WHERE finished_at IS NOT NULL
		ORDER BY finished_at DESC, id DESC
		LIMIT 1;
	`).Scan(&out.Source, &out.FinishedAt, &out.Status)
	// finished_at has only second granularity (time.RFC3339, see BeginSyncRun/
	// FinishSyncRun above), so two runs finishing within the same second tie on
	// it. id is a monotonic INTEGER PRIMARY KEY AUTOINCREMENT, so ordering by it
	// second breaks that tie correctly in favor of the most recent row.
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return out, false, nil
		}
		return out, false, fmt.Errorf("store: latest sync run: %w", err)
	}
	return out, true, nil
}
