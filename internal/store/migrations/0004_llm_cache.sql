CREATE TABLE IF NOT EXISTS llm_cache (
    text_hash   TEXT PRIMARY KEY,
    model       TEXT NOT NULL,
    type        TEXT NOT NULL,
    themes      TEXT NOT NULL DEFAULT '',  -- comma-separated labels
    confidence  REAL NOT NULL DEFAULT 0,
    created_at  TEXT NOT NULL
);
