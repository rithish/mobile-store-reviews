package ingest

import (
	"context"
	"time"
)

type reviewStore interface {
	BeginSyncRun(ctx context.Context, source string) (int64, error)
	FinishSyncRun(ctx context.Context, id int64, result SyncRunResult) error
	UpsertReviews(ctx context.Context, reviews []Review) (int, error)
	LatestReviewTime(ctx context.Context, store StoreName) (time.Time, bool, error)
}

type Service struct {
	store          reviewStore
	sources        []ReviewSource
	delay          time.Duration
	backfillMonths int
}

type SyncOptions struct {
	Backfill bool
}

type SyncResult struct {
	Fetched  int
	Upserted int
}

func NewService(st reviewStore, sources []ReviewSource, delay time.Duration, backfillMonths int) *Service {
	return &Service{
		store:          st,
		sources:        sources,
		delay:          delay,
		backfillMonths: backfillMonths,
	}
}

func (s *Service) Backfill(ctx context.Context) (SyncResult, error) {
	return s.Sync(ctx, SyncOptions{Backfill: true})
}

func (s *Service) Sync(ctx context.Context, opts SyncOptions) (SyncResult, error) {
	var total SyncResult
	for _, source := range s.sources {
		result, err := s.syncSource(ctx, source, opts)
		total.Fetched += result.Fetched
		total.Upserted += result.Upserted
		if err != nil {
			return total, err
		}
	}
	return total, nil
}

func (s *Service) syncSource(ctx context.Context, source ReviewSource, opts SyncOptions) (SyncResult, error) {
	runID, err := s.store.BeginSyncRun(ctx, source.Name())
	if err != nil {
		return SyncResult{}, err
	}

	fetchOpts, err := s.buildFetchOpts(ctx, source, opts)
	if err != nil {
		s.finishRun(ctx, runID, SyncResult{}, err)
		return SyncResult{}, err
	}

	var reviews []Review
	if err := DoWithRetry(ctx, RetryConfig{BaseDelay: s.delay}, func() error {
		var fetchErr error
		reviews, fetchErr = source.Fetch(ctx, fetchOpts)
		return fetchErr
	}); err != nil {
		s.finishRun(ctx, runID, SyncResult{}, err)
		return SyncResult{}, err
	}

	upserted, err := s.store.UpsertReviews(ctx, reviews)
	if err != nil {
		s.finishRun(ctx, runID, SyncResult{Fetched: len(reviews)}, err)
		return SyncResult{}, err
	}

	result := SyncResult{Fetched: len(reviews), Upserted: upserted}
	if err := s.store.FinishSyncRun(ctx, runID, SyncRunResult{
		Status:        "success",
		FetchedCount:  result.Fetched,
		UpsertedCount: result.Upserted,
	}); err != nil {
		return SyncResult{}, err
	}
	return result, nil
}

func (s *Service) buildFetchOpts(ctx context.Context, source ReviewSource, opts SyncOptions) (FetchOpts, error) {
	if opts.Backfill {
		fetchOpts := FetchOpts{Backfill: true, MaxPages: 0}
		// backfillMonths <= 0 means unlimited: pull as far back as the source
		// allows (no Since cutoff).
		if s.backfillMonths > 0 {
			since := time.Now().UTC().AddDate(0, -s.backfillMonths, 0)
			fetchOpts.Since = &since
		}
		return fetchOpts, nil
	}

	latest, ok, err := s.store.LatestReviewTime(ctx, StoreName(source.Name()))
	if err != nil {
		return FetchOpts{}, err
	}

	fetchOpts := FetchOpts{}
	if ok {
		since := latest.Add(-time.Hour)
		fetchOpts.Since = &since
	}
	return fetchOpts, nil
}

func (s *Service) finishRun(ctx context.Context, runID int64, partial SyncResult, err error) {
	_ = s.store.FinishSyncRun(ctx, runID, SyncRunResult{
		Status:        "error",
		FetchedCount:  partial.Fetched,
		UpsertedCount: partial.Upserted,
		ErrorMessage:  err.Error(),
	})
}
