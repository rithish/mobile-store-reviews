package ingest

import (
	"context"
	"testing"
	"time"
)

type stubSource struct {
	name    string
	reviews []Review
	err     error
}

func (s *stubSource) Name() string { return s.name }

func (s *stubSource) Fetch(_ context.Context, _ FetchOpts) ([]Review, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.reviews, nil
}

func TestStoreNameConstants(t *testing.T) {
	if StoreGooglePlay != "google_play" {
		t.Errorf("StoreGooglePlay = %q", StoreGooglePlay)
	}
	if StoreAppStore != "app_store" {
		t.Errorf("StoreAppStore = %q", StoreAppStore)
	}
}

func TestReviewUniqueKey(t *testing.T) {
	r := Review{Store: StoreGooglePlay, ReviewID: "abc123"}
	if r.UniqueKey() != "google_play:abc123" {
		t.Errorf("UniqueKey() = %q, want google_play:abc123", r.UniqueKey())
	}
}

func TestStubSourceImplementsInterface(t *testing.T) {
	var _ ReviewSource = (*stubSource)(nil)
	_ = stubSource{
		name: "test",
		reviews: []Review{{
			Store:     StoreAppStore,
			ReviewID:  "1",
			Rating:    5,
			CreatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		}},
	}
}
