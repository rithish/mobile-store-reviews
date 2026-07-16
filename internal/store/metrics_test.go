package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/analytics"
	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
	"git.redbus.com/platforms/mobile-store-reviews/internal/tagging"
)

func TestRebuildMetricsDailyAndTrends(t *testing.T) {
	st := openTestDB(t)
	ctx := context.Background()

	now := time.Now().UTC()
	reviews := []ingest.Review{
		{
			Store: ingest.StoreGooglePlay, ReviewID: "r1", Rating: 5,
			Body: "payment failed", CreatedAt: now.Add(-48 * time.Hour),
		},
		{
			Store: ingest.StoreAppStore, ReviewID: "r2", Rating: 1,
			Body: "app crash", CreatedAt: now.Add(-24 * time.Hour),
		},
	}
	if _, err := st.UpsertReviews(ctx, reviews); err != nil {
		t.Fatal(err)
	}
	ids, _ := st.AllReviewIDs(ctx)
	for _, id := range ids {
		tags := []tagging.Tag{
			{ReviewID: id, Dimension: tagging.DimensionTheme, Label: "payment", Source: tagging.SourceRule, Confidence: 1},
		}
		if id == ids[1] {
			tags = append(tags, tagging.Tag{
				ReviewID: id, Dimension: tagging.DimensionType, Label: "bug", Source: tagging.SourceRule, Confidence: 1,
			})
		}
		if err := st.ReplaceAutoTags(ctx, id, tags); err != nil {
			t.Fatal(err)
		}
	}

	if err := st.RebuildMetricsDaily(ctx); err != nil {
		t.Fatalf("RebuildMetricsDaily: %v", err)
	}
	metrics, err := st.ListMetricsDaily(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(metrics) == 0 {
		t.Fatal("expected metrics rows")
	}

	findings := []analytics.TrendFinding{{
		Dimension: analytics.DimensionTheme, Label: "payment",
		WindowDays: 7, BaselineDays: 28,
		BaselineValue: 0.05, CurrentValue: 0.2, PctChange: 300, ZScore: 3,
		Severity: analytics.SeverityHigh,
	}}
	active, _, err := st.SyncTrends(ctx, findings, analytics.SpikeConfig{}, now)
	if err != nil {
		t.Fatalf("SyncTrends: %v", err)
	}
	if active != 1 {
		t.Errorf("active = %d, want 1", active)
	}
	trends, err := st.ListTrends(ctx, analytics.TrendActive)
	if err != nil || len(trends) != 1 {
		t.Fatalf("ListTrends active: %v len=%d", err, len(trends))
	}
}

func openTestDB(t *testing.T) *Store {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if err := st.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	return st
}
