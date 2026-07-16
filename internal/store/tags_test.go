package store

import (
	"context"
	"testing"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
	"git.redbus.com/platforms/mobile-store-reviews/internal/tagging"
)

func seedReview(t *testing.T, st *Store) int64 {
	t.Helper()
	_, err := st.UpsertReviews(context.Background(), []ingest.Review{{
		Store: ingest.StoreGooglePlay, ReviewID: "r1", Rating: 1,
		Body: "payment failed", CreatedAt: time.Now().UTC(),
	}})
	if err != nil {
		t.Fatal(err)
	}
	var id int64
	if err := st.DB().QueryRow(
		"SELECT id FROM reviews WHERE store=? AND review_id=?;",
		string(ingest.StoreGooglePlay), "r1",
	).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestReplaceAutoTagsPreservesHuman(t *testing.T) {
	st := openMigrated(t)
	defer st.Close()
	ctx := context.Background()
	rid := seedReview(t, st)

	// Human tag first (ground truth).
	if err := st.UpsertHumanTag(ctx, tagging.Tag{
		ReviewID: rid, Dimension: tagging.DimensionType, Label: "feature",
		Source: tagging.SourceHuman, Confidence: 1,
	}); err != nil {
		t.Fatalf("UpsertHumanTag: %v", err)
	}

	// Automated tags (rule).
	if err := st.ReplaceAutoTags(ctx, rid, []tagging.Tag{
		{ReviewID: rid, Dimension: tagging.DimensionType, Label: "bug", Source: tagging.SourceRule, Detail: "crash_rule"},
		{ReviewID: rid, Dimension: tagging.DimensionTheme, Label: "payment", Source: tagging.SourceRule, Detail: "pay_rule"},
	}); err != nil {
		t.Fatalf("ReplaceAutoTags: %v", err)
	}

	// Re-run automation: should clear rule/llm but keep human.
	if err := st.ReplaceAutoTags(ctx, rid, nil); err != nil {
		t.Fatalf("second ReplaceAutoTags: %v", err)
	}

	tags, err := st.TagsForReview(ctx, rid)
	if err != nil {
		t.Fatalf("TagsForReview: %v", err)
	}
	if len(tags) != 1 {
		t.Fatalf("len = %d, want 1 (human survives)", len(tags))
	}
	if tags[0].Source != tagging.SourceHuman || tags[0].Label != "feature" {
		t.Errorf("unexpected surviving tag: %+v", tags[0])
	}
}

func TestSetHumanTagsReplacesHumanProvenance(t *testing.T) {
	st := openMigrated(t)
	defer st.Close()
	ctx := context.Background()
	rid := seedReview(t, st)

	if err := st.SetHumanTags(ctx, rid, "bug", []string{"payment"}); err != nil {
		t.Fatal(err)
	}
	tags, err := st.TagsForReview(ctx, rid)
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 2 {
		t.Fatalf("len = %d, want 2", len(tags))
	}
	for _, tag := range tags {
		if tag.Source != tagging.SourceHuman {
			t.Errorf("source = %q, want human", tag.Source)
		}
	}
	if err := st.SetHumanTags(ctx, rid, "feature", []string{}); err != nil {
		t.Fatal(err)
	}
	tags, _ = st.TagsForReview(ctx, rid)
	if len(tags) != 1 || tags[0].Label != "feature" {
		t.Errorf("after replace: %+v", tags)
	}
}

func TestReviewIDsNeedingTags(t *testing.T) {
	st := openMigrated(t)
	defer st.Close()
	ctx := context.Background()
	rid := seedReview(t, st)

	ids, err := st.ReviewIDsNeedingTags(ctx, 100)
	if err != nil {
		t.Fatalf("ReviewIDsNeedingTags: %v", err)
	}
	if len(ids) != 1 || ids[0] != rid {
		t.Fatalf("ids = %v, want [%d]", ids, rid)
	}

	if err := st.ReplaceAutoTags(ctx, rid, []tagging.Tag{
		{ReviewID: rid, Dimension: tagging.DimensionType, Label: "other", Source: tagging.SourceRule},
	}); err != nil {
		t.Fatal(err)
	}
	ids, err = st.ReviewIDsNeedingTags(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 0 {
		t.Fatalf("ids = %v, want empty after tagging", ids)
	}
}
