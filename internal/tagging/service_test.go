package tagging_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
	"git.redbus.com/platforms/mobile-store-reviews/internal/store"
	"git.redbus.com/platforms/mobile-store-reviews/internal/tagging"
)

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

func newStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	return st
}

func TestServiceTagPendingWithRulesOnly(t *testing.T) {
	st := newStore(t)
	defer st.Close()
	ctx := context.Background()

	_, err := st.UpsertReviews(ctx, []ingest.Review{{
		Store: ingest.StoreGooglePlay, ReviewID: "r1", Rating: 1,
		Body: "UPI payment failed and the app crash", CreatedAt: time.Now().UTC(),
	}})
	if err != nil {
		t.Fatal(err)
	}

	eng, err := tagging.NewRulesEngine([]tagging.Rule{
		{Name: "pay", Pattern: "(?i)payment|upi", Theme: "payment"},
		{Name: "crash", Pattern: "(?i)crash", Type: "bug"},
	})
	if err != nil {
		t.Fatal(err)
	}

	svc := tagging.NewService(storeAdapter{st: st}, eng, nil, 100) // nil classifier => rules only
	n, err := svc.TagPending(ctx)
	if err != nil {
		t.Fatalf("TagPending: %v", err)
	}
	if n != 1 {
		t.Errorf("tagged = %d, want 1", n)
	}

	var rid int64
	st.DB().QueryRow("SELECT id FROM reviews LIMIT 1;").Scan(&rid)
	tags, _ := st.TagsForReview(ctx, rid)
	if len(tags) != 2 {
		t.Fatalf("tags = %d, want 2 (type+theme)", len(tags))
	}
}

type failClassifier struct{}

func (failClassifier) Model() string { return "fail-model" }
func (failClassifier) Classify(context.Context, string) (tagging.Classification, error) {
	return tagging.Classification{}, context.DeadlineExceeded
}

func TestServiceFallsBackToRulesWhenLLMFails(t *testing.T) {
	st := newStore(t)
	defer st.Close()
	ctx := context.Background()

	_, err := st.UpsertReviews(ctx, []ingest.Review{{
		Store: ingest.StoreGooglePlay, ReviewID: "r2", Rating: 1,
		Body: "something vague with no strong keywords", CreatedAt: time.Now().UTC(),
	}})
	if err != nil {
		t.Fatal(err)
	}

	eng, err := tagging.NewRulesEngine(nil)
	if err != nil {
		t.Fatal(err)
	}
	svc := tagging.NewService(storeAdapter{st: st}, eng, failClassifier{}, 100)
	n, err := svc.TagPending(ctx)
	if err != nil {
		t.Fatalf("TagPending should not abort on LLM failure: %v", err)
	}
	if n != 1 {
		t.Errorf("tagged = %d, want 1", n)
	}
}
