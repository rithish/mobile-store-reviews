package store

import (
	"context"
	"fmt"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/tagging"
)

// ReplaceAutoTags deletes existing rule/llm tags for a review and inserts the
// provided tags. Human tags are never removed. Pass nil tags to only clear.
func (s *Store) ReplaceAutoTags(ctx context.Context, reviewID int64, tags []tagging.Tag) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin tag tx: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx,
		"DELETE FROM review_tags WHERE review_id=? AND source IN ('rule','llm');",
		reviewID,
	); err != nil {
		return fmt.Errorf("store: clear auto tags: %w", err)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	for _, tag := range tags {
		if tag.Source == tagging.SourceHuman {
			continue // human tags go through UpsertHumanTag
		}
		// Skip if a human tag already owns this (dimension,label).
		var humanExists int
		if err := tx.QueryRowContext(ctx,
			"SELECT COUNT(*) FROM review_tags WHERE review_id=? AND dimension=? AND label=? AND source='human';",
			reviewID, string(tag.Dimension), tag.Label,
		).Scan(&humanExists); err != nil {
			return fmt.Errorf("store: check human tag: %w", err)
		}
		if humanExists > 0 {
			continue
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO review_tags (review_id, dimension, label, source, confidence, detail, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(review_id, dimension, label) DO UPDATE SET
				source=excluded.source, confidence=excluded.confidence,
				detail=excluded.detail, created_at=excluded.created_at;
		`, reviewID, string(tag.Dimension), tag.Label, string(tag.Source),
			tag.Confidence, tag.Detail, now); err != nil {
			return fmt.Errorf("store: insert auto tag: %w", err)
		}
	}
	return tx.Commit()
}

// SetHumanTags replaces all human tags on a review with the given type and themes.
func (s *Store) SetHumanTags(ctx context.Context, reviewID int64, typeLabel string, themes []string) error {
	if !tagging.ValidType(typeLabel) {
		return fmt.Errorf("store: invalid type %q", typeLabel)
	}
	for _, th := range themes {
		if !tagging.ValidTheme(th) {
			return fmt.Errorf("store: invalid theme %q", th)
		}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin human tags tx: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx,
		"DELETE FROM review_tags WHERE review_id=? AND source='human';", reviewID,
	); err != nil {
		return fmt.Errorf("store: clear human tags: %w", err)
	}
	for _, dim := range []string{string(tagging.DimensionType), string(tagging.DimensionTheme)} {
		if _, err := tx.ExecContext(ctx,
			"DELETE FROM review_tags WHERE review_id=? AND dimension=? AND source IN ('rule','llm');",
			reviewID, dim,
		); err != nil {
			return fmt.Errorf("store: clear auto %s tags: %w", dim, err)
		}
	}

	now := time.Now().UTC().Format(time.RFC3339)
	insert := func(dim tagging.Dimension, label string) error {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO review_tags (review_id, dimension, label, source, confidence, detail, created_at)
			VALUES (?, ?, ?, 'human', 1, 'dashboard', ?);
		`, reviewID, string(dim), label, now)
		return err
	}
	if err := insert(tagging.DimensionType, typeLabel); err != nil {
		return fmt.Errorf("store: insert human type: %w", err)
	}
	for _, th := range themes {
		if err := insert(tagging.DimensionTheme, th); err != nil {
			return fmt.Errorf("store: insert human theme: %w", err)
		}
	}
	return tx.Commit()
}

// UpsertHumanTag inserts or updates a human (ground-truth) tag.
func (s *Store) UpsertHumanTag(ctx context.Context, tag tagging.Tag) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO review_tags (review_id, dimension, label, source, confidence, detail, created_at)
		VALUES (?, ?, ?, 'human', ?, ?, ?)
		ON CONFLICT(review_id, dimension, label) DO UPDATE SET
			source='human', confidence=excluded.confidence,
			detail=excluded.detail, created_at=excluded.created_at;
	`, tag.ReviewID, string(tag.Dimension), tag.Label, tag.Confidence, tag.Detail, now)
	if err != nil {
		return fmt.Errorf("store: upsert human tag: %w", err)
	}
	return nil
}

// TagsForReview returns all tags for a review.
func (s *Store) TagsForReview(ctx context.Context, reviewID int64) ([]tagging.Tag, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT review_id, dimension, label, source, confidence, detail
		FROM review_tags WHERE review_id=? ORDER BY dimension, label;
	`, reviewID)
	if err != nil {
		return nil, fmt.Errorf("store: query tags: %w", err)
	}
	defer rows.Close()

	var tags []tagging.Tag
	for rows.Next() {
		var t tagging.Tag
		var dim, src string
		if err := rows.Scan(&t.ReviewID, &dim, &t.Label, &src, &t.Confidence, &t.Detail); err != nil {
			return nil, fmt.Errorf("store: scan tag: %w", err)
		}
		t.Dimension = tagging.Dimension(dim)
		t.Source = tagging.Source(src)
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

// ReviewIDsNeedingTags returns review ids that have no tags at all, capped at limit.
func (s *Store) ReviewIDsNeedingTags(ctx context.Context, limit int) ([]int64, error) {
	if limit <= 0 {
		limit = 500
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT r.id FROM reviews r
		LEFT JOIN review_tags t ON t.review_id = r.id
		WHERE t.id IS NULL
		ORDER BY r.id
		LIMIT ?;
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("store: query untagged: %w", err)
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("store: scan untagged id: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// ReviewBodyByID returns the title+body text used for classification.
func (s *Store) ReviewBodyByID(ctx context.Context, reviewID int64) (string, error) {
	var title, body string
	if err := s.db.QueryRowContext(ctx,
		"SELECT title, body FROM reviews WHERE id=?;", reviewID,
	).Scan(&title, &body); err != nil {
		return "", fmt.Errorf("store: review body %d: %w", reviewID, err)
	}
	if title == "" {
		return body, nil
	}
	return title + "\n" + body, nil
}

// AllReviewIDs returns every review id, ordered by id (for retag).
func (s *Store) AllReviewIDs(ctx context.Context) ([]int64, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id FROM reviews ORDER BY id;")
	if err != nil {
		return nil, fmt.Errorf("store: all review ids: %w", err)
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("store: scan review id: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
