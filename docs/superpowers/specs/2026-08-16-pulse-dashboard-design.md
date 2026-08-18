# Pulse — React Review-Ops Dashboard

**Date:** 2026-08-16
**Branch:** `feat/pulse-react-dashboard`
**Status:** Approved, ready for implementation planning

## Goal

Replace the existing server-rendered vanilla dashboard in `internal/api/static/` with the
Pulse design — a React + Vite + TypeScript SPA in `web/`, embedded into the Go binary at
build time via the existing `go:embed`. Five screens (Inbox, Overview, Trends, Reports,
Sources), wired to the real JSON API, at the fidelity of the supplied design mock.

This is the repo's own stated roadmap direction ("React/Vite dashboard (current UI is
server-rendered vanilla JS/HTML/CSS)"), not a fork.

## Inputs

- `pulse-dashboard-design.html` — high-fidelity **visual** spec. Read its inline styles and
  handler methods; never import it. It depends on a design-tool runtime that is not present.
- `sample-data.js` — response **shapes only**. Field names differ from the real API; see
  the rename table below.
- `claude-code-implementation-spec.md` — binding rules for build setup, tokens, API
  contract, and reconciliations.

## Decisions taken

| Decision | Choice | Rationale |
|---|---|---|
| Backend scope | Targeted Go changes | Four mock behaviours cannot be reproduced faithfully without them |
| Old vanilla dashboard | Replaced | Repo roadmap direction; git history preserves it |
| Build output | Gitignored | Avoids minified-asset diffs; a tracked `.gitkeep` keeps `go:embed` valid |
| Data layer | TanStack Query | Polling, cache invalidation, and optimistic-rollback come for free |
| Styling | CSS modules + `tokens.css` | Maps 1:1 onto the mock's inline styles; arbitrary px values stay readable |
| Testing | Go table-driven + Vitest on pure functions | Matches repo convention; no browser harness precedent exists here |
| Ask panel | Not built | No backend endpoint exists; explicitly out of v1 scope |
| Auth | Not built | Repo has no auth and binds loopback-only; a fetch-wrapper seam is provided instead |

## Part 1 — Backend changes (Go)

No new migration is required. `reviews.app_version`, `reviews.country`
(`migrations/0002_reviews.sql:9-10`) and the whole `sync_runs` table
(`migrations/0002_reviews.sql:19-28`) already exist.

### 1.1 Review meta fields

`store.ReviewListItem` (`internal/store/dashboard.go`) gains:

```go
AppVersion string `json:"app_version"`
Country    string `json:"country"`
```

`ListReviews` selects `r.app_version, r.country` and scans them. Required by the Inbox
detail meta line (`store · app_version · country`), which is otherwise unbuildable.

### 1.2 Shared filter-clause builder

`ListReviews` and the new `CountReviews` must never disagree about what a filter means.
Extract the WHERE clause and its arguments into one unexported helper in
`internal/store/dashboard.go`:

```go
func reviewFilterClause(f ReviewFilter) (clause string, args []any)
```

Both functions call it. This is the only refactor in this spec; nothing unrelated is touched.

### 1.3 Review count for paging

New `func (s *Store) CountReviews(ctx context.Context, f ReviewFilter) (int, error)` running
`SELECT COUNT(*) FROM reviews r WHERE <shared clause>`.

`GET /api/reviews` response becomes:

```json
{ "reviews": [...], "total": 137 }
```

Adding a key is backward compatible; existing consumers ignore it. This replaces the
implementation spec's `limit+1` workaround and restores the mock's literal
"Showing X–Y of Z" footer.

### 1.4 Multi-theme filter (CSV)

`?theme=payment,search` splits on comma, trims, drops empties, and builds:

```sql
EXISTS (SELECT 1 FROM review_tags tt
        WHERE tt.review_id = r.id AND tt.dimension = 'theme' AND tt.label IN (?, ?))
```

**OR semantics** — a review matches if it carries *any* selected theme. This mirrors the
mock's `r.themes.some(t => filterThemes.includes(t))`. A single theme value behaves exactly
as before, so this is a strict superset of current behaviour. Unknown theme labels are
passed through to the query and simply match nothing; no validation error.

### 1.5 `/api/source` and `/api/sync-status`

Both need config access, so the router constructor changes:

```go
type Options struct {
    AppName           string
    GooglePlayPackage string
    AppStoreSlug      string
    AppStoreID        string
    AppStoreCountry   string
}

func NewRouter(st *store.Store, opts Options) http.Handler
```

Six call sites update: `main.go:151` passes values from `cfg.App`; the five test call sites
in `internal/api/*_test.go` pass `Options{}`.

`GET /api/source` returns the `[app]` block:

```json
{ "app_name": "...", "google_play_package": "...", "app_store_slug": "...",
  "app_store_id": "...", "app_store_country": "..." }
```

`AppConfig` gains one optional key, `name`:

```go
Name string `toml:"name"`
```

Resolution order for the displayed name, first non-empty wins:

1. `app.name` from config.
2. `app_store_slug` with hyphens replaced by spaces and each word title-cased
   (`buslane-bus-tickets` → "Buslane Bus Tickets").
3. `google_play_package` verbatim.

Deriving from the package's last dotted segment is explicitly rejected: the real configured
value `in.redbus.android` would yield "android". `config.toml.sample` gains a commented
`# name = ""` line under `[app]`.

This resolution runs once in `main.go` when building `Options`; `Options.AppName` is always
the already-resolved display name, so the API layer holds no fallback logic.

`GET /api/sync-status` returns the most recent **finished** sync run, via a new
`func (s *Store) LatestSyncRun(ctx context.Context) (SyncRunStatus, bool, error)`:

```sql
SELECT source, finished_at, status FROM sync_runs
WHERE finished_at IS NOT NULL ORDER BY finished_at DESC LIMIT 1;
```

```json
{ "source": "google_play", "finished_at": "2026-08-16T14:56:00Z", "status": "ok" }
```

When no run has finished, the endpoint returns `200` with `{"finished_at": ""}` rather than
`404`; the frontend renders a neutral dot and "Never synced".

### 1.6 Go tests

Table-driven, in the existing style of `internal/api/dashboard_test.go` and
`internal/store/dashboard_test.go`:

- `app_version` / `country` survive the round trip from insert to API JSON.
- `CountReviews` equals `len(ListReviews)` with a large limit, across every filter
  combination: no filter, store only, type only, single theme, multi theme, all combined.
- Multi-theme CSV returns the union, deduplicated — a review carrying both selected themes
  appears exactly once.
- `/api/source` reflects the `Options` passed to `NewRouter`.
- `/api/sync-status` returns the newest finished run, ignores still-running rows, and
  returns the empty-string sentinel on a fresh database.

## Part 2 — Frontend

### 2.1 Build and embed

`web/vite.config.ts`:

- `base: '/'`
- `build.outDir: '../internal/api/static'`
- `build.emptyOutDir: **false**` — see the embed-survival rule below
- `server.proxy`: `/api` → `http://127.0.0.1:9000`

`internal/api/spa.go` is **not modified at all**. It already rewrites any dotless path to
`/`, which is exactly history-mode SPA fallback, and its embed directive stays as-is (see
below).

**Embed survival.** Build output is gitignored, so a fresh clone has an effectively empty
`static/` and `//go:embed static/*` would fail to compile with "no matching files found".
Two rules prevent that:

1. Track `internal/api/static/.gitkeep`. `.gitignore` gains:
   ```
   /internal/api/static/*
   !/internal/api/static/.gitkeep
   ```
2. Set `emptyOutDir: false` and have `make web` delete only the generated artefacts first:
   ```
   rm -rf internal/api/static/assets internal/api/static/index.html
   ```
   This is deliberate rather than relying on Vite's `emptyOutDir` to preserve dotfiles —
   that behaviour is incidental, and a rebuild that silently removed `.gitkeep` would break
   the next clean build in a way that is confusing to diagnose.

The `//go:embed static/*` directive in `spa.go` is **left unchanged**. Verified empirically
against Go 1.25.8: a direct glob match includes dot-prefixed files, so `static/*` matches
`.gitkeep` and the package compiles from a clean checkout. The `.`/`_` exclusion in the
`embed` documentation applies only when a pattern *names a directory* to be walked, which
is not the case here — so no `all:` prefix is needed. Do not "fix" this directive.

With no build present, `internal/api/static/` contains only `.gitkeep` and no
`index.html`, so `http.FileServer` serves a `200` directory listing at `/` rather than a
`404` — there is no `index.html` for it to 404 against. That is not a useful signal by
itself, but `make build` always runs the Vite build (via `make web`) before `go build`,
so this unbuilt state is only reachable by invoking a bare `go build` directly.

A `Makefile` provides `make web`, `make build`, and `make test`.

The three current vanilla files (`index.html`, `style.css`, `app.js`) are deleted in the
same commit that adds the Vite config, with the deletion noted in the commit message.

### 2.2 Structure

```
web/
  vite.config.ts
  package.json  tsconfig.json  index.html
  src/
    main.tsx
    App.tsx                    router: /overview /inbox /trends /reports /sources; / → /inbox
    api/
      client.ts                the single fetch wrapper — sole auth seam
      types.ts                 types mirroring the Go structs
      hooks.ts                 TanStack Query hooks
    theme/
      tokens.css               design tokens, Inter, global tabular-nums
    lib/
      transforms.ts            metrics pivots (pure)
      format.ts                relTime, themeLabel, sentiment, stars, badges (pure)
    components/
      NavRail  Chip  Badge  Stars  SeverityPill  SentimentPill
      Skeleton  ErrorState  EmptyState
    screens/
      Inbox  Overview  Trends  Reports  Sources
```

### 2.3 Design tokens

`theme/tokens.css` carries the implementation spec's §3 block verbatim as CSS custom
properties. Inter 400/500/600/700, `font-variant-numeric: tabular-nums` globally.
Type scale: page title 17/700, KPI value 26/700, card title 13–14.5/600–700, body
12.5–14.5/400, meta 11–12. Radius: cards 10–12, chips 6. Shadow
`0 4px 16px rgba(0,0,0,0.04–0.06)` reserved for popovers and the inline tag editor.
Spacing on a 4/8 system.

The colour maps — `typeChipStyle`, `severityStyle`, `deriveSentiment`, `storeBadge`,
`provenanceDot` — are transcribed hex-for-hex from the mock's helper methods into
`format.ts`. They are not re-derived or approximated.

### 2.4 Data layer

`api/client.ts` exposes one `request<T>(path, init)` used by every call. It sets JSON
headers, throws a typed `ApiError` carrying status and the server's `error` string, and is
the single place a future auth header or interceptor lands.

`api/hooks.ts` wraps each endpoint in a TanStack Query hook. `useOverview` and
`useTrends('active')` set `refetchInterval: 45_000`. Everything else is on-demand.

Field mapping from the mock's sample data to the wire format:

| Mock | API |
|---|---|
| `source` | `store` |
| `ts` | `created_at` |
| `appVersion` | `app_version` |
| `provenance` | `type_source` (`llm` renders as "AI") |
| `totalReviews` / `avgRating` / `activeSpikes` / `last7d` | `total_reviews` / `avg_rating` / `active_spikes` / `reviews_last_7d` |
| `pctChange` / `zScore` / `firstDetected` / `lastSeen` | `pct_change` / `z_score` / `first_detected_at` / `last_seen_at` |

`llm → "AI"` happens in `format.ts` only. The wire value is never rewritten in cache or
request bodies.

### 2.5 Overview transforms

From `GET /api/metrics/daily`, per implementation spec §6:

- **Volume (14 bars):** `dimension=total`, `label=''`, sort by `day` ascending, take the
  last 14, y = `review_count`.
- **Rating trend (0–5 scale):** same rows, y = `avg_rating`. This is the all-reviews daily
  average and is deliberately independent of the Inbox store filter.
- **Theme mix:** `dimension=theme`, group by `label`, sum `review_count`, sort descending.
- **Type mix:** `dimension=type`, group by `label`, sum.
- **Store split:** `dimension=store`, sum by `label`, convert to percentages.
- **KPI cards:** straight from `/api/overview`.
- **Active-spikes strip:** `/api/trends?status=active`.

Note `ListMetricsDailyFiltered` orders `day DESC` when a limit is supplied, so transforms
sort by `day` themselves rather than trusting arrival order.

### 2.6 Screens

**Inbox (flagship).** Three panes: list 360px / detail flex with `min-width: 380px` /
related 280px, inside a wrapper with `overflow-x: auto` so panes keep their minimums and
scroll horizontally down to ~1024px instead of crushing.

- *Left:* source toggle, type toggle, multi-select theme chips — all writing server query
  params, all resetting `offset` to 0. List grouped Today / Yesterday / Older. Each row:
  store monogram, stars, relative time, bold title, one-line truncated snippet, type chip +
  up to 2 theme chips with `+N` overflow, provenance dot (human teal, llm mid-grey, rule
  pale). Footer: "Showing X–Y of Z" from the real `total`, with Prev/Next.
- *Center:* stars + sentiment pill ("Positive · derived from rating"), title, meta line
  `store · app_version · country`, full body, then Tags with a **Correct** button that swaps
  in the inline editor — type single-select, themes multi-select, Cancel / Save.
- *Right:* up to 5 related reviews sharing the selected review's type or any theme, computed
  client-side over the loaded page. Acceptable here because it is explicitly "related",
  not a filter, so incompleteness is not a correctness bug.
- *States:* skeleton, error + Retry, and two distinct empties — "No reviews match these
  filters" when any filter is active, "No reviews yet — run a sync" when the unfiltered
  total is zero.

**Overview.** 4 KPI cards, then the two chart rows, then the active-spikes strip.

**Trends.** Active/Resolved toggle. Cards show label + dimension, severity pill,
`pct_change`, `z_score`, and `first_detected_at → last_seen_at`. Clicking expands in place
to reveal a severity-coloured sparkline derived from
`/api/metrics/daily?dimension={t.dimension}` filtered to `t.label`, taking the last
`window_days` rows. One metrics query is fetched per screen and shared across all cards —
never one fetch per card. No `note` field exists in the API, so none is rendered.

**Reports.** Left history list at 260px from `/api/reports`. Right pane renders `html_body`
from `/api/reports/{id}` inside a styled container. "Download CSV" downloads the real
`csv_body` as a Blob — no client-side CSV reconstruction.

**Sources.** Single read-only card: app monogram and name, Google Play and App Store
identifiers from `/api/source`, freshness dot from `/api/sync-status`, and the note
"Managed via config.toml — no connect/disconnect controls in v1." No connect, disconnect,
or token-status UI.

**Ask.** Not built.

### 2.7 Tag correction

`PUT /api/reviews/{id}/tags` with `{ type, themes }`. TanStack Query mutation:

1. `onMutate` — cancel in-flight review queries, snapshot the cache, optimistically set the
   review's `type`, `themes`, and `type_source: 'human'`.
2. `onError` — restore the snapshot and surface an inline error next to the editor.
3. `onSettled` — invalidate the reviews query.

Human tags are permanent ground truth in the backend; `--retag` never overwrites them.

### 2.8 Global layout

Collapsible left icon rail: 64px collapsed, 188px expanded, toggled by a chevron at the
bottom with `transform: rotate(180deg)` when expanded and a 0.16s transition. Items:
Overview, Inbox, Trends, Reports, Sources, Settings. Settings is a static icon with no
screen, matching the mock. The Ask item is omitted entirely. Active item: teal icon on an
`rgba(15,118,110,0.10)` pill. Rail state is local UI state, not persisted.

Slim 56px top bar: screen title, contextual subtitle (active filter count on Inbox,
"last N days" elsewhere), and a "Synced N minutes ago" indicator fed by `/api/sync-status`.

Desktop-first, designed at 1280px, verified down to ~1024px.

### 2.9 Frontend tests

Vitest over the pure functions only:

- `transforms.ts` — each pivot in §2.5, including empty input and out-of-order days.
- `format.ts` — `relTime` boundaries (under 1h, under 24h, day rounding), sentiment
  thresholds at ratings 1–5, star rendering, `themeLabel` underscore expansion,
  `llm → "AI"` mapping.

No component or E2E tests. The repo has no browser harness and introducing one is out of
scope for this change.

## Assets

No image assets. Every icon is a minimal inline SVG built from rects, circles, and
polylines — no icon font or library.

## Out of scope

- The Ask conversational panel (no backend endpoint exists).
- Any source connect / disconnect / token-status UI.
- Authentication or a login screen.
- A structured JSON report-detail endpoint. Reports render `html_body` in v1.
- An in-process scheduler, and any other roadmap item not named above.

## Verification

Implementation is complete when all of the following pass and have been observed:

1. `go test ./...` passes, including the new store and API tests.
2. `npm run test` in `web/` passes.
3. `make web` writes hashed assets and `index.html` into `internal/api/static/` and leaves
   `.gitkeep` in place.
4. `go build ./...` succeeds afterwards, embedding those assets.
5. **Clean-checkout compile:** `git stash -u` does not exercise this — build output is
   gitignored, not untracked-but-unignored, so `-u` leaves it in place and proves nothing.
   Verify instead by removing the generated artefacts directly:
   ```
   rm -rf internal/api/static/assets internal/api/static/index.html
   ls -a internal/api/static/     # only .gitkeep remains
   go build ./...                  # must still succeed
   make web                        # restore
   ```
6. `git status` is clean after a build — no generated asset appears as untracked or
   modified.
7. The running binary serves the SPA at `/`, deep links such as `/trends` resolve through
   the `spa.go` fallback, and every screen renders against real API data.
