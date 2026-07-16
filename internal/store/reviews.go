package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
)

// UpsertReviews inserts or updates reviews by (store, review_id).
// Returns the number of rows written.
func (s *Store) UpsertReviews(ctx context.Context, reviews []ingest.Review) (int, error) {
	if len(reviews) == 0 {
		return 0, nil
	}
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("store: begin upsert tx: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO reviews (
			store, review_id, author, rating, title, body, app_version, country, created_at, fetched_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(store, review_id) DO UPDATE SET
			author=excluded.author,
			rating=excluded.rating,
			title=excluded.title,
			body=excluded.body,
			app_version=excluded.app_version,
			country=excluded.country,
			created_at=excluded.created_at,
			fetched_at=excluded.fetched_at;
	`)
	if err != nil {
		return 0, fmt.Errorf("store: prepare upsert: %w", err)
	}
	defer stmt.Close()

	written := 0
	for _, r := range reviews {
		_, err := stmt.ExecContext(ctx,
			string(r.Store), r.ReviewID, r.Author, r.Rating, r.Title, r.Body,
			r.AppVersion, r.Country, r.CreatedAt.UTC().Format(time.RFC3339), now,
		)
		if err != nil {
			return written, fmt.Errorf("store: upsert %s: %w", r.UniqueKey(), err)
		}
		written++
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("store: commit upsert: %w", err)
	}
	return written, nil
}

// LatestReviewTime returns the newest created_at for a store, if any reviews exist.
func (s *Store) LatestReviewTime(ctx context.Context, store ingest.StoreName) (time.Time, bool, error) {
	var raw string
	err := s.db.QueryRowContext(ctx,
		"SELECT created_at FROM reviews WHERE store=? ORDER BY created_at DESC LIMIT 1;",
		string(store),
	).Scan(&raw)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return time.Time{}, false, nil
		}
		return time.Time{}, false, fmt.Errorf("store: latest review time: %w", err)
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, false, fmt.Errorf("store: parse created_at %q: %w", raw, err)
	}
	return t, true, nil
}
