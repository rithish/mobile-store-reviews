package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// LLMCacheEntry is a cached LLM classification keyed by review text hash.
type LLMCacheEntry struct {
	TextHash   string
	Model      string
	Type       string
	Themes     []string
	Confidence float64
}

func (s *Store) GetLLMCache(ctx context.Context, textHash string) (LLMCacheEntry, bool, error) {
	var e LLMCacheEntry
	var themes string
	err := s.db.QueryRowContext(ctx,
		"SELECT text_hash, model, type, themes, confidence FROM llm_cache WHERE text_hash=?;",
		textHash,
	).Scan(&e.TextHash, &e.Model, &e.Type, &themes, &e.Confidence)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return LLMCacheEntry{}, false, nil
		}
		return LLMCacheEntry{}, false, fmt.Errorf("store: get llm cache: %w", err)
	}
	if themes != "" {
		e.Themes = strings.Split(themes, ",")
	}
	return e, true, nil
}

func (s *Store) PutLLMCache(ctx context.Context, e LLMCacheEntry) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO llm_cache (text_hash, model, type, themes, confidence, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(text_hash) DO UPDATE SET
			model=excluded.model, type=excluded.type, themes=excluded.themes,
			confidence=excluded.confidence, created_at=excluded.created_at;
	`, e.TextHash, e.Model, e.Type, strings.Join(e.Themes, ","), e.Confidence, now)
	if err != nil {
		return fmt.Errorf("store: put llm cache: %w", err)
	}
	return nil
}
