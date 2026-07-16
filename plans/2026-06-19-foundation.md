# Foundation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Stand up a runnable single Go binary with TOML config loading and an embedded SQLite store (WAL mode, versioned migrations, `--install`/`--upgrade`), serving an HTTP health endpoint bound to localhost.

**Architecture:** One Go module. `internal/config` loads a TOML file into a typed struct with defaults. `internal/store` opens SQLite in WAL mode and applies embedded SQL migrations idempotently. `internal/api` exposes an HTTP router with a health handler. `main.go` wires flags (`--install`, `--upgrade`, `--config`) and starts the server. This is the skeleton every later plan (ingestion, tagging, analytics, notify, dashboard) builds on.

**Tech Stack:** Go 1.22+, `github.com/BurntSushi/toml` (config), `modernc.org/sqlite` (pure-Go SQLite driver, no cgo — keeps cross-compilation/single-binary trivial), `database/sql`, Go `embed` for migrations, stdlib `net/http`.

---

## File Structure

- `go.mod` / `go.sum` — module `git.redbus.com/platforms/mobile-store-reviews`, Go 1.22.
- `main.go` — entry point: parse flags, load config, dispatch to install/upgrade/serve.
- `config.toml.sample` — documented sample config committed to the repo.
- `internal/config/config.go` — `Config` struct, `Load(path string) (*Config, error)` with defaults.
- `internal/config/config_test.go` — config loading + defaults tests.
- `internal/store/store.go` — `Store` wrapping `*sql.DB`, `Open(dsn string) (*Store, error)` (WAL pragmas), `Close()`.
- `internal/store/migrate.go` — embedded migrations, `Migrate(ctx) error`, `schema_migrations` tracking.
- `internal/store/migrations/0001_init.sql` — initial schema (`schema_migrations` only for now; review tables come in the ingestion plan).
- `internal/store/store_test.go` — open + WAL pragma + migrate idempotency tests.
- `internal/api/router.go` — `NewRouter(*store.Store) http.Handler`, health handler.
- `internal/api/router_test.go` — health endpoint test.

Each file has one responsibility; later plans add sibling packages (`internal/ingest`, `internal/tagging`, etc.) without modifying these.

---

## Task 1: Initialize Go module and dependencies

**Files:**
- Create: `go.mod`

- [ ] **Step 1: Initialize the module**

Run:
```bash
go mod init git.redbus.com/platforms/mobile-store-reviews
```
Expected: creates `go.mod` with `module git.redbus.com/platforms/mobile-store-reviews` and a `go 1.22` line (or your installed toolchain version).

- [ ] **Step 2: Add dependencies**

Run:
```bash
go get github.com/BurntSushi/toml@latest
go get modernc.org/sqlite@latest
```
Expected: `go.mod` lists both modules; `go.sum` is created.

- [ ] **Step 3: Commit**

```bash
git add go.mod go.sum
git commit -m "chore: initialize go module with toml and sqlite deps"
```

---

## Task 2: Config package with defaults

**Files:**
- Create: `internal/config/config.go`
- Test: `internal/config/config_test.go`

- [ ] **Step 1: Write the failing test**

Create `internal/config/config_test.go`:
```go
package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadAppliesDefaultsWhenFileMissing(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "does-not-exist.toml"))
	if err != nil {
		t.Fatalf("Load returned error for missing file: %v", err)
	}
	if cfg.Server.Address != "127.0.0.1:9000" {
		t.Errorf("default address = %q, want 127.0.0.1:9000", cfg.Server.Address)
	}
	if cfg.Database.Path != "reviews.db" {
		t.Errorf("default db path = %q, want reviews.db", cfg.Database.Path)
	}
}

func TestLoadReadsValuesAndKeepsDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	contents := `
[server]
address = "127.0.0.1:8080"
`
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Server.Address != "127.0.0.1:8080" {
		t.Errorf("address = %q, want 127.0.0.1:8080", cfg.Server.Address)
	}
	if cfg.Database.Path != "reviews.db" {
		t.Errorf("db path = %q, want default reviews.db", cfg.Database.Path)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/config/ -v`
Expected: FAIL — `undefined: Load` / package has no non-test files.

- [ ] **Step 3: Write minimal implementation**

Create `internal/config/config.go`:
```go
package config

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/BurntSushi/toml"
)

// Config is the top-level application configuration.
type Config struct {
	Server   ServerConfig   `toml:"server"`
	Database DatabaseConfig `toml:"database"`
}

type ServerConfig struct {
	Address string `toml:"address"`
}

type DatabaseConfig struct {
	Path string `toml:"path"`
}

func defaults() *Config {
	return &Config{
		Server:   ServerConfig{Address: "127.0.0.1:9000"},
		Database: DatabaseConfig{Path: "reviews.db"},
	}
}

// Load reads configuration from path, layering file values over defaults.
// A missing file is not an error: defaults are returned.
func Load(path string) (*Config, error) {
	cfg := defaults()
	_, err := toml.DecodeFile(path, cfg)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return cfg, nil
		}
		return nil, fmt.Errorf("config: decode %s: %w", path, err)
	}
	return cfg, nil
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/config/ -v`
Expected: PASS (both tests).

- [ ] **Step 5: Commit**

```bash
git add internal/config/
git commit -m "feat: add config package with toml loading and defaults"
```

---

## Task 3: SQLite store with WAL mode

**Files:**
- Create: `internal/store/store.go`
- Test: `internal/store/store_test.go`

- [ ] **Step 1: Write the failing test**

Create `internal/store/store_test.go`:
```go
package store

import (
	"path/filepath"
	"testing"
)

func TestOpenEnablesWAL(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()

	var mode string
	if err := st.DB().QueryRow("PRAGMA journal_mode;").Scan(&mode); err != nil {
		t.Fatalf("query journal_mode: %v", err)
	}
	if mode != "wal" {
		t.Errorf("journal_mode = %q, want wal", mode)
	}
}

func TestOpenPingsSuccessfully(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "ping.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()
	if err := st.DB().Ping(); err != nil {
		t.Errorf("Ping: %v", err)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/store/ -v`
Expected: FAIL — `undefined: Open`.

- [ ] **Step 3: Write minimal implementation**

Create `internal/store/store.go`:
```go
package store

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// Store wraps the SQLite database connection.
type Store struct {
	db *sql.DB
}

// Open opens (creating if needed) the SQLite database at path with WAL mode
// and foreign keys enabled. modernc.org/sqlite registers the "sqlite" driver.
func Open(path string) (*Store, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("store: open %s: %w", path, err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("store: ping %s: %w", path, err)
	}
	// SQLite is single-writer; cap connections to avoid lock churn.
	db.SetMaxOpenConns(1)
	return &Store{db: db}, nil
}

// DB exposes the underlying *sql.DB for queries and migrations.
func (s *Store) DB() *sql.DB { return s.db }

// Close closes the database connection.
func (s *Store) Close() error { return s.db.Close() }
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/store/ -v`
Expected: PASS (both tests).

- [ ] **Step 5: Commit**

```bash
git add internal/store/store.go internal/store/store_test.go
git commit -m "feat: add sqlite store with WAL mode"
```

---

## Task 4: Embedded migrations

**Files:**
- Create: `internal/store/migrations/0001_init.sql`
- Create: `internal/store/migrate.go`
- Test: `internal/store/migrate_test.go`

- [ ] **Step 1: Write the migration SQL**

Create `internal/store/migrations/0001_init.sql`:
```sql
CREATE TABLE IF NOT EXISTS schema_migrations (
    version     INTEGER PRIMARY KEY,
    applied_at  TEXT NOT NULL DEFAULT (datetime('now'))
);
```

- [ ] **Step 2: Write the failing test**

Create `internal/store/migrate_test.go`:
```go
package store

import (
	"context"
	"path/filepath"
	"testing"
)

func TestMigrateAppliesAndIsIdempotent(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "migrate.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()

	ctx := context.Background()
	if err := st.Migrate(ctx); err != nil {
		t.Fatalf("first Migrate: %v", err)
	}
	// Running again must not error (idempotent).
	if err := st.Migrate(ctx); err != nil {
		t.Fatalf("second Migrate: %v", err)
	}

	var count int
	if err := st.DB().QueryRow("SELECT COUNT(*) FROM schema_migrations;").Scan(&count); err != nil {
		t.Fatalf("count migrations: %v", err)
	}
	if count != 1 {
		t.Errorf("applied migrations = %d, want 1", count)
	}
}
```

- [ ] **Step 3: Run test to verify it fails**

Run: `go test ./internal/store/ -run TestMigrate -v`
Expected: FAIL — `st.Migrate undefined`.

- [ ] **Step 4: Write minimal implementation**

Create `internal/store/migrate.go`:
```go
package store

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

type migration struct {
	version int
	name    string
	sql     string
}

func loadMigrations() ([]migration, error) {
	entries, err := fs.ReadDir(migrationFiles, "migrations")
	if err != nil {
		return nil, fmt.Errorf("store: read migrations dir: %w", err)
	}
	var migs []migration
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		// File names look like 0001_init.sql -> version 1.
		prefix := strings.SplitN(e.Name(), "_", 2)[0]
		version, err := strconv.Atoi(prefix)
		if err != nil {
			return nil, fmt.Errorf("store: bad migration name %q: %w", e.Name(), err)
		}
		body, err := fs.ReadFile(migrationFiles, "migrations/"+e.Name())
		if err != nil {
			return nil, fmt.Errorf("store: read migration %q: %w", e.Name(), err)
		}
		migs = append(migs, migration{version: version, name: e.Name(), sql: string(body)})
	}
	sort.Slice(migs, func(i, j int) bool { return migs[i].version < migs[j].version })
	return migs, nil
}

// Migrate applies all pending migrations in version order. It is idempotent:
// already-applied versions are skipped.
func (s *Store) Migrate(ctx context.Context) error {
	migs, err := loadMigrations()
	if err != nil {
		return err
	}

	// The migrations table is created by migration 0001 itself, so create it
	// defensively first to allow tracking from the very first run.
	if _, err := s.db.ExecContext(ctx,
		`CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL DEFAULT (datetime('now')));`,
	); err != nil {
		return fmt.Errorf("store: ensure schema_migrations: %w", err)
	}

	for _, m := range migs {
		var exists int
		if err := s.db.QueryRowContext(ctx,
			"SELECT COUNT(*) FROM schema_migrations WHERE version = ?;", m.version,
		).Scan(&exists); err != nil {
			return fmt.Errorf("store: check migration %d: %w", m.version, err)
		}
		if exists > 0 {
			continue
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("store: begin tx for migration %d: %w", m.version, err)
		}
		if _, err := tx.ExecContext(ctx, m.sql); err != nil {
			tx.Rollback()
			return fmt.Errorf("store: apply migration %d (%s): %w", m.version, m.name, err)
		}
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO schema_migrations (version) VALUES (?);", m.version,
		); err != nil {
			tx.Rollback()
			return fmt.Errorf("store: record migration %d: %w", m.version, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("store: commit migration %d: %w", m.version, err)
		}
	}
	return nil
}
```

- [ ] **Step 5: Run test to verify it passes**

Run: `go test ./internal/store/ -v`
Expected: PASS (all store tests).

- [ ] **Step 6: Commit**

```bash
git add internal/store/migrate.go internal/store/migrate_test.go internal/store/migrations/
git commit -m "feat: add embedded sqlite migrations with idempotent apply"
```

---

## Task 5: HTTP router with health endpoint

**Files:**
- Create: `internal/api/router.go`
- Test: `internal/api/router_test.go`

- [ ] **Step 1: Write the failing test**

Create `internal/api/router_test.go`:
```go
package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthEndpointReturnsOK(t *testing.T) {
	srv := httptest.NewServer(NewRouter())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatalf("GET /api/health: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}
	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["status"] != "ok" {
		t.Errorf("status field = %q, want ok", body["status"])
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/api/ -v`
Expected: FAIL — `undefined: NewRouter`.

- [ ] **Step 3: Write minimal implementation**

Create `internal/api/router.go`:
```go
package api

import (
	"encoding/json"
	"net/http"
)

// NewRouter builds the HTTP handler tree. Later plans add review, trend, and
// dashboard routes here; for now it exposes a health check.
func NewRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", handleHealth)
	return mux
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/api/ -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/api/
git commit -m "feat: add http router with health endpoint"
```

---

## Task 6: Wire main.go with flags

**Files:**
- Create: `main.go`
- Create: `config.toml.sample`

- [ ] **Step 1: Write the sample config**

Create `config.toml.sample`:
```toml
[server]
# Bind address. Defaults to localhost only — do NOT expose publicly until
# authentication is added (see spec section 8).
address = "127.0.0.1:9000"

[database]
# Path to the SQLite database file (created on --install).
path = "reviews.db"
```

- [ ] **Step 2: Write main.go**

Create `main.go`:
```go
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"git.redbus.com/platforms/mobile-store-reviews/internal/api"
	"git.redbus.com/platforms/mobile-store-reviews/internal/config"
	"git.redbus.com/platforms/mobile-store-reviews/internal/store"
)

func main() {
	configPath := flag.String("config", "config.toml", "path to config file")
	install := flag.Bool("install", false, "create the database schema and exit")
	upgrade := flag.Bool("upgrade", false, "apply pending migrations and exit")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	st, err := store.Open(cfg.Database.Path)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer st.Close()

	ctx := context.Background()

	if *install || *upgrade {
		if err := st.Migrate(ctx); err != nil {
			log.Fatalf("migrate: %v", err)
		}
		action := "upgrade"
		if *install {
			action = "install"
		}
		fmt.Printf("%s complete: schema up to date at %s\n", action, cfg.Database.Path)
		return
	}

	// Normal run: ensure schema is current, then serve.
	if err := st.Migrate(ctx); err != nil {
		log.Fatalf("migrate on startup: %v", err)
	}

	handler := api.NewRouter()
	log.Printf("listening on http://%s", cfg.Server.Address)
	if err := http.ListenAndServe(cfg.Server.Address, handler); err != nil {
		log.Fatalf("server: %v", err)
	}
	os.Exit(0)
}
```

- [ ] **Step 3: Build and verify it compiles**

Run: `go build ./...`
Expected: builds with no errors; produces `mobile-store-reviews` binary in the module root when run as `go build -o mobile-store-reviews .`.

- [ ] **Step 4: Verify install command works**

Run:
```bash
go run . --install --config config.toml.sample
```
Expected: prints `install complete: schema up to date at reviews.db` and creates `reviews.db`.

- [ ] **Step 5: Verify health endpoint end to end**

Run in one shell:
```bash
go run . --config config.toml.sample
```
In another:
```bash
curl -s http://127.0.0.1:9000/api/health
```
Expected: `{"status":"ok"}`. Stop the server with Ctrl-C.

- [ ] **Step 6: Add a .gitignore for build artifacts and local DB**

Create `.gitignore`:
```gitignore
/mobile-store-reviews
*.db
*.db-wal
*.db-shm
/config.toml
```

- [ ] **Step 7: Commit**

```bash
git add main.go config.toml.sample .gitignore
git commit -m "feat: wire main with install/upgrade/serve commands"
```

---

## Task 7: Full test + vet gate

**Files:** none (verification only)

- [ ] **Step 1: Run the whole test suite**

Run: `go test ./...`
Expected: all packages PASS (`config`, `store`, `api`).

- [ ] **Step 2: Run go vet**

Run: `go vet ./...`
Expected: no output (clean).

- [ ] **Step 3: Tidy modules**

Run: `go mod tidy`
Expected: `go.mod`/`go.sum` unchanged or trimmed; no errors.

- [ ] **Step 4: Commit any tidy changes**

```bash
git add go.mod go.sum
git commit -m "chore: go mod tidy" || echo "nothing to commit"
```

---

## Self-Review Notes

- **Spec coverage (foundation slice):** single Go binary (Tasks 1,6), embedded SQLite WAL (Task 3), versioned auto-migrations + `--install`/`--upgrade` (Tasks 4,6), `config.toml` with localhost-bound default per the deferred-auth decision (Tasks 2,6), HTTP server serving API (Task 5). Ingestion/tagging/analytics/notify/dashboard tables and routes are intentionally deferred to their own plans.
- **No placeholders:** every step has full code or exact commands with expected output.
- **Type consistency:** `Store.DB()`, `Store.Migrate(ctx)`, `config.Load`, `config.Config.{Server.Address,Database.Path}`, and `api.NewRouter()` are referenced consistently across tasks and `main.go`.
- **Driver note:** `modernc.org/sqlite` registers driver name `"sqlite"` (not `"sqlite3"`); the DSN uses its `_pragma` query syntax for WAL — chosen for pure-Go builds so later cross-platform release binaries need no cgo.
