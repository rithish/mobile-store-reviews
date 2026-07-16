package factory

import (
	"fmt"
	"net/http"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/config"
	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest/appstore"
	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest/play"
)

// NewSourcesFromConfig builds review sources from application config.
func NewSourcesFromConfig(cfg *config.Config) ([]ingest.ReviewSource, error) {
	if cfg.App.GooglePlayPackage == "" && cfg.App.AppStoreID == "" {
		return nil, fmt.Errorf("ingest: at least one of google_play_package or app_store_id must be set")
	}

	delay, err := time.ParseDuration(cfg.Ingest.RequestDelay)
	if err != nil {
		return nil, fmt.Errorf("ingest: parse request_delay %q: %w", cfg.Ingest.RequestDelay, err)
	}

	client := http.DefaultClient
	var sources []ingest.ReviewSource

	if cfg.App.GooglePlayPackage != "" {
		sources = append(sources, play.NewSource(play.SourceConfig{
			PackageName:            cfg.App.GooglePlayPackage,
			ServiceAccountJSONPath: cfg.GooglePlay.ServiceAccountJSON,
			HTTPClient:             client,
			RequestDelay:           delay,
		}))
	}

	if cfg.App.AppStoreID != "" {
		sources = append(sources, appstore.NewSource(appstore.SourceConfig{
			AppStoreID:     cfg.App.AppStoreID,
			AppStoreSlug:   cfg.App.AppStoreSlug,
			Country:        cfg.App.AppStoreCountry,
			IssuerID:       cfg.AppStore.IssuerID,
			KeyID:          cfg.AppStore.KeyID,
			PrivateKeyPath: cfg.AppStore.PrivateKeyPath,
			HTTPClient:     client,
			RequestDelay:   delay,
		}))
	}

	return sources, nil
}
