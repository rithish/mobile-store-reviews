# Analytics Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Precompute daily review metrics and detect type/theme spikes (rate-based + robust z-score), persisting results to `metrics_daily` and `trends`, with `--analyze` CLI and read API endpoints.

**Architecture:** `internal/analytics` owns spike detection (pure Go) and a `Service` orchestrator. `internal/store` rebuilds `metrics_daily` from `reviews` + `review_tags` (human > llm > rule) and syncs deduplicated `trends` records (active/resolved state machine). Configured via `[analytics]` in `config.toml`. Notify/dashboard plans consume these tables later.

**Tech Stack:** Go stdlib (`math`, `sort`, `database/sql`), `modernc.org/sqlite` (existing).

**Prerequisite:** Tagging complete (`review_tags`, `--tag`/`--retag`).

---

## File Structure

- `internal/store/migrations/0005_metrics_daily.sql`
- `internal/store/migrations/0006_trends.sql`
- `internal/analytics/models.go` — metric/trend types
- `internal/analytics/spike.go` — `DetectSpikes`, `BuildSpikeInputs`
- `internal/analytics/service.go` — `Service.Analyze`
- `internal/analytics/factory/factory.go` — wire from config
- `internal/store/metrics.go` — rebuild + list + trend sync
- `internal/config/config.go` — `[analytics]` section
- `main.go` — `--analyze`
- `internal/api/router.go` — `GET /api/metrics/daily`, `GET /api/trends`

---

## Tasks (implemented)

1. Migrations `metrics_daily` + `trends`
2. Daily aggregation SQL (total, type, theme, store, rating, app_version, country)
3. Spike detection with spec defaults (7d recent, 28d baseline, 50% relative, z≥2, floor 5)
4. Trend state machine (active/resolved dedup)
5. Config, `--analyze`, API routes
6. Unit tests for spike logic + store integration

---

## Usage

```bash
go run . --analyze --config config.toml
curl 'http://127.0.0.1:9000/api/trends?status=active'
curl 'http://127.0.0.1:9000/api/metrics/daily?dimension=theme&limit=20'
```

**Next plan:** Notify (Google Chat alerts on new active trends) + Dashboard (React SPA).
