# Dashboard Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan.

**Goal:** Embedded web UI at `/` showing KPIs, active spikes, and recent reviews — backed by JSON API, single-binary via `go:embed`.

**Architecture:** `internal/api/static/` holds the v1 dashboard (HTML/CSS/JS embedded). API adds `GET /api/overview` and `GET /api/reviews`. Router serves API routes first, then SPA static files. Future: migrate `web/` to Vite+React per spec.

**Prerequisite:** Analytics + trends populated (`--analyze`).

---

## Implemented (v1 + v2)

- `GET /api/overview` — total reviews, avg rating, active spikes, last-7d volume
- `GET /api/reviews?limit=&offset=&store=&type=&theme=` — filtered review explorer
- Embedded dashboard at `http://127.0.0.1:9000/`
- **Pages:** Overview (KPIs + rating chart), `/trends` (spike detail + examples), `/reviews` (filters + pagination)
- **`--pipeline`** — sync → tag → analyze → notify in one command

## Usage

```bash
go run . --config config.toml
go run . --pipeline --config config.toml   # full cron-style run
# open http://127.0.0.1:9000  or  http://127.0.0.1:9000/trends
```

## Deferred

- React + Vite build pipeline (`web/`)
- Charts (rating/theme over time)
- Review filters, tag correction UI
- `/trends` dedicated page (deep link from Chat alerts)

**Next:** Scheduled reports (weekly digest) or React migration.
