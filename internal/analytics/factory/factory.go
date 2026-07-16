package factory

import (
	"git.redbus.com/platforms/mobile-store-reviews/internal/analytics"
	"git.redbus.com/platforms/mobile-store-reviews/internal/config"
	"git.redbus.com/platforms/mobile-store-reviews/internal/store"
)

// NewServiceFromConfig builds an analytics Service.
func NewServiceFromConfig(cfg *config.Config, st *store.Store) *analytics.Service {
	return analytics.NewService(st, analytics.SpikeConfig{
		RecentDays:           cfg.Analytics.RecentDays,
		BaselineDays:         cfg.Analytics.BaselineDays,
		RelativeThresholdPct: cfg.Analytics.RelativeThresholdPct,
		ZThreshold:           cfg.Analytics.ZThreshold,
		VolumeFloor:          cfg.Analytics.VolumeFloor,
	})
}
