package store

import (
	"context"
	"fmt"
	"strings"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/analytics"
	"git.redbus.com/platforms/mobile-store-reviews/internal/notify"
)

// ListTrendsPendingAlert returns active trends that have not been alerted yet.
func (s *Store) ListTrendsPendingAlert(ctx context.Context) ([]analytics.Trend, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, dimension, label, window_days, baseline_days,
		       baseline_value, current_value, pct_change, z_score, severity,
		       status, first_detected_at, last_seen_at, COALESCE(resolved_at, '')
		FROM trends
		WHERE status='active' AND alerted_at IS NULL
		ORDER BY last_seen_at DESC;
	`)
	if err != nil {
		return nil, fmt.Errorf("store: query pending alerts: %w", err)
	}
	defer rows.Close()
	return scanTrends(rows)
}

// MarkTrendAlerted records that a notification was sent for a trend.
func (s *Store) MarkTrendAlerted(ctx context.Context, trendID int64, at string) error {
	if at == "" {
		at = time.Now().UTC().Format(time.RFC3339)
	}
	_, err := s.db.ExecContext(ctx,
		"UPDATE trends SET alerted_at=? WHERE id=?;", at, trendID,
	)
	if err != nil {
		return fmt.Errorf("store: mark trend alerted: %w", err)
	}
	return nil
}

// ExampleReviewsForTrend returns recent reviews matching the trend label.
func (s *Store) ExampleReviewsForTrend(ctx context.Context, trend analytics.Trend, limit int) ([]notify.ReviewSnippet, error) {
	if limit <= 0 {
		limit = 3
	}
	dim := trend.Dimension
	if dim != analytics.DimensionType && dim != analytics.DimensionTheme {
		return []notify.ReviewSnippet{}, nil
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT r.rating, r.title, r.body
		FROM reviews r
		JOIN review_tags t ON t.review_id = r.id
		WHERE t.dimension = ? AND t.label = ?
		  AND r.created_at >= datetime('now', ?)
		ORDER BY r.created_at DESC
		LIMIT ?;
	`, dim, trend.Label, fmt.Sprintf("-%d days", trend.WindowDays), limit)
	if err != nil {
		return nil, fmt.Errorf("store: example reviews: %w", err)
	}
	defer rows.Close()

	out := []notify.ReviewSnippet{}
	for rows.Next() {
		var sn notify.ReviewSnippet
		if err := rows.Scan(&sn.Rating, &sn.Title, &sn.Body); err != nil {
			return nil, fmt.Errorf("store: scan example review: %w", err)
		}
		out = append(out, sn)
	}
	return out, rows.Err()
}

func scanTrends(rows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
}) ([]analytics.Trend, error) {
	out := []analytics.Trend{}
	for rows.Next() {
		var t analytics.Trend
		if err := rows.Scan(
			&t.ID, &t.Dimension, &t.Label, &t.WindowDays, &t.BaselineDays,
			&t.BaselineValue, &t.CurrentValue, &t.PctChange, &t.ZScore, &t.Severity,
			&t.Status, &t.FirstDetectedAt, &t.LastSeenAt, &t.ResolvedAt,
		); err != nil {
			return nil, fmt.Errorf("store: scan trend: %w", err)
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// truncateBody trims review text for alert payloads.
func truncateBody(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
