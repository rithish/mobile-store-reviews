package appstore

import (
	"context"
	"net/http"
	"sort"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
)

type SourceConfig struct {
	AppStoreID     string
	AppStoreSlug   string
	Country        string
	IssuerID       string
	KeyID          string
	PrivateKeyPath string
	HTTPClient     *http.Client
	RequestDelay   time.Duration
	WebBaseURL     string
}

type compositeSource struct {
	api ingest.ReviewSource
	web ingest.ReviewSource
}

// NewSource returns a ReviewSource that uses API when configured and always
// merges web page results (iTunes RSS no longer returns review entries).
func NewSource(cfg SourceConfig) ingest.ReviewSource {
	web := NewWebSource(WebConfig{
		AppID:        cfg.AppStoreID,
		Slug:         cfg.AppStoreSlug,
		Country:      cfg.Country,
		HTTPClient:   cfg.HTTPClient,
		BaseURL:      cfg.WebBaseURL,
		RequestDelay: cfg.RequestDelay,
	})

	var api ingest.ReviewSource
	if cfg.IssuerID != "" && cfg.KeyID != "" && cfg.PrivateKeyPath != "" {
		src, err := NewAPISource(APIConfig{
			AppStoreID:     cfg.AppStoreID,
			IssuerID:       cfg.IssuerID,
			KeyID:          cfg.KeyID,
			PrivateKeyPath: cfg.PrivateKeyPath,
			HTTPClient:     cfg.HTTPClient,
		})
		if err == nil {
			api = src
		}
	}

	return &compositeSource{api: api, web: web}
}

func (s *compositeSource) Name() string {
	return "app_store"
}

func (s *compositeSource) Fetch(ctx context.Context, opts ingest.FetchOpts) ([]ingest.Review, error) {
	byKey := make(map[string]ingest.Review)

	if s.api != nil {
		apiReviews, err := s.api.Fetch(ctx, opts)
		if err != nil {
			return nil, err
		}
		for _, r := range apiReviews {
			byKey[r.UniqueKey()] = r
		}
	}

	webReviews, err := s.web.Fetch(ctx, opts)
	if err != nil {
		return nil, err
	}
	for _, r := range webReviews {
		if _, exists := byKey[r.UniqueKey()]; !exists {
			byKey[r.UniqueKey()] = r
		}
	}

	return sortReviewsDesc(byKey), nil
}

func sortReviewsDesc(byKey map[string]ingest.Review) []ingest.Review {
	out := make([]ingest.Review, 0, len(byKey))
	for _, r := range byKey {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out
}
