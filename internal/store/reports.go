package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/report"
)

// InsertReport persists a generated report.
func (s *Store) InsertReport(ctx context.Context, r report.Report) (int64, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	if r.CreatedAt == "" {
		r.CreatedAt = now
	}
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO reports (period_start, period_end, title, html_body, csv_body, created_at)
		VALUES (?, ?, ?, ?, ?, ?);
	`, r.PeriodStart, r.PeriodEnd, r.Title, r.HTMLBody, r.CSVBody, r.CreatedAt)
	if err != nil {
		return 0, fmt.Errorf("store: insert report: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

// ListReports returns report summaries newest first.
func (s *Store) ListReports(ctx context.Context, limit int) ([]report.ReportSummary, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, period_start, period_end, title, created_at
		FROM reports ORDER BY created_at DESC LIMIT ?;
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("store: list reports: %w", err)
	}
	defer rows.Close()

	out := []report.ReportSummary{}
	for rows.Next() {
		var r report.ReportSummary
		if err := rows.Scan(&r.ID, &r.PeriodStart, &r.PeriodEnd, &r.Title, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// GetReport returns one report by id.
func (s *Store) GetReport(ctx context.Context, id int64) (report.Report, bool, error) {
	var r report.Report
	err := s.db.QueryRowContext(ctx, `
		SELECT id, period_start, period_end, title, html_body, csv_body, created_at
		FROM reports WHERE id=?;
	`, id).Scan(&r.ID, &r.PeriodStart, &r.PeriodEnd, &r.Title, &r.HTMLBody, &r.CSVBody, &r.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return r, false, nil
		}
		return r, false, fmt.Errorf("store: get report: %w", err)
	}
	return r, true, nil
}
