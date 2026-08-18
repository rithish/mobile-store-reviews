package store

import (
	"context"
	"testing"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/analytics"
	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
	"git.redbus.com/platforms/mobile-store-reviews/internal/tagging"
)

func TestOverviewStatsAndListReviews(t *testing.T) {
	st := openTestDB(t)
	ctx := context.Background()

	_, err := st.UpsertReviews(ctx, []ingest.Review{{
		Store: ingest.StoreGooglePlay, ReviewID: "a1", Rating: 4,
		Title: "ok", Body: "fine", CreatedAt: time.Date(2026, 6, 22, 0, 0, 0, 0, time.UTC),
	}, {
		Store: ingest.StoreAppStore, ReviewID: "b1", Rating: 2,
		Body: "payment issue", CreatedAt: time.Date(2026, 6, 20, 10, 0, 0, 0, time.UTC),
	}})
	if err != nil {
		t.Fatal(err)
	}
	ids, _ := st.AllReviewIDs(ctx)
	for _, id := range ids {
		_ = st.ReplaceAutoTags(ctx, id, []tagging.Tag{{
			ReviewID: id, Dimension: tagging.DimensionTheme, Label: "payment",
			Source: tagging.SourceRule, Confidence: 1,
		}})
	}

	if err := st.RebuildMetricsDaily(ctx); err != nil {
		t.Fatal(err)
	}
	_, _, err = st.SyncTrends(ctx, []analytics.TrendFinding{{
		Dimension: analytics.DimensionTheme, Label: "payment",
		WindowDays: 7, BaselineDays: 28, Severity: analytics.SeverityMedium,
		BaselineValue: 0.01, CurrentValue: 0.05, PctChange: 400, ZScore: 3,
	}}, analytics.SpikeConfig{}, time.Date(2026, 6, 24, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}

	o, err := st.OverviewStats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if o.TotalReviews != 2 {
		t.Errorf("TotalReviews = %d, want 2", o.TotalReviews)
	}
	if o.ActiveSpikes != 1 {
		t.Errorf("ActiveSpikes = %d, want 1", o.ActiveSpikes)
	}

	reviews, err := st.ListReviews(ctx, ReviewFilter{Limit: 10, Offset: 0})
	if err != nil {
		t.Fatal(err)
	}
	if len(reviews) != 2 {
		t.Fatalf("len(reviews) = %d, want 2", len(reviews))
	}
	if len(reviews[0].Themes) == 0 {
		t.Error("expected themes on review")
	}
}

func TestListReviewsIncludesMetaFields(t *testing.T) {
	st := openTestDB(t)
	ctx := context.Background()

	if _, err := st.UpsertReviews(ctx, []ingest.Review{{
		Store: ingest.StoreGooglePlay, ReviewID: "m1", Rating: 3,
		Title: "meta", Body: "body", AppVersion: "4.2.1", Country: "IN",
		CreatedAt: time.Date(2026, 6, 22, 0, 0, 0, 0, time.UTC),
	}}); err != nil {
		t.Fatal(err)
	}

	reviews, err := st.ListReviews(ctx, ReviewFilter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(reviews) != 1 {
		t.Fatalf("len(reviews) = %d, want 1", len(reviews))
	}
	if reviews[0].AppVersion != "4.2.1" {
		t.Errorf("AppVersion = %q, want 4.2.1", reviews[0].AppVersion)
	}
	if reviews[0].Country != "IN" {
		t.Errorf("Country = %q, want IN", reviews[0].Country)
	}
}
