package analytics

import (
	"context"
	"fmt"
	"time"
)

// metricsStore is the persistence surface for analytics.
type metricsStore interface {
	RebuildMetricsDaily(ctx context.Context) error
	ListMetricsDaily(ctx context.Context) ([]DailyMetric, error)
	SyncTrends(ctx context.Context, findings []TrendFinding, cfg SpikeConfig, now time.Time) (active int, resolved int, err error)
	ListTrends(ctx context.Context, status string) ([]Trend, error)
}

// Service runs daily aggregation and spike detection.
type Service struct {
	store metricsStore
	cfg   SpikeConfig
}

func NewService(st metricsStore, cfg SpikeConfig) *Service {
	return &Service{store: st, cfg: cfg.withDefaults()}
}

// Analyze rebuilds metrics_daily and updates trends. Returns counts of active
// spikes and newly resolved spikes.
func (s *Service) Analyze(ctx context.Context) (Result, error) {
	if err := s.store.RebuildMetricsDaily(ctx); err != nil {
		return Result{}, fmt.Errorf("analytics: rebuild metrics: %w", err)
	}
	metrics, err := s.store.ListMetricsDaily(ctx)
	if err != nil {
		return Result{}, fmt.Errorf("analytics: list metrics: %w", err)
	}

	days, totals, series := BuildSpikeInputs(metrics)
	findings := DetectSpikes(days, totals, series, s.cfg)
	now := time.Now().UTC()
	active, resolved, err := s.store.SyncTrends(ctx, findings, s.cfg, now)
	if err != nil {
		return Result{}, fmt.Errorf("analytics: sync trends: %w", err)
	}
	return Result{
		MetricRows:      len(metrics),
		SpikesDetected:  len(findings),
		SpikesActive:    active,
		SpikesResolved:  resolved,
	}, nil
}

// Result summarizes one analyze run.
type Result struct {
	MetricRows     int
	SpikesDetected int
	SpikesActive   int
	SpikesResolved int
}
