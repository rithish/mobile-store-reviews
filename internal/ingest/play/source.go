package play

import (
	"context"
	"net/http"
	"sort"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
)

type SourceConfig struct {
	PackageName            string
	ServiceAccountJSONPath string
	HTTPClient             *http.Client
	RequestDelay           time.Duration
	ScraperBaseURL         string
}

type compositeSource struct {
	api     ingest.ReviewSource
	scraper ingest.ReviewSource
}

// NewSource returns a ReviewSource that uses API when configured and always
// merges scraper results for history and gap coverage.
func NewSource(cfg SourceConfig) ingest.ReviewSource {
	scraper := NewScraperSource(ScraperConfig{
		PackageName:  cfg.PackageName,
		HTTPClient:   cfg.HTTPClient,
		RequestDelay: cfg.RequestDelay,
		BaseURL:      cfg.ScraperBaseURL,
	})

	var api ingest.ReviewSource
	if cfg.ServiceAccountJSONPath != "" {
		src, err := NewAPISource(APIConfig{
			PackageName:            cfg.PackageName,
			ServiceAccountJSONPath: cfg.ServiceAccountJSONPath,
		})
		if err == nil {
			api = src
		}
	}

	return &compositeSource{api: api, scraper: scraper}
}

func (s *compositeSource) Name() string {
	return "google_play"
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

	scraperReviews, err := s.scraper.Fetch(ctx, opts)
	if err != nil {
		return nil, err
	}
	for _, r := range scraperReviews {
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
