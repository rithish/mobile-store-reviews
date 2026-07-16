package ingest

import (
	"context"
	"fmt"
	"time"
)

type StoreName string

const (
	StoreGooglePlay StoreName = "google_play"
	StoreAppStore   StoreName = "app_store"
)

type Review struct {
	Store      StoreName
	ReviewID   string
	Author     string
	Rating     int
	Title      string
	Body       string
	AppVersion string
	Country    string
	CreatedAt  time.Time
}

func (r Review) UniqueKey() string {
	return fmt.Sprintf("%s:%s", r.Store, r.ReviewID)
}

type FetchOpts struct {
	Since    *time.Time
	MaxPages int
	Backfill bool
}

type ReviewSource interface {
	Name() string
	Fetch(ctx context.Context, opts FetchOpts) ([]Review, error)
}

// SyncRunResult records the outcome of a sync run for persistence.
type SyncRunResult struct {
	Status        string // "success" | "error"
	FetchedCount  int
	UpsertedCount int
	ErrorMessage  string
}
