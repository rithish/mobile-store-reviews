# Mobile Store Reviews — Design Spec

**Date:** 2026-06-19
**Status:** Approved (design phase)
**Repo:** `rb-mobile-store-reviews`

## 1. Overview

A self-hostable product utility that ingests user reviews for a single redBus
app from **Google Play** and the **Apple App Store**, tags each review by
**type** (bug / feature / issue / other) and **theme(s)** (payment, login,
search, etc.), and runs **trend/spike analytics** on top (e.g. "payment issues
have been rising over the past few days"). Insights are surfaced through a web
dashboard, proactive alerts, and scheduled digests.

The tool is designed to be **open-sourced**, so it ships as a **single Go
binary** (listmonk-style) with an **embedded React frontend** and an
**embedded SQLite** database — runnable by people with minimal technical
knowledge.

### Primary users

- **Product / engineering** — triage reviews, spot regressions, prioritize
  fixes (operational review queue + spike alerts).
- **Leadership / analytics** — trend visibility via dashboard and scheduled
  reports.

### Goals

- One-artifact distribution: drop the binary, run it, open the dashboard.
- Works with **zero credentials** (scraper-only ingestion, rules-only tagging),
  with optional upgrades (store APIs, cloud LLM).
- Directly queryable datastore (SQLite) as a first-class feature.

### Non-goals (v1)

- Multiple apps / configurable arbitrary app lists (single redBus app only).
- Authentication / multi-user / roles (deferred — see §8).
- Horizontal scaling / external workers (single in-process binary).

## 2. Architecture & Distribution

A **single Go binary** contains everything:

- **HTTP server** serving both the JSON API and the embedded React SPA
  (frontend build baked in via Go's `embed` package).
- **Embedded SQLite** database — one `.db` file beside the binary. Schema is
  created/migrated automatically on startup and via explicit commands. Runs in
  **WAL mode** so external tools can read the file while the app writes.
- **In-process scheduler** (`robfig/cron`-style) running the periodic pipeline
  (ingest → tag → analyze → alert). No external cron, no separate worker.
- **Single `config.toml`** for all configuration, with sensible defaults so it
  runs with almost no config. A separate editable `rules.toml` holds tagging
  rules.

### Commands / flags

- `--install` — create schema on a fresh DB.
- `--upgrade` — run pending migrations.
- `--backfill` — one-off historical import (see §3), kept separate so it never
  competes with live serving.
- `--retag` — re-run tagging stages 1–2 over existing reviews without touching
  human-confirmed tags (see §4).

### Distribution

- Prebuilt binaries per OS/arch via GitHub Releases.
- Optional `docker-compose.yml` for those who prefer containers.
- Run experience: drop the binary, run it, open `http://localhost:9000`.

### Module layout (one Go module)

```
rb-mobile-store-reviews/
  main.go              # entry, flags (--install/--upgrade/--backfill/--retag)
  config.toml.sample
  rules.toml.sample
  internal/
    ingest/            # ReviewSource interface, play/, appstore/ (api + scraper)
    tagging/           # rules engine, llm classifier, correction handling
    analytics/         # aggregation + spike detection
    notify/            # googlechat + email, report generation
    store/             # SQLite access, migrations (embedded), models
    api/               # HTTP handlers, router
    auth/              # AuthProvider seam (no-op in v1)
    scheduler/         # cron wiring
  web/                 # React app (built assets embedded via go:embed)
  migrations/          # versioned SQL
  testdata/            # recorded fixtures, golden sets
  docs/                # README sections incl. "Querying the DB directly"
  docker-compose.yml
```

## 3. Data Ingestion

Two source adapters behind a common `ReviewSource` interface so the rest of the
pipeline is source-agnostic.

### Google Play

- **Primary:** Google Play Developer API (`reviews.list`) using a
  service-account JSON key. **Constraint:** returns only ~last 7 days, owned
  apps only — good for ongoing sync, **cannot** supply deep history.
- **Fallback / history:** scraper over public Play Store review pages (same
  approach as `google-play-scraper` libraries) for breadth and history.

### Apple App Store

- **Primary:** App Store Connect API (Customer Reviews) using issuer ID + key
  ID + `.p8`. Per-territory.
- **Fallback:** public RSS customer-reviews feed and/or page scraping across
  storefronts.

### Backfill (target ~12 months)

- `--backfill` pulls as far back as each source allows.
- **Honest limits (documented):** iOS can often reach many months via
  RSS/scraping; Android deep history is limited because the API window is tiny
  and only scraping extends it. We collect what is reliably available and
  document the limitation rather than promise a guaranteed full year on both.

### Sync mechanics

- Scheduled incremental fetch (cadence from `config.toml`, default hourly).
- **Dedup / idempotency:** stable unique key (`store` + store review ID);
  re-fetches upsert (edited reviews update, no duplicates).
- **Normalization** to a common shape: `store`, `review_id`, `author`,
  `rating`, `title`, `body`, `app_version`, `country`, `created_at`,
  `fetched_at`.
- **Resilience:** rate-limiting, retries with backoff, a `sync_runs` log
  (what ran, when, counts, errors).
- **Credential-optional:** with no API credentials, ingestion runs in
  scraper-only mode automatically.

## 4. Tagging (rules → LLM → human correction)

Two tag dimensions per review:

1. **Type** (single-value): `bug`, `feature`, `issue`, `other`/`praise`.
2. **Theme(s)** (multi-value): `payment`, `login/auth`, `search`,
   `booking/checkout`, `refund/cancellation`, `performance`, `ui/ux`,
   `notifications`, … This powers the theme-level trend analytics.

Positive/neutral reviews are still tagged (e.g. `other` + optional theme) so
trends have a complete denominator.

### Stage 1 — Rules engine (always on)

- Keyword/regex rules in editable `rules.toml` mapping phrases → type and/or
  themes (e.g. `payment|upi|card declined|transaction failed` → theme
  `payment`; `crash|force close|anr` → type `bug`).
- High-confidence matches tagged directly; tag records `source = rule` + which
  rule fired.

### Stage 2 — LLM classifier (opt-in)

- Invoked only when an LLM key is configured **and** the review is
  unresolved/low-confidence after rules — keeps cost down, allows full
  rules-only operation.
- Single structured prompt returns JSON `{type, themes[], confidence}`
  constrained to the known label set.
- Batched calls; results cached by review text hash (no re-billing). Tags
  record `source = llm` + model + confidence.

### Stage 3 — Human correction (dashboard)

- Any tag can be overridden in the review queue. Overrides record
  `source = human`, are immutable to automated re-tagging, and are ground truth.
- Corrections are stored to later seed/improve rules and serve as an eval set.

### Tag data model

- `review_tags`: links a review to (dimension, label, source, confidence,
  rule_id/model, created_at). One review → one type + multiple themes, with full
  provenance.

### Re-tagging

- `--retag` re-runs stages 1–2 over existing reviews without touching
  human-confirmed tags.

## 5. Analytics & Trend/Spike Detection

Runs as a scheduled job after each ingest+tag cycle; writes precomputed results
to the DB so the dashboard, alerts, and external SQL all read the same numbers.

### Aggregation

- Reviews bucketed by **day** (rollups to week/month) across dimensions:
  `type`, `theme`, `store`, `rating`, `app_version`, `country`.
- Stored in `metrics_daily` (date, dimension, label, count, avg_rating).

### Spike detection

- For each theme/type series, compare a **recent window** (default 7 days)
  against a **baseline** (default trailing 28 days).
- Flag using two complementary signals:
  - **Relative change** — recent daily average ≥ X% above baseline (default
    50%).
  - **Statistical anomaly** — z-score / robust MAD-based deviation (default
    z ≥ 2) to catch spikes on noisy low-volume themes and avoid false alarms.
- Track **rate (share of reviews)** as the **primary** signal, with raw-count
  rise as secondary — so a spike means "payment is a bigger slice than usual,"
  not just more reviews overall.
- **Volume floor** (default ≥ 5 reviews in window) suppresses noise on tiny
  themes.
- Each spike written to `trends`: dimension, label, window, baseline value,
  current value, % change, score, severity, first_detected_at, status
  (active/resolved) — a deduplicated, stateful record so an ongoing spike isn't
  re-flagged every run.

### Tunable defaults (`config.toml`)

- recent window 7d, baseline 28d, relative threshold 50%, z ≥ 2, volume floor 5,
  rate-based primary signal.

## 6. Alerts, Scheduled Reports & Dashboard

### Alerts (product/eng — proactive)

- Fired by `notify/` when a **new `active` trend** is written. **Once per
  spike** (keyed off `trends` status); a resolved-then-recurring spike alerts
  again.
- **Channel:** **Google Chat** incoming webhook (posts a Chat card with what
  spiked, % change + severity, window vs. baseline, a dashboard deep link, and
  2–3 example review snippets). **Email (SMTP)** as an optional second channel.
  Both configured in `config.toml`, both optional — none configured → visible in
  dashboard only.
- **Controls:** per-channel on/off, severity threshold, quiet/cooldown to
  prevent flapping spam.

### Scheduled reports (leadership — periodic)

- Scheduled job (default weekly) generates a digest: top themes by volume,
  biggest risers/fallers vs. prior period, average rating trend, store/version
  breakdown, notable example reviews.
- **Format:** HTML email (renders everywhere), optional CSV attachment for
  analysts. Delivered to a configured recipient list; also viewable as a
  dashboard page and retrievable via API. Template-driven.

### Dashboard (embedded React SPA)

- **Overview:** headline KPIs (total reviews, avg rating, active spikes),
  "what's rising" panel, rating-over-time and theme-over-time charts.
- **Review explorer:** searchable/filterable table (type, theme, store, rating,
  version, country, date, tag-source) with inline tag correction (Stage 3).
- **Trends view:** each spike with series chart, baseline vs. current, and the
  driving reviews.
- **Reports view:** browse current/past digests.
- **Settings (lightweight):** view config/schedules, trigger manual
  sync/retag, edit rules — so non-technical users avoid config files for
  everyday actions.

## 7. Querying the Database Directly (first-class feature)

The datastore is a single SQLite file (e.g. `reviews.db`) that can be queried
independently of the running app:

- **`sqlite3` CLI**, GUI tools (DB Browser, TablePlus, DBeaver, DataGrip), any
  language (Python `sqlite3`/pandas, R), and BI tools (Metabase, Superset).
- **WAL mode** lets external readers query safely while the app writes.
- **Stable, documented schema** treated as a semi-public interface
  (`reviews`, `review_tags`, `metrics_daily`, `trends`, `sync_runs`); changed
  only through versioned migrations.
- **Read-only recommendation** for external tools
  (`file:reviews.db?mode=ro`).
- README includes a "Querying the database directly" section with example
  queries.

## 8. Authentication (deferred)

- **v1 ships without authentication.** The server **binds to
  `127.0.0.1`/localhost** by default; documentation warns that network exposure
  should wait for auth or sit behind a reverse proxy / SSO gateway.
- A clean **`AuthProvider` seam** is left in `internal/auth/` so SSO (the
  redBus **SSO API**) or a local-admin fallback can be added later without
  reworking API/handlers.
- Notes for the future SSO API integration (to revisit): flow type
  (redirect+token-validate vs. credential proxy vs. gateway header), and the
  response shape (user identifier/email, optional group/role info).

## 9. Testing Strategy

- **Unit tests** for highest-risk pure logic:
  - **Rules engine** — review text → expected type/themes.
  - **Spike detection** — synthetic series → correct flagging at thresholds,
    noise suppressed (thorough, it's the analytical heart).
  - **Normalization & dedup** — payloads map to common shape; re-fetch upserts
    without duplicates.
- **Adapter tests with recorded fixtures** — store API/RSS/HTML saved as
  fixtures; parsing tested without live network; refreshing fixtures catches
  scraper breakage.
- **LLM classifier** — mocked client returning canned JSON, plus a small
  golden-set eval for prompt sanity. No live API calls.
- **Storage/migrations** — run against a temp SQLite file; verify schema + WAL.
- **API handler tests** — table-driven against in-memory/temp DB.
- **E2E smoke test** — seed fixtures → run pipeline (ingest→tag→analyze) →
  assert dashboard API returns expected metrics/trends.

## 10. Tooling

- Go modules, `golangci-lint`, `go test ./...`.
- React built with Vite, embedded at build time via `go:embed`.
- `Makefile`/build script: build frontend → bundle binary.
- GitHub Actions: test + cross-platform release builds.

## 11. Key Decisions Log

| Decision | Choice |
| --- | --- |
| Users | Product/eng (triage) + leadership (trends) |
| Scope | Single redBus app, Android + iOS |
| Language / distribution | Go single binary, embedded React (listmonk-style) |
| Database | Embedded SQLite (WAL), directly queryable |
| Ingestion | Store APIs primary, scraping fallback; credential-optional |
| History | ~12 months backfill (Android deep history limited) |
| Tagging | Hybrid: rules → opt-in LLM → human correction |
| Type vs theme | Type single-value; themes multi-value |
| Spike signal | Rate-based primary, count secondary; relative + z-score |
| Alerts | Google Chat webhook + optional email |
| Reports | Weekly HTML email digest + optional CSV |
| Auth | Deferred; localhost-bound v1; pluggable `AuthProvider` seam |
