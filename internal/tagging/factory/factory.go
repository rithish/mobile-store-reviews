package factory

import (
	"context"

	"git.redbus.com/platforms/mobile-store-reviews/internal/config"
	"git.redbus.com/platforms/mobile-store-reviews/internal/store"
	"git.redbus.com/platforms/mobile-store-reviews/internal/tagging"
)

// storeAdapter bridges *store.Store to tagging's tagStore interface, converting
// LLMCacheEntryView <-> store.LLMCacheEntry to avoid an import cycle.
type storeAdapter struct{ st *store.Store }

func (a storeAdapter) ReviewIDsNeedingTags(ctx context.Context, limit int) ([]int64, error) {
	return a.st.ReviewIDsNeedingTags(ctx, limit)
}

func (a storeAdapter) ReviewBodyByID(ctx context.Context, id int64) (string, error) {
	return a.st.ReviewBodyByID(ctx, id)
}

func (a storeAdapter) ReplaceAutoTags(ctx context.Context, id int64, tags []tagging.Tag) error {
	return a.st.ReplaceAutoTags(ctx, id, tags)
}

func (a storeAdapter) AllReviewIDs(ctx context.Context) ([]int64, error) {
	return a.st.AllReviewIDs(ctx)
}

func (a storeAdapter) GetLLMCache(ctx context.Context, hash string) (tagging.LLMCacheEntryView, bool, error) {
	e, ok, err := a.st.GetLLMCache(ctx, hash)
	if err != nil || !ok {
		return tagging.LLMCacheEntryView{}, ok, err
	}
	return tagging.LLMCacheEntryView{
		TextHash: e.TextHash, Model: e.Model, Type: e.Type,
		Themes: e.Themes, Confidence: e.Confidence,
	}, true, nil
}

func (a storeAdapter) PutLLMCache(ctx context.Context, e tagging.LLMCacheEntryView) error {
	return a.st.PutLLMCache(ctx, store.LLMCacheEntry{
		TextHash: e.TextHash, Model: e.Model, Type: e.Type,
		Themes: e.Themes, Confidence: e.Confidence,
	})
}

// NewServiceFromConfig builds a tagging Service from config and store.
func NewServiceFromConfig(cfg *config.Config, st *store.Store) (*tagging.Service, error) {
	rules, err := tagging.LoadRules(cfg.Tagging.RulesPath)
	if err != nil {
		return nil, err
	}
	engine, err := tagging.NewRulesEngine(rules)
	if err != nil {
		return nil, err
	}

	var classifier tagging.Classifier
	if cfg.LLM.APIKey != "" {
		classifier = tagging.NewGeminiClassifier(tagging.GeminiConfig{
			APIKey:  cfg.LLM.APIKey,
			Model:   cfg.LLM.Model,
			BaseURL: cfg.LLM.BaseURL,
		})
	}
	return tagging.NewService(storeAdapter{st: st}, engine, classifier, cfg.Tagging.BatchSize), nil
}
