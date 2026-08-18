package store

import (
	"context"
	"fmt"
	"strings"
)

// Overview holds headline dashboard KPIs.
type Overview struct {
	TotalReviews  int     `json:"total_reviews"`
	AvgRating     float64 `json:"avg_rating"`
	ActiveSpikes  int     `json:"active_spikes"`
	ReviewsLast7d int     `json:"reviews_last_7d"`
}

// ReviewListItem is a review row for the explorer API.
type ReviewListItem struct {
	ID         int64    `json:"id"`
	Store      string   `json:"store"`
	Rating     int      `json:"rating"`
	Title      string   `json:"title"`
	Body       string   `json:"body"`
	CreatedAt  string   `json:"created_at"`
	AppVersion string   `json:"app_version"`
	Country    string   `json:"country"`
	Type       string   `json:"type"`
	TypeSource string   `json:"type_source"`
	Themes     []string `json:"themes"`
}

// OverviewStats returns headline KPIs for the dashboard.
func (s *Store) OverviewStats(ctx context.Context) (Overview, error) {
	var o Overview
	err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*), COALESCE(AVG(rating), 0) FROM reviews;
	`).Scan(&o.TotalReviews, &o.AvgRating)
	if err != nil {
		return o, fmt.Errorf("store: overview totals: %w", err)
	}
	if err := s.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM trends WHERE status='active';",
	).Scan(&o.ActiveSpikes); err != nil {
		return o, fmt.Errorf("store: overview spikes: %w", err)
	}
	if err := s.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(review_count), 0) FROM metrics_daily
		WHERE dimension='total' AND label='' AND day >= date('now', '-7 days');
	`).Scan(&o.ReviewsLast7d); err != nil {
		return o, fmt.Errorf("store: overview last7: %w", err)
	}
	return o, nil
}

// ReviewFilter optional filters for ListReviews.
type ReviewFilter struct {
	Store  string
	Type   string
	Theme  string
	Limit  int
	Offset int
}

// splitThemes parses a comma-separated theme filter, dropping blanks.
func splitThemes(raw string) []string {
	out := []string{}
	for _, part := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

// reviewFilterClause builds the shared WHERE clause for ListReviews and
// CountReviews. Both must use it so their notions of a filter cannot drift.
// The table must be aliased "r" by the caller.
func reviewFilterClause(f ReviewFilter) (string, []any) {
	clause := "WHERE 1=1"
	args := []any{}

	if f.Store != "" {
		clause += " AND r.store = ?"
		args = append(args, f.Store)
	}
	if f.Type != "" {
		clause += ` AND EXISTS (SELECT 1 FROM review_tags tt
			WHERE tt.review_id = r.id AND tt.dimension = 'type' AND tt.label = ?)`
		args = append(args, f.Type)
	}
	if themes := splitThemes(f.Theme); len(themes) > 0 {
		placeholders := make([]string, len(themes))
		for i, theme := range themes {
			placeholders[i] = "?"
			args = append(args, theme)
		}
		// EXISTS is boolean, so a review carrying several selected themes
		// still yields exactly one row.
		clause += ` AND EXISTS (SELECT 1 FROM review_tags tt
			WHERE tt.review_id = r.id AND tt.dimension = 'theme'
			  AND tt.label IN (` + strings.Join(placeholders, ",") + `))`
	}
	return clause, args
}

// ListReviews returns reviews newest-first with effective tags.
func (s *Store) ListReviews(ctx context.Context, f ReviewFilter) ([]ReviewListItem, error) {
	limit, offset := f.Limit, f.Offset
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	if offset < 0 {
		offset = 0
	}

	clause, args := reviewFilterClause(f)
	query := `
		SELECT r.id, r.store, r.rating, r.title, r.body, r.created_at,
		  r.app_version, r.country,
		  COALESCE((
		    SELECT label FROM review_tags t
		    WHERE t.review_id = r.id AND t.dimension = 'type'
		    ORDER BY CASE t.source WHEN 'human' THEN 0 WHEN 'llm' THEN 1 ELSE 2 END
		    LIMIT 1
		  ), 'other') AS type_label,
		  COALESCE((
		    SELECT source FROM review_tags t
		    WHERE t.review_id = r.id AND t.dimension = 'type'
		    ORDER BY CASE t.source WHEN 'human' THEN 0 WHEN 'llm' THEN 1 ELSE 2 END
		    LIMIT 1
		  ), '') AS type_source
		FROM reviews r
		` + clause + `
		ORDER BY r.created_at DESC
		LIMIT ? OFFSET ?;`
	args = append(args, limit, offset)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("store: list reviews: %w", err)
	}
	defer rows.Close()

	out := []ReviewListItem{}
	ids := []int64{}
	for rows.Next() {
		var item ReviewListItem
		if err := rows.Scan(&item.ID, &item.Store, &item.Rating, &item.Title, &item.Body,
			&item.CreatedAt, &item.AppVersion, &item.Country, &item.Type, &item.TypeSource); err != nil {
			return nil, fmt.Errorf("store: scan review: %w", err)
		}
		item.Themes = []string{}
		out = append(out, item)
		ids = append(ids, item.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return out, nil
	}

	themesByReview, err := s.themesForReviews(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Themes = themesByReview[out[i].ID]
		if out[i].Themes == nil {
			out[i].Themes = []string{}
		}
	}
	return out, nil
}

// CountReviews returns how many reviews match a filter, ignoring Limit and Offset.
func (s *Store) CountReviews(ctx context.Context, f ReviewFilter) (int, error) {
	clause, args := reviewFilterClause(f)
	var n int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM reviews r "+clause+";", args...).Scan(&n); err != nil {
		return 0, fmt.Errorf("store: count reviews: %w", err)
	}
	return n, nil
}

func (s *Store) themesForReviews(ctx context.Context, ids []int64) (map[int64][]string, error) {
	if len(ids) == 0 {
		return map[int64][]string{}, nil
	}
	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}
	q := fmt.Sprintf(`
		SELECT review_id, label FROM review_tags
		WHERE dimension='theme' AND review_id IN (%s)
		ORDER BY review_id, label;
	`, joinPlaceholders(placeholders))
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("store: themes for reviews: %w", err)
	}
	defer rows.Close()

	out := map[int64][]string{}
	for rows.Next() {
		var id int64
		var label string
		if err := rows.Scan(&id, &label); err != nil {
			return nil, err
		}
		out[id] = append(out[id], label)
	}
	return out, rows.Err()
}

func joinPlaceholders(ps []string) string {
	s := ps[0]
	for i := 1; i < len(ps); i++ {
		s += "," + ps[i]
	}
	return s
}
