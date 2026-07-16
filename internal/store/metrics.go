package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/analytics"
)

// RebuildMetricsDaily recomputes metrics_daily from reviews and review_tags.
func (s *Store) RebuildMetricsDaily(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin metrics tx: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, "DELETE FROM metrics_daily;"); err != nil {
		return fmt.Errorf("store: clear metrics_daily: %w", err)
	}

	stmts := []string{
		// Daily totals (denominator for rate-based spikes).
		`INSERT INTO metrics_daily (day, dimension, label, review_count, avg_rating)
		 SELECT date(created_at), 'total', '', COUNT(*), AVG(rating)
		 FROM reviews GROUP BY date(created_at);`,

		// Store, rating, app_version, country slices.
		`INSERT INTO metrics_daily (day, dimension, label, review_count, avg_rating)
		 SELECT date(created_at), 'store', store, COUNT(*), AVG(rating)
		 FROM reviews GROUP BY date(created_at), store;`,

		`INSERT INTO metrics_daily (day, dimension, label, review_count, avg_rating)
		 SELECT date(created_at), 'rating', CAST(rating AS TEXT), COUNT(*), AVG(rating)
		 FROM reviews GROUP BY date(created_at), rating;`,

		`INSERT INTO metrics_daily (day, dimension, label, review_count, avg_rating)
		 SELECT date(created_at), 'app_version', app_version, COUNT(*), AVG(rating)
		 FROM reviews WHERE app_version != ''
		 GROUP BY date(created_at), app_version;`,

		`INSERT INTO metrics_daily (day, dimension, label, review_count, avg_rating)
		 SELECT date(created_at), 'country', country, COUNT(*), AVG(rating)
		 FROM reviews WHERE country != ''
		 GROUP BY date(created_at), country;`,

		// Effective type tag per review (human > llm > rule).
		`INSERT INTO metrics_daily (day, dimension, label, review_count, avg_rating)
		 SELECT date(r.created_at), 'type', t.label, COUNT(*), AVG(r.rating)
		 FROM reviews r
		 JOIN (
		   SELECT review_id, label,
		     ROW_NUMBER() OVER (
		       PARTITION BY review_id
		       ORDER BY CASE source WHEN 'human' THEN 0 WHEN 'llm' THEN 1 ELSE 2 END
		     ) AS rn
		   FROM review_tags WHERE dimension = 'type'
		 ) t ON t.review_id = r.id AND t.rn = 1
		 GROUP BY date(r.created_at), t.label;`,

		// Theme tags (all effective themes; human wins per label via DISTINCT).
		`INSERT INTO metrics_daily (day, dimension, label, review_count, avg_rating)
		 SELECT date(r.created_at), 'theme', t.label, COUNT(*), AVG(r.rating)
		 FROM reviews r
		 JOIN (
		   SELECT review_id, label,
		     ROW_NUMBER() OVER (
		       PARTITION BY review_id, label
		       ORDER BY CASE source WHEN 'human' THEN 0 WHEN 'llm' THEN 1 ELSE 2 END
		     ) AS rn
		   FROM review_tags WHERE dimension = 'theme'
		 ) t ON t.review_id = r.id AND t.rn = 1
		 GROUP BY date(r.created_at), t.label;`,
	}

	for _, q := range stmts {
		if _, err := tx.ExecContext(ctx, q); err != nil {
			return fmt.Errorf("store: metrics insert: %w", err)
		}
	}
	return tx.Commit()
}

// ListMetricsDaily returns all rows from metrics_daily.
func (s *Store) ListMetricsDaily(ctx context.Context) ([]analytics.DailyMetric, error) {
	return s.ListMetricsDailyFiltered(ctx, "", 0)
}

// ListMetricsDailyFiltered returns metrics_daily rows, optionally filtered by dimension.
func (s *Store) ListMetricsDailyFiltered(ctx context.Context, dimension string, limit int) ([]analytics.DailyMetric, error) {
	var rows *sql.Rows
	var err error
	if dimension == "" {
		if limit > 0 {
			rows, err = s.db.QueryContext(ctx, `
				SELECT day, dimension, label, review_count, avg_rating
				FROM metrics_daily ORDER BY day DESC, dimension, label LIMIT ?;
			`, limit)
		} else {
			rows, err = s.db.QueryContext(ctx, `
				SELECT day, dimension, label, review_count, avg_rating
				FROM metrics_daily ORDER BY day, dimension, label;
			`)
		}
	} else if limit > 0 {
		rows, err = s.db.QueryContext(ctx, `
			SELECT day, dimension, label, review_count, avg_rating
			FROM metrics_daily WHERE dimension=? ORDER BY day DESC, label LIMIT ?;
		`, dimension, limit)
	} else {
		rows, err = s.db.QueryContext(ctx, `
			SELECT day, dimension, label, review_count, avg_rating
			FROM metrics_daily WHERE dimension=? ORDER BY day, label;
		`, dimension)
	}
	if err != nil {
		return nil, fmt.Errorf("store: query metrics_daily: %w", err)
	}
	defer rows.Close()

	out := []analytics.DailyMetric{}
	for rows.Next() {
		var m analytics.DailyMetric
		var avg sql.NullFloat64
		if err := rows.Scan(&m.Day, &m.Dimension, &m.Label, &m.ReviewCount, &avg); err != nil {
			return nil, fmt.Errorf("store: scan metric: %w", err)
		}
		if avg.Valid {
			m.AvgRating = avg.Float64
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// SyncTrends upserts active findings and resolves trends no longer spiking.
func (s *Store) SyncTrends(
	ctx context.Context,
	findings []analytics.TrendFinding,
	cfg analytics.SpikeConfig,
	now time.Time,
) (active int, resolved int, err error) {
	nowStr := now.UTC().Format(time.RFC3339)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, fmt.Errorf("store: begin trends tx: %w", err)
	}
	defer tx.Rollback()

	activeKeys := map[string]bool{}
	for _, f := range findings {
		key := trendKey(f.Dimension, f.Label, f.WindowDays, f.BaselineDays)
		activeKeys[key] = true

		var status string
		err := tx.QueryRowContext(ctx, `
			SELECT status FROM trends
			WHERE dimension=? AND label=? AND window_days=? AND baseline_days=?;
		`, f.Dimension, f.Label, f.WindowDays, f.BaselineDays).Scan(&status)
		if err != nil && err != sql.ErrNoRows {
			return 0, 0, fmt.Errorf("store: query trend: %w", err)
		}

		if err == sql.ErrNoRows {
			_, err = tx.ExecContext(ctx, `
				INSERT INTO trends (
					dimension, label, window_days, baseline_days,
					baseline_value, current_value, pct_change, z_score, severity,
					status, first_detected_at, last_seen_at
				) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'active', ?, ?);
			`, f.Dimension, f.Label, f.WindowDays, f.BaselineDays,
				f.BaselineValue, f.CurrentValue, f.PctChange, f.ZScore, f.Severity,
				nowStr, nowStr)
			if err != nil {
				return 0, 0, fmt.Errorf("store: insert trend: %w", err)
			}
			active++
			continue
		}

		_, err = tx.ExecContext(ctx, `
			UPDATE trends SET
				baseline_value=?, current_value=?, pct_change=?, z_score=?, severity=?,
				status='active', last_seen_at=?, resolved_at=NULL,
				alerted_at=CASE WHEN status='resolved' THEN NULL ELSE alerted_at END
			WHERE dimension=? AND label=? AND window_days=? AND baseline_days=?;
		`, f.BaselineValue, f.CurrentValue, f.PctChange, f.ZScore, f.Severity,
			nowStr, f.Dimension, f.Label, f.WindowDays, f.BaselineDays)
		if err != nil {
			return 0, 0, fmt.Errorf("store: update trend: %w", err)
		}
		if status == analytics.TrendResolved {
			active++
		}
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT dimension, label, window_days, baseline_days
		FROM trends WHERE status='active';
	`)
	if err != nil {
		return 0, 0, fmt.Errorf("store: list active trends: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var dim, label string
		var windowDays, baselineDays int
		if err := rows.Scan(&dim, &label, &windowDays, &baselineDays); err != nil {
			return 0, 0, fmt.Errorf("store: scan active trend: %w", err)
		}
		key := trendKey(dim, label, windowDays, baselineDays)
		if activeKeys[key] {
			continue
		}
		res, err := tx.ExecContext(ctx, `
			UPDATE trends SET status='resolved', resolved_at=?, last_seen_at=?
			WHERE dimension=? AND label=? AND window_days=? AND baseline_days=? AND status='active';
		`, nowStr, nowStr, dim, label, windowDays, baselineDays)
		if err != nil {
			return 0, 0, fmt.Errorf("store: resolve trend: %w", err)
		}
		n, _ := res.RowsAffected()
		resolved += int(n)
	}
	if err := rows.Err(); err != nil {
		return 0, 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, 0, fmt.Errorf("store: commit trends: %w", err)
	}
	return active, resolved, nil
}

// ListTrends returns trends filtered by status (empty = all).
func (s *Store) ListTrends(ctx context.Context, status string) ([]analytics.Trend, error) {
	var rows *sql.Rows
	var err error
	if status == "" {
		rows, err = s.db.QueryContext(ctx, `
			SELECT id, dimension, label, window_days, baseline_days,
			       baseline_value, current_value, pct_change, z_score, severity,
			       status, first_detected_at, last_seen_at, COALESCE(resolved_at, '')
			FROM trends ORDER BY last_seen_at DESC;
		`)
	} else {
		rows, err = s.db.QueryContext(ctx, `
			SELECT id, dimension, label, window_days, baseline_days,
			       baseline_value, current_value, pct_change, z_score, severity,
			       status, first_detected_at, last_seen_at, COALESCE(resolved_at, '')
			FROM trends WHERE status=? ORDER BY last_seen_at DESC;
		`, status)
	}
	if err != nil {
		return nil, fmt.Errorf("store: query trends: %w", err)
	}
	defer rows.Close()
	return scanTrends(rows)
}

func trendKey(dimension, label string, windowDays, baselineDays int) string {
	return fmt.Sprintf("%s\x00%s\x00%d\x00%d", dimension, label, windowDays, baselineDays)
}
