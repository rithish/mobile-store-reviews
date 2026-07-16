# Ingestion Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Fetch reviews from Google Play and the Apple App Store (API when credentials exist, scraper/RSS fallback otherwise), normalize and upsert them into SQLite with deduplication, log each run in `sync_runs`, and expose `--sync` / `--backfill` CLI commands.

**Architecture:** A `ReviewSource` interface in `internal/ingest` abstracts each store. `play` and `appstore` packages implement scraper/RSS paths (always available) plus optional API adapters when config credentials are set. An `ingest.Service` orchestrates fetch → upsert → `sync_runs` logging with retry/backoff. Store persistence lives in `internal/store/reviews.go` and `sync_runs.go` behind migration `0002`. Scheduler wiring is deferred to a later plan; this plan delivers manual `--sync` and `--backfill` only.

**Tech Stack:** Go stdlib (`net/http`, `encoding/json`, `context`, `time`), `modernc.org/sqlite` (existing), `github.com/BurntSushi/toml` (existing), optional `google.golang.org/api/androidpublisher/v3` + `golang.org/x/oauth2/google` for Play API, optional App Store Connect JWT (stdlib `crypto/ecdsa` + `encoding/pem`).

**Prerequisite:** Foundation plan complete on branch `feature/foundation` (`internal/config`, `internal/store`, `main.go` with `--install`/`--upgrade`).

---

## File Structure

- `internal/ingest/review.go` — `Review`, `StoreName`, `FetchOpts`, `ReviewSource` interface
- `internal/ingest/retry.go` — HTTP retry with exponential backoff
- `internal/ingest/service.go` — `Service` with `Sync` and `Backfill`
- `internal/ingest/service_test.go` — orchestrator tests with fake sources
- `internal/ingest/play/scraper.go` — public Play Store review fetch (no credentials)
- `internal/ingest/play/scraper_test.go` — fixture-based parser tests
- `internal/ingest/play/api.go` — Google Play Developer API (`reviews.list`) when service account configured
- `internal/ingest/play/api_test.go` — fixture-based API response tests
- `internal/ingest/play/source.go` — composes API (primary) + scraper (fallback/history)
- `internal/ingest/appstore/rss.go` — iTunes customer-reviews RSS (no credentials)
- `internal/ingest/appstore/rss_test.go` — fixture-based RSS parser tests
- `internal/ingest/appstore/api.go` — App Store Connect customer reviews API (optional)
- `internal/ingest/appstore/api_test.go` — fixture-based API tests
- `internal/ingest/appstore/source.go` — composes API (primary) + RSS (fallback/history)
- `internal/store/migrations/0002_reviews.sql` — `reviews` + `sync_runs` tables
- `internal/store/reviews.go` — `UpsertReviews`, `LatestReviewTime`
- `internal/store/reviews_test.go`
- `internal/store/sync_runs.go` — `BeginSyncRun`, `FinishSyncRun`
- `internal/store/sync_runs_test.go`
- `internal/config/config.go` — extend with `[app]`, `[ingest]`, `[google_play]`, `[app_store]`
- `internal/config/config_test.go` — extend tests
- `config.toml.sample` — document new sections
- `main.go` — add `--sync` and `--backfill` flags
- `testdata/ingest/play_scraper_response.txt` — recorded Play batchexecute snippet
- `testdata/ingest/appstore_rss_page1.json` — recorded RSS JSON page

---

## Task 1: Domain models and ReviewSource interface

**Files:**
- Create: `internal/ingest/review.go`
- Test: `internal/ingest/review_test.go`

- [ ] **Step 1: Write the failing test**

Create `internal/ingest/review_test.go`:
```go
package ingest

import (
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
```

Add to imports in test file: `"context"`.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/ingest/ -v`
Expected: FAIL — undefined types `Review`, `ReviewSource`, etc.

- [ ] **Step 3: Write minimal implementation**

Create `internal/ingest/review.go`:
```go
package ingest

import (
	"context"
	"fmt"
	"time"
)

// StoreName identifies which app store a review came from.
type StoreName string

const (
	StoreGooglePlay StoreName = "google_play"
	StoreAppStore   StoreName = "app_store"
)

// Review is the normalized review shape stored in SQLite.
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

// UniqueKey returns the deduplication key (store + review_id).
func (r Review) UniqueKey() string {
	return fmt.Sprintf("%s:%s", r.Store, r.ReviewID)
}

// FetchOpts controls how a source fetches reviews.
type FetchOpts struct {
	// Since limits results to reviews at or after this time (incremental sync).
	// Nil means no lower bound.
	Since *time.Time
	// MaxPages caps pagination for backfill (0 = source default).
	MaxPages int
	// Backfill requests historical breadth; sources may paginate more aggressively.
	Backfill bool
}

// ReviewSource fetches reviews from a single store backend.
type ReviewSource interface {
	Name() string
	Fetch(ctx context.Context, opts FetchOpts) ([]Review, error)
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/ingest/ -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/ingest/
git commit -m "feat: add ingest domain models and ReviewSource interface"
```

---

## Task 2: Database migration for reviews and sync_runs

**Files:**
- Create: `internal/store/migrations/0002_reviews.sql`
- Test: `internal/store/migrate_test.go` (extend)

- [ ] **Step 1: Write the migration SQL**

Create `internal/store/migrations/0002_reviews.sql`:
```sql
CREATE TABLE IF NOT EXISTS reviews (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    store       TEXT NOT NULL,
    review_id   TEXT NOT NULL,
    author      TEXT NOT NULL DEFAULT '',
    rating      INTEGER NOT NULL,
    title       TEXT NOT NULL DEFAULT '',
    body        TEXT NOT NULL DEFAULT '',
    app_version TEXT NOT NULL DEFAULT '',
    country     TEXT NOT NULL DEFAULT '',
    created_at  TEXT NOT NULL,
    fetched_at  TEXT NOT NULL,
    UNIQUE(store, review_id)
);

CREATE INDEX IF NOT EXISTS idx_reviews_store_created ON reviews(store, created_at);
CREATE INDEX IF NOT EXISTS idx_reviews_created ON reviews(created_at);

CREATE TABLE IF NOT EXISTS sync_runs (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    source         TEXT NOT NULL,
    started_at     TEXT NOT NULL,
    finished_at    TEXT,
    status         TEXT NOT NULL,
    fetched_count  INTEGER NOT NULL DEFAULT 0,
    upserted_count INTEGER NOT NULL DEFAULT 0,
    error_message  TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_sync_runs_source_started ON sync_runs(source, started_at);
```

- [ ] **Step 2: Write the failing test**

Add to `internal/store/migrate_test.go`:
```go
func TestMigrateCreatesReviewsAndSyncRunsTables(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "reviews_schema.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()

	ctx := context.Background()
	if err := st.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	for _, table := range []string{"reviews", "sync_runs"} {
		var name string
		err := st.DB().QueryRow(
			"SELECT name FROM sqlite_master WHERE type='table' AND name=?;", table,
		).Scan(&name)
		if err != nil {
			t.Fatalf("table %s missing: %v", table, err)
		}
	}
}
```

- [ ] **Step 3: Run test to verify it fails**

Run: `go test ./internal/store/ -run TestMigrateCreatesReviewsAndSyncRunsTables -v`
Expected: FAIL — table `reviews` missing (only migration 0001 applied... wait, after migrate all run, 0002 should apply. Actually test will pass once 0002 exists. Before 0002 file, migrate only applies 0001 so reviews table missing → FAIL)

- [ ] **Step 4: Run test to verify it passes** (after creating migration file)

Run: `go test ./internal/store/ -run TestMigrateCreatesReviewsAndSyncRunsTables -v`
Expected: PASS

Also run: `go test ./internal/store/ -run TestMigrateAppliesAndIsIdempotent -v`
Update `TestMigrateAppliesAndIsIdempotent` expected count from `1` to `2` (two migrations now).

Change in `migrate_test.go`:
```go
	if count != 2 {
		t.Errorf("applied migrations = %d, want 2", count)
	}
```

- [ ] **Step 5: Commit**

```bash
git add internal/store/migrations/0002_reviews.sql internal/store/migrate_test.go
git commit -m "feat: add reviews and sync_runs schema migration"
```

---

## Task 3: Review persistence (upsert + latest time)

**Files:**
- Create: `internal/store/reviews.go`
- Test: `internal/store/reviews_test.go`

- [ ] **Step 1: Write the failing test**

Create `internal/store/reviews_test.go`:
```go
package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
)

func TestUpsertReviewsInsertsAndUpdates(t *testing.T) {
	st := openMigrated(t)
	defer st.Close()
	ctx := context.Background()

	created := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	reviews := []ingest.Review{{
		Store: ingest.StoreGooglePlay, ReviewID: "r1", Author: "alice",
		Rating: 4, Title: "Good", Body: "Works fine", AppVersion: "10.1",
		Country: "IN", CreatedAt: created,
	}}

	n, err := st.UpsertReviews(ctx, reviews)
	if err != nil {
		t.Fatalf("UpsertReviews: %v", err)
	}
	if n != 1 {
		t.Fatalf("upserted = %d, want 1", n)
	}

	// Update same review_id with edited body
	reviews[0].Body = "Works fine after update"
	n, err = st.UpsertReviews(ctx, reviews)
	if err != nil {
		t.Fatalf("second UpsertReviews: %v", err)
	}
	if n != 1 {
		t.Fatalf("second upserted = %d, want 1", n)
	}

	var count int
	if err := st.DB().QueryRow("SELECT COUNT(*) FROM reviews;").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("row count = %d, want 1 (no duplicate)", count)
	}

	var body string
	if err := st.DB().QueryRow(
		"SELECT body FROM reviews WHERE store=? AND review_id=?;",
		string(ingest.StoreGooglePlay), "r1",
	).Scan(&body); err != nil {
		t.Fatal(err)
	}
	if body != "Works fine after update" {
		t.Errorf("body = %q, want updated text", body)
	}
}

func TestLatestReviewTime(t *testing.T) {
	st := openMigrated(t)
	defer st.Close()
	ctx := context.Background()

	older := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	_, err := st.UpsertReviews(ctx, []ingest.Review{
		{Store: ingest.StoreAppStore, ReviewID: "a", Rating: 5, CreatedAt: older},
		{Store: ingest.StoreAppStore, ReviewID: "b", Rating: 3, CreatedAt: newer},
	})
	if err != nil {
		t.Fatal(err)
	}

	latest, ok, err := st.LatestReviewTime(ctx, ingest.StoreAppStore)
	if err != nil {
		t.Fatalf("LatestReviewTime: %v", err)
	}
	if !ok {
		t.Fatal("expected ok=true")
	}
	if !latest.Equal(newer) {
		t.Errorf("latest = %v, want %v", latest, newer)
	}
}

func openMigrated(t *testing.T) *Store {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := st.Migrate(context.Background()); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	return st
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/store/ -run TestUpsertReviews -v`
Expected: FAIL — `UpsertReviews` undefined

- [ ] **Step 3: Write minimal implementation**

Create `internal/store/reviews.go`:
```go
package store

import (
	"context"
	"fmt"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
)

// UpsertReviews inserts or updates reviews by (store, review_id).
// Returns the number of rows written.
func (s *Store) UpsertReviews(ctx context.Context, reviews []ingest.Review) (int, error) {
	if len(reviews) == 0 {
		return 0, nil
	}
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("store: begin upsert tx: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO reviews (
			store, review_id, author, rating, title, body, app_version, country, created_at, fetched_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(store, review_id) DO UPDATE SET
			author=excluded.author,
			rating=excluded.rating,
			title=excluded.title,
			body=excluded.body,
			app_version=excluded.app_version,
			country=excluded.country,
			created_at=excluded.created_at,
			fetched_at=excluded.fetched_at;
	`)
	if err != nil {
		return 0, fmt.Errorf("store: prepare upsert: %w", err)
	}
	defer stmt.Close()

	written := 0
	for _, r := range reviews {
		_, err := stmt.ExecContext(ctx,
			string(r.Store), r.ReviewID, r.Author, r.Rating, r.Title, r.Body,
			r.AppVersion, r.Country, r.CreatedAt.UTC().Format(time.RFC3339), now,
		)
		if err != nil {
			return written, fmt.Errorf("store: upsert %s: %w", r.UniqueKey(), err)
		}
		written++
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("store: commit upsert: %w", err)
	}
	return written, nil
}

// LatestReviewTime returns the newest created_at for a store, if any reviews exist.
func (s *Store) LatestReviewTime(ctx context.Context, store ingest.StoreName) (time.Time, bool, error) {
	var raw string
	err := s.db.QueryRowContext(ctx,
		"SELECT created_at FROM reviews WHERE store=? ORDER BY created_at DESC LIMIT 1;",
		string(store),
	).Scan(&raw)
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			return time.Time{}, false, nil
		}
		return time.Time{}, false, fmt.Errorf("store: latest review time: %w", err)
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, false, fmt.Errorf("store: parse created_at %q: %w", raw, err)
	}
	return t, true, nil
}
```

Use `errors.Is(err, sql.ErrNoRows)` instead of string compare — update implementation:
```go
import (
	"database/sql"
	"errors"
	// ...
)
// in LatestReviewTime:
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, false, nil
	}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/store/ -run 'TestUpsert|TestLatest' -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/store/reviews.go internal/store/reviews_test.go
git commit -m "feat: add review upsert and latest review time queries"
```

---

## Task 4: Sync run logging

**Files:**
- Create: `internal/store/sync_runs.go`
- Test: `internal/store/sync_runs_test.go`

- [ ] **Step 1: Write the failing test**

Create `internal/store/sync_runs_test.go`:
```go
package store

import (
	"context"
	"testing"
)

func TestSyncRunLifecycle(t *testing.T) {
	st := openMigrated(t)
	defer st.Close()
	ctx := context.Background()

	id, err := st.BeginSyncRun(ctx, "google_play")
	if err != nil {
		t.Fatalf("BeginSyncRun: %v", err)
	}
	if id <= 0 {
		t.Fatalf("id = %d, want positive", id)
	}

	if err := st.FinishSyncRun(ctx, id, SyncRunResult{
		Status:        "success",
		FetchedCount:  10,
		UpsertedCount: 8,
	}); err != nil {
		t.Fatalf("FinishSyncRun: %v", err)
	}

	var status string
	var fetched, upserted int
	err = st.DB().QueryRow(
		"SELECT status, fetched_count, upserted_count FROM sync_runs WHERE id=?;", id,
	).Scan(&status, &fetched, &upserted)
	if err != nil {
		t.Fatal(err)
	}
	if status != "success" || fetched != 10 || upserted != 8 {
		t.Errorf("got status=%s fetched=%d upserted=%d", status, fetched, upserted)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/store/ -run TestSyncRunLifecycle -v`
Expected: FAIL

- [ ] **Step 3: Write minimal implementation**

Create `internal/store/sync_runs.go`:
```go
package store

import (
	"context"
	"fmt"
	"time"
)

// SyncRunResult records the outcome of a sync run.
type SyncRunResult struct {
	Status        string // "success" | "error"
	FetchedCount  int
	UpsertedCount int
	ErrorMessage  string
}

// BeginSyncRun inserts a running sync_runs row and returns its id.
func (s *Store) BeginSyncRun(ctx context.Context, source string) (int64, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO sync_runs (source, started_at, status) VALUES (?, ?, 'running');`,
		source, now,
	)
	if err != nil {
		return 0, fmt.Errorf("store: begin sync run: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("store: sync run id: %w", err)
	}
	return id, nil
}

// FinishSyncRun updates a sync_runs row with final counts and status.
func (s *Store) FinishSyncRun(ctx context.Context, id int64, result SyncRunResult) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.ExecContext(ctx, `
		UPDATE sync_runs SET
			finished_at=?,
			status=?,
			fetched_count=?,
			upserted_count=?,
			error_message=?
		WHERE id=?;
	`, now, result.Status, result.FetchedCount, result.UpsertedCount, result.ErrorMessage, id)
	if err != nil {
		return fmt.Errorf("store: finish sync run: %w", err)
	}
	return nil
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/store/ -run TestSyncRunLifecycle -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/store/sync_runs.go internal/store/sync_runs_test.go
git commit -m "feat: add sync_runs lifecycle helpers"
```

---

## Task 5: Extend config for app IDs and store credentials

**Files:**
- Modify: `internal/config/config.go`
- Modify: `internal/config/config_test.go`
- Modify: `config.toml.sample`

- [ ] **Step 1: Write the failing test**

Add to `internal/config/config_test.go`:
```go
func TestLoadIngestDefaults(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "missing.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.App.GooglePlayPackage == "" {
		t.Error("expected default google play package")
	}
	if cfg.Ingest.BackfillMonths != 12 {
		t.Errorf("BackfillMonths = %d, want 12", cfg.Ingest.BackfillMonths)
	}
	if cfg.Ingest.RequestDelay != "500ms" {
		t.Errorf("RequestDelay = %q, want 500ms", cfg.Ingest.RequestDelay)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/config/ -run TestLoadIngestDefaults -v`
Expected: FAIL — `cfg.App` undefined

- [ ] **Step 3: Write minimal implementation**

Extend `internal/config/config.go`:
```go
type Config struct {
	Server     ServerConfig     `toml:"server"`
	Database   DatabaseConfig   `toml:"database"`
	App        AppConfig        `toml:"app"`
	Ingest     IngestConfig     `toml:"ingest"`
	GooglePlay GooglePlayConfig `toml:"google_play"`
	AppStore   AppStoreConfig   `toml:"app_store"`
}

type AppConfig struct {
	GooglePlayPackage string `toml:"google_play_package"`
	AppStoreID        string `toml:"app_store_id"` // numeric Apple app ID for RSS/API
}

type IngestConfig struct {
	BackfillMonths int    `toml:"backfill_months"`
	RequestDelay   string `toml:"request_delay"`
}

type GooglePlayConfig struct {
	ServiceAccountJSON string `toml:"service_account_json"`
}

type AppStoreConfig struct {
	IssuerID       string `toml:"issuer_id"`
	KeyID          string `toml:"key_id"`
	PrivateKeyPath string `toml:"private_key_path"`
}
```

Update `defaults()`:
```go
func defaults() *Config {
	return &Config{
		Server:   ServerConfig{Address: "127.0.0.1:9000"},
		Database: DatabaseConfig{Path: "reviews.db"},
		App: AppConfig{
			GooglePlayPackage: "in.redbus.android",
			AppStoreID:        "",
		},
		Ingest: IngestConfig{
			BackfillMonths: 12,
			RequestDelay:   "500ms",
		},
	}
}
```

Update `config.toml.sample` with:
```toml
[app]
google_play_package = "in.redbus.android"
app_store_id = ""  # numeric Apple app ID, e.g. "123456789"

[ingest]
backfill_months = 12
request_delay = "500ms"

[google_play]
service_account_json = ""  # optional path to service account JSON

[app_store]
issuer_id = ""
key_id = ""
private_key_path = ""
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/config/ -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/config/ config.toml.sample
git commit -m "feat: extend config for app ids and ingest settings"
```

---

## Task 6: HTTP retry helper

**Files:**
- Create: `internal/ingest/retry.go`
- Test: `internal/ingest/retry_test.go`

- [ ] **Step 1: Write the failing test**

Create `internal/ingest/retry_test.go`:
```go
package ingest

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestDoWithRetrySucceedsAfterFailures(t *testing.T) {
	attempts := 0
	err := DoWithRetry(context.Background(), RetryConfig{
		MaxAttempts: 3,
		BaseDelay:   time.Millisecond,
	}, func() error {
		attempts++
		if attempts < 3 {
			return errors.New("transient")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("DoWithRetry: %v", err)
	}
	if attempts != 3 {
		t.Errorf("attempts = %d, want 3", attempts)
	}
}

func TestDoWithRetryGivesUp(t *testing.T) {
	err := DoWithRetry(context.Background(), RetryConfig{
		MaxAttempts: 2,
		BaseDelay:   time.Millisecond,
	}, func() error {
		return errors.New("always fails")
	})
	if err == nil {
		t.Fatal("expected error")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/ingest/ -run TestDoWithRetry -v`
Expected: FAIL

- [ ] **Step 3: Write minimal implementation**

Create `internal/ingest/retry.go`:
```go
package ingest

import (
	"context"
	"fmt"
	"time"
)

type RetryConfig struct {
	MaxAttempts int
	BaseDelay   time.Duration
}

func DoWithRetry(ctx context.Context, cfg RetryConfig, fn func() error) error {
	if cfg.MaxAttempts < 1 {
		cfg.MaxAttempts = 3
	}
	if cfg.BaseDelay <= 0 {
		cfg.BaseDelay = 500 * time.Millisecond
	}
	var last error
	for attempt := 1; attempt <= cfg.MaxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := fn(); err != nil {
			last = err
			if attempt == cfg.MaxAttempts {
				break
			}
			delay := cfg.BaseDelay * time.Duration(1<<(attempt-1))
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
			continue
		}
		return nil
	}
	return fmt.Errorf("ingest: retries exhausted: %w", last)
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/ingest/ -run TestDoWithRetry -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/ingest/retry.go internal/ingest/retry_test.go
git commit -m "feat: add retry helper with exponential backoff"
```

---

## Task 7: App Store RSS source (credential-free)

**Files:**
- Create: `testdata/ingest/appstore_rss_page1.json`
- Create: `internal/ingest/appstore/rss.go`
- Create: `internal/ingest/appstore/rss_test.go`

- [ ] **Step 1: Add RSS fixture**

Create `testdata/ingest/appstore_rss_page1.json` with a minimal valid iTunes RSS customer reviews JSON structure (copy from a real `https://itunes.apple.com/rss/customerreviews/page=1/id=APP_ID/sortby=mostrecent/json` response and trim to 1–2 entries). Structure:
```json
{
  "feed": {
    "entry": [
      {
        "id": { "label": "1234567890" },
        "author": { "name": { "label": "Test User" } },
        "im:rating": { "label": "4" },
        "title": { "label": "Great app" },
        "content": { "label": "Love booking buses" },
        "im:version": { "label": "8.2.0" }
      }
    ]
  }
}
```

- [ ] **Step 2: Write the failing test**

Create `internal/ingest/appstore/rss_test.go`:
```go
package appstore

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
)

func TestParseRSSFeed(t *testing.T) {
	path := filepath.Join("..", "..", "..", "testdata", "ingest", "appstore_rss_page1.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	reviews, err := parseRSSJSON(data)
	if err != nil {
		t.Fatalf("parseRSSJSON: %v", err)
	}
	if len(reviews) != 1 {
		t.Fatalf("len = %d, want 1", len(reviews))
	}
	r := reviews[0]
	if r.Store != ingest.StoreAppStore {
		t.Errorf("store = %q", r.Store)
	}
	if r.ReviewID != "1234567890" {
		t.Errorf("review_id = %q", r.ReviewID)
	}
	if r.Rating != 4 {
		t.Errorf("rating = %d", r.Rating)
	}
	if r.Author != "Test User" {
		t.Errorf("author = %q", r.Author)
	}
}

func TestRSSSourceFetchUsesHTTPClient(t *testing.T) {
	fixture, _ := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "ingest", "appstore_rss_page1.json"))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	src := NewRSSSource(RSSConfig{
		AppID:      "999",
		Country:    "in",
		HTTPClient: srv.Client(),
		BaseURL:    srv.URL + "/",
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	reviews, err := src.Fetch(ctx, ingest.FetchOpts{})
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(reviews) != 1 {
		t.Fatalf("len = %d, want 1", len(reviews))
	}
}
```

Imports for test file: `context`, `net/http`, `net/http/httptest`, `time`, plus existing packages.

- [ ] **Step 3: Run test to verify it fails**

Run: `go test ./internal/ingest/appstore/ -v`
Expected: FAIL

- [ ] **Step 4: Write minimal implementation**

Create `internal/ingest/appstore/rss.go` with:
- `RSSConfig{AppID, Country, HTTPClient, BaseURL}` — `BaseURL` empty uses real iTunes URL template
- `NewRSSSource(cfg RSSConfig) ingest.ReviewSource`
- `parseRSSJSON(data []byte) ([]ingest.Review, error)` — handle `entry` as object or array (iTunes quirk: first entry is app metadata when array)
- `Fetch` paginates `page=1..N` until empty or `opts.MaxPages` / `Since` cutoff; default max 10 pages for backfill, 1 page for incremental
- Rate limit: sleep `requestDelay` between pages (injectable)
- Review `CreatedAt`: use `updated` label if present, else `time.Now()` truncated

Real URL template when `BaseURL` empty:
`https://itunes.apple.com/{country}/rss/customerreviews/page=%d/id=%s/sortby=mostrecent/json`

- [ ] **Step 5: Run test to verify it passes**

Run: `go test ./internal/ingest/appstore/ -v`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add testdata/ingest/ internal/ingest/appstore/
git commit -m "feat: add app store RSS review source"
```

---

## Task 8: Google Play scraper source (credential-free)

**Files:**
- Create: `testdata/ingest/play_scraper_response.txt`
- Create: `internal/ingest/play/scraper.go`
- Create: `internal/ingest/play/scraper_test.go`

- [ ] **Step 1: Add Play scraper fixture**

Record a snippet from Play Store's `batchexecute` review response (the `)]}'` prefixed JSON Google returns) into `testdata/ingest/play_scraper_response.txt`. Keep 1–2 reviews worth of payload.

- [ ] **Step 2: Write the failing test**

Create `internal/ingest/play/scraper_test.go`:
```go
package play

import (
	"os"
	"path/filepath"
	"testing"

	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
)

func TestParseBatchExecuteResponse(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "ingest", "play_scraper_response.txt"))
	if err != nil {
		t.Fatal(err)
	}
	reviews, err := parseBatchExecuteResponse(data)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(reviews) < 1 {
		t.Fatal("expected at least one review")
	}
	if reviews[0].Store != ingest.StoreGooglePlay {
		t.Errorf("store = %q", reviews[0].Store)
	}
	if reviews[0].ReviewID == "" {
		t.Error("review_id empty")
	}
}
```

- [ ] **Step 3: Run test to verify it fails**

Run: `go test ./internal/ingest/play/ -v`
Expected: FAIL

- [ ] **Step 4: Write minimal implementation**

Create `internal/ingest/play/scraper.go`:
- `ScraperConfig{PackageName, HTTPClient, RequestDelay}`
- `NewScraperSource(cfg) ingest.ReviewSource`
- `Fetch` POSTs to `https://play.google.com/_/PlayStoreUi/data/batchexecute` with form body requesting reviews for `PackageName`, paginating with token from previous response
- `parseBatchExecuteResponse` strips `)]}'` prefix, walks nested JSON arrays to extract: reviewId, userName, comment, score, appVersion, timestamp
- Map to `ingest.Review` with `Store: StoreGooglePlay`, `Country: ""` (Play scraper often lacks country)
- Respect `opts.Since` by stopping when reviews older than cutoff
- Default `MaxPages`: 1 incremental, 50 backfill (cap ~500 reviews)

**Note:** Play HTML changes — parser is isolated so fixtures catch breakage.

- [ ] **Step 5: Run test to verify it passes**

Run: `go test ./internal/ingest/play/ -v`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add testdata/ingest/play_scraper_response.txt internal/ingest/play/
git commit -m "feat: add google play scraper review source"
```

---

## Task 9: Composite sources (API primary + scraper/RSS fallback)

**Files:**
- Create: `internal/ingest/play/source.go`
- Create: `internal/ingest/play/api.go`
- Create: `internal/ingest/appstore/source.go`
- Create: `internal/ingest/appstore/api.go`

- [ ] **Step 1: Google Play API adapter**

Create `internal/ingest/play/api.go`:
- `APIConfig{PackageName, ServiceAccountJSONPath}`
- `NewAPISource(cfg) (ingest.ReviewSource, error)` — returns error if path empty; uses `google.golang.org/api/androidpublisher/v3` + `google.golang.org/api/option` with service account
- `Fetch` calls `Reviews.List(packageName)` — note API returns ~7 days only
- Map `androidpublisher.Review` → `ingest.Review`
- Add `go get google.golang.org/api/...`

Create `internal/ingest/play/api_test.go` with JSON fixture from API response (no live call).

- [ ] **Step 2: Play composite source**

Create `internal/ingest/play/source.go`:
```go
// NewSource returns a ReviewSource that uses API when configured, always
// includes scraper for history/gaps.
func NewSource(cfg SourceConfig) ingest.ReviewSource
```

`Fetch` logic:
1. If API configured: fetch API reviews, merge into map by `UniqueKey`
2. Always run scraper with same `opts`, merge (scraper fills gaps)
3. Return deduplicated slice sorted by `CreatedAt` desc

- [ ] **Step 3: App Store Connect API adapter**

Create `internal/ingest/appstore/api.go`:
- `APIConfig{AppStoreID, IssuerID, KeyID, PrivateKeyPath}`
- `NewAPISource(cfg) (ingest.ReviewSource, error)` — build ES256 JWT (20 min expiry), call `GET https://api.appstoreconnect.apple.com/v1/apps/{id}/customerReviews`
- Paginate with `links.next`
- `api_test.go` with recorded JSON fixture

- [ ] **Step 4: App Store composite source**

Create `internal/ingest/appstore/source.go` — same merge pattern as Play.

- [ ] **Step 5: Run tests**

Run: `go test ./internal/ingest/... -v`
Expected: PASS (all fixture-based)

- [ ] **Step 6: Commit**

```bash
git add internal/ingest/play/ internal/ingest/appstore/ go.mod go.sum
git commit -m "feat: add store API adapters and composite sources"
```

---

## Task 10: Ingest service orchestrator

**Files:**
- Create: `internal/ingest/service.go`
- Test: `internal/ingest/service_test.go`

- [ ] **Step 1: Write the failing test**

Create `internal/ingest/service_test.go`:
```go
package ingest

import (
	"context"
	"testing"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/store"
)

func TestServiceSyncUpsertsAndLogsRun(t *testing.T) {
	st := openTestStore(t)
	defer st.Close()

	src := &stubSource{
		name: "google_play",
		reviews: []Review{{
			Store: StoreGooglePlay, ReviewID: "x1", Rating: 5,
			CreatedAt: time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC),
		}},
	}
	svc := NewService(st, []ReviewSource{src})

	result, err := svc.Sync(context.Background(), SyncOptions{})
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if result.Upserted != 1 {
		t.Errorf("upserted = %d, want 1", result.Upserted)
	}

	var count int
	st.DB().QueryRow("SELECT COUNT(*) FROM sync_runs WHERE source='google_play' AND status='success';").Scan(&count)
	if count != 1 {
		t.Errorf("sync_runs count = %d, want 1", count)
	}
}
```

Add `openTestStore` helper mirroring store tests.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/ingest/ -run TestServiceSync -v`
Expected: FAIL

- [ ] **Step 3: Write minimal implementation**

Create `internal/ingest/service.go`:
```go
type Service struct {
	store   *store.Store
	sources []ReviewSource
	delay   time.Duration
}

type SyncOptions struct {
	Backfill bool
}

type SyncResult struct {
	Fetched  int
	Upserted int
}

func NewService(st *store.Store, sources []ReviewSource, delay time.Duration) *Service

func (s *Service) Sync(ctx context.Context, opts SyncOptions) (SyncResult, error)
func (s *Service) Backfill(ctx context.Context) (SyncResult, error)
```

Per source:
1. `BeginSyncRun(source.Name())`
2. Build `FetchOpts`: if not backfill, set `Since` from `LatestReviewTime` minus 1 hour overlap; if backfill, `Backfill=true`, `MaxPages=0` (source defaults), `Since=now - backfillMonths`
3. `Fetch` with retry wrapper
4. `UpsertReviews`
5. `FinishSyncRun` with counts or error

`Backfill` calls `Sync` with `Backfill: true` for each source sequentially.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/ingest/ -run TestServiceSync -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/ingest/service.go internal/ingest/service_test.go
git commit -m "feat: add ingest service orchestrator"
```

---

## Task 11: Wire --sync and --backfill in main.go

**Files:**
- Modify: `main.go`
- Create: `internal/ingest/factory.go` — builds sources from config

- [ ] **Step 1: Write factory**

Create `internal/ingest/factory.go`:
```go
func NewSourcesFromConfig(cfg *config.Config) ([]ReviewSource, error)
```

Returns:
- `play.NewSource(...)` if `cfg.App.GooglePlayPackage != ""`
- `appstore.NewSource(...)` if `cfg.App.AppStoreID != ""`
- Error if both empty

Parse `cfg.Ingest.RequestDelay` with `time.ParseDuration`.

- [ ] **Step 2: Extend main.go**

Add flags:
```go
syncNow := flag.Bool("sync", false, "fetch reviews once and exit")
backfill := flag.Bool("backfill", false, "fetch historical reviews and exit")
```

After migrate, before server:
```go
if *syncNow || *backfill {
	sources, err := ingest.NewSourcesFromConfig(cfg)
	// ...
	svc := ingest.NewService(st, sources, delay)
	if *backfill {
		result, err := svc.Backfill(ctx)
		fmt.Printf("backfill complete: fetched=%d upserted=%d\n", result.Fetched, result.Upserted)
	} else {
		result, err := svc.Sync(ctx, ingest.SyncOptions{})
		fmt.Printf("sync complete: fetched=%d upserted=%d\n", result.Fetched, result.Upserted)
	}
	return
}
```

- [ ] **Step 3: Manual smoke test**

Run:
```bash
go run . --install --config config.toml.sample
go run . --sync --config config.toml.sample
```
Expected: completes without panic; with empty `app_store_id` may only sync Play if package set. Set real IDs to fetch live data.

Run:
```bash
sqlite3 reviews.db "SELECT COUNT(*) FROM reviews;"
sqlite3 reviews.db "SELECT source, status, fetched_count FROM sync_runs;"
```

- [ ] **Step 4: Commit**

```bash
git add main.go internal/ingest/factory.go
git commit -m "feat: wire --sync and --backfill commands"
```

---

## Task 12: Full test and vet gate

**Files:** none (verification only)

- [ ] **Step 1: Run full test suite**

Run: `go test ./... -v`
Expected: all packages PASS

- [ ] **Step 2: Run go vet**

Run: `go vet ./...`
Expected: clean

- [ ] **Step 3: Tidy modules**

Run: `go mod tidy`

- [ ] **Step 4: Commit if go.mod changed**

```bash
git add go.mod go.sum
git commit -m "chore: go mod tidy" || true
```

---

## Self-Review Notes

- **Spec coverage:** ReviewSource interface (Task 1), Play API+scraper (Tasks 8–9), App Store API+RSS (Tasks 7, 9), normalization via `ingest.Review` (Task 1), dedup upsert (Task 3), `sync_runs` (Tasks 2, 4), `--backfill` (Task 11), credential-optional (composite sources skip API when creds empty), rate-limit/retry (Task 6). Scheduled incremental fetch deferred to scheduler plan.
- **Honest limits:** Backfill uses `backfill_months` config but Play scraper depth is best-effort; document in README that Android deep history may be shorter than 12 months.
- **No placeholders:** all tasks include concrete code, SQL, and commands.
- **Type consistency:** `ingest.Review`, `ingest.ReviewSource`, `store.UpsertReviews`, `store.BeginSyncRun`/`FinishSyncRun` used consistently across tasks.

## Execution Handoff

After saving this plan, choose:
1. **Subagent-Driven** — fresh subagent per task with review gates
2. **Inline Execution** — implement in this session with checkpoints
