package store

import (
	"context"
	"fmt"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/analytics"
	"git.redbus.com/platforms/mobile-store-reviews/internal/report"
)

// BuildDigest assembles report data for the given period length in days ending today (UTC).
func (s *Store) BuildDigest(ctx context.Context, periodDays int) (report.Digest, error) {
	if periodDays <= 0 {
		periodDays = 7
	}
	now := time.Now().UTC()
	end := now.Format("2006-01-02")
	start := now.AddDate(0, 0, -periodDays).Format("2006-01-02")
	priorEnd := start
	priorStart := now.AddDate(0, 0, -periodDays*2).Format("2006-01-02")

	d := report.Digest{
		PeriodStart: start,
		PeriodEnd:   end,
		Title:       fmt.Sprintf("Weekly review digest (%s to %s)", start, end),
	}

	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reviews;`).Scan(&d.TotalReviews); err != nil {
		return d, fmt.Errorf("store: report total: %w", err)
	}

	if err := s.scanPeriodStats(ctx, start, end, &d.PeriodReviews, &d.AvgRating); err != nil {
		return d, err
	}
	if err := s.scanPeriodStats(ctx, priorStart, priorEnd, &d.PriorReviews, &d.PriorAvgRating); err != nil {
		return d, err
	}

	top, err := s.themeStatsBetween(ctx, start, end, priorStart, priorEnd)
	if err != nil {
		return d, err
	}
	d.TopThemes = topThemes(top, 8)
	d.Risers, d.Fallers = risersFallers(top, 5)

	stores, err := s.storeStatsBetween(ctx, start, end)
	if err != nil {
		return d, err
	}
	d.StoreSplit = stores

	trends, err := s.ListTrends(ctx, analytics.TrendActive)
	if err != nil {
		return d, err
	}
	d.ActiveSpikes = len(trends)
	for _, t := range trends {
		d.ActiveTrends = append(d.ActiveTrends, report.TrendSummary{
			Dimension: t.Dimension, Label: t.Label,
			Severity: t.Severity, PctChange: t.PctChange,
		})
	}

	low, err := s.lowReviewsBetween(ctx, start, end, 5)
	if err != nil {
		return d, err
	}
	d.LowReviews = low
	return d, nil
}

func (s *Store) scanPeriodStats(ctx context.Context, start, end string, count *int, avg *float64) error {
	return s.db.QueryRowContext(ctx, `
		SELECT COUNT(*), COALESCE(AVG(rating), 0)
		FROM reviews WHERE date(created_at) >= ? AND date(created_at) < ?;
	`, start, end).Scan(count, avg)
}

func (s *Store) themeStatsBetween(ctx context.Context, start, end, priorStart, priorEnd string) ([]report.ThemeStat, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT label,
		  SUM(CASE WHEN date(r.created_at) >= ? AND date(r.created_at) < ? THEN 1 ELSE 0 END),
		  SUM(CASE WHEN date(r.created_at) >= ? AND date(r.created_at) < ? THEN 1 ELSE 0 END)
		FROM review_tags t
		JOIN reviews r ON r.id = t.review_id
		WHERE t.dimension = 'theme'
		GROUP BY label
		ORDER BY 2 DESC;
	`, start, end, priorStart, priorEnd)
	if err != nil {
		return nil, fmt.Errorf("store: theme stats: %w", err)
	}
	defer rows.Close()

	var out []report.ThemeStat
	for rows.Next() {
		var ts report.ThemeStat
		if err := rows.Scan(&ts.Label, &ts.Count, &ts.Prior); err != nil {
			return nil, err
		}
		ts.Change = pctChange(float64(ts.Prior), float64(ts.Count))
		out = append(out, ts)
	}
	return out, rows.Err()
}

func (s *Store) storeStatsBetween(ctx context.Context, start, end string) ([]report.StoreStat, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT store, COUNT(*), COALESCE(AVG(rating), 0)
		FROM reviews
		WHERE date(created_at) >= ? AND date(created_at) < ?
		GROUP BY store ORDER BY COUNT(*) DESC;
	`, start, end)
	if err != nil {
		return nil, fmt.Errorf("store: store stats: %w", err)
	}
	defer rows.Close()

	var out []report.StoreStat
	for rows.Next() {
		var st report.StoreStat
		if err := rows.Scan(&st.Store, &st.Count, &st.AvgRating); err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

func (s *Store) lowReviewsBetween(ctx context.Context, start, end string, limit int) ([]report.ReviewLine, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT store, rating, title, body, created_at
		FROM reviews
		WHERE date(created_at) >= ? AND date(created_at) < ? AND rating <= 2
		ORDER BY created_at DESC LIMIT ?;
	`, start, end, limit)
	if err != nil {
		return nil, fmt.Errorf("store: low reviews: %w", err)
	}
	defer rows.Close()

	var out []report.ReviewLine
	for rows.Next() {
		var r report.ReviewLine
		var title, body string
		if err := rows.Scan(&r.Store, &r.Rating, &title, &body, &r.Date); err != nil {
			return nil, err
		}
		r.Text = title
		if body != "" {
			if r.Text != "" {
				r.Text += " — "
			}
			r.Text += body
		}
		if len(r.Date) >= 10 {
			r.Date = r.Date[:10]
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func pctChange(prior, current float64) float64 {
	if prior == 0 {
		if current == 0 {
			return 0
		}
		return 100
	}
	return (current - prior) / prior * 100
}

func topThemes(stats []report.ThemeStat, n int) []report.ThemeStat {
	if len(stats) <= n {
		return stats
	}
	return stats[:n]
}

func risersFallers(stats []report.ThemeStat, n int) (up, down []report.ThemeStat) {
	for _, s := range stats {
		if s.Prior == 0 && s.Count == 0 {
			continue
		}
		cp := s
		if cp.Change > 0 {
			up = append(up, cp)
		} else if cp.Change < 0 {
			down = append(down, cp)
		}
	}
	sortByChange := func(a []report.ThemeStat) {
		for i := 0; i < len(a); i++ {
			for j := i + 1; j < len(a); j++ {
				if abs(a[j].Change) > abs(a[i].Change) {
					a[i], a[j] = a[j], a[i]
				}
			}
		}
	}
	sortByChange(up)
	sortByChange(down)
	if len(up) > n {
		up = up[:n]
	}
	if len(down) > n {
		down = down[:n]
	}
	return up, down
}

func abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}
