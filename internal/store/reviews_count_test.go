package store

import (
	"context"
	"testing"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
	"git.redbus.com/platforms/mobile-store-reviews/internal/tagging"
)

// seedTaggedReviews inserts three reviews with known themes:
//   r1 google_play  themes: payment
//   r2 app_store    themes: search
//   r3 google_play  themes: payment, search   (must never be double-counted)
func seedTaggedReviews(t *testing.T, st *Store) {
	t.Helper()
	ctx := context.Background()
	if _, err := st.UpsertReviews(ctx, []ingest.Review{
		{Store: ingest.StoreGooglePlay, ReviewID: "r1", Rating: 1, Body: "pay",
			CreatedAt: time.Date(2026, 6, 20, 0, 0, 0, 0, time.UTC)},
		{Store: ingest.StoreAppStore, ReviewID: "r2", Rating: 2, Body: "find",
			CreatedAt: time.Date(2026, 6, 21, 0, 0, 0, 0, time.UTC)},
		{Store: ingest.StoreGooglePlay, ReviewID: "r3", Rating: 3, Body: "both",
			CreatedAt: time.Date(2026, 6, 22, 0, 0, 0, 0, time.UTC)},
	}); err != nil {
		t.Fatal(err)
	}

	themesByReviewID := map[string][]string{
		"r1": {"payment"},
		"r2": {"search"},
		"r3": {"payment", "search"},
	}
	for reviewID, themes := range themesByReviewID {
		var id int64
		if err := st.DB().QueryRow("SELECT id FROM reviews WHERE review_id=?;", reviewID).Scan(&id); err != nil {
			t.Fatal(err)
		}
		tags := []tagging.Tag{{
			ReviewID: id, Dimension: tagging.DimensionType, Label: "bug", Source: tagging.SourceRule,
		}}
		for _, theme := range themes {
			tags = append(tags, tagging.Tag{
				ReviewID: id, Dimension: tagging.DimensionTheme, Label: theme, Source: tagging.SourceRule,
			})
		}
		if err := st.ReplaceAutoTags(ctx, id, tags); err != nil {
			t.Fatal(err)
		}
	}
}

func TestListReviewsThemeFiltering(t *testing.T) {
	st := openTestDB(t)
	seedTaggedReviews(t, st)

	tests := []struct {
		name   string
		filter ReviewFilter
		want   int
	}{
		{"no filter", ReviewFilter{}, 3},
		{"single theme payment", ReviewFilter{Theme: "payment"}, 2},
		{"single theme search", ReviewFilter{Theme: "search"}, 2},
		{"csv themes is a union, not a sum", ReviewFilter{Theme: "payment,search"}, 3},
		{"csv tolerates spaces", ReviewFilter{Theme: " payment , search "}, 3},
		{"csv tolerates empty segments", ReviewFilter{Theme: "payment,,"}, 2},
		{"unknown theme matches nothing", ReviewFilter{Theme: "nonexistent"}, 0},
		{"theme and store combined", ReviewFilter{Theme: "payment,search", Store: "app_store"}, 1},
		{"theme and type combined", ReviewFilter{Theme: "payment", Type: "bug"}, 2},
		{"type that matches nothing", ReviewFilter{Type: "feature"}, 0},
	}

	ctx := context.Background()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.filter.Limit = 100
			got, err := st.ListReviews(ctx, tc.filter)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != tc.want {
				t.Errorf("len(ListReviews) = %d, want %d", len(got), tc.want)
			}
		})
	}
}

func TestCountReviewsAgreesWithListReviews(t *testing.T) {
	st := openTestDB(t)
	seedTaggedReviews(t, st)

	filters := []ReviewFilter{
		{},
		{Store: "google_play"},
		{Store: "app_store"},
		{Type: "bug"},
		{Theme: "payment"},
		{Theme: "payment,search"},
		{Theme: "payment,search", Store: "google_play"},
		{Theme: "payment", Type: "bug", Store: "google_play"},
		{Theme: "nonexistent"},
	}

	ctx := context.Background()
	for _, f := range filters {
		listed, err := st.ListReviews(ctx, ReviewFilter{
			Store: f.Store, Type: f.Type, Theme: f.Theme, Limit: 200,
		})
		if err != nil {
			t.Fatal(err)
		}
		counted, err := st.CountReviews(ctx, f)
		if err != nil {
			t.Fatal(err)
		}
		if counted != len(listed) {
			t.Errorf("filter %+v: CountReviews = %d, len(ListReviews) = %d", f, counted, len(listed))
		}
	}
}

func TestCountReviewsIgnoresPaging(t *testing.T) {
	st := openTestDB(t)
	seedTaggedReviews(t, st)

	// The count is of the whole filtered set, not of the requested page.
	got, err := st.CountReviews(context.Background(), ReviewFilter{Limit: 1, Offset: 2})
	if err != nil {
		t.Fatal(err)
	}
	if got != 3 {
		t.Errorf("CountReviews = %d, want 3", got)
	}
}
