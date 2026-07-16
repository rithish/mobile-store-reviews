CREATE TABLE IF NOT EXISTS trends (
    id                  INTEGER PRIMARY KEY AUTOINCREMENT,
    dimension           TEXT NOT NULL,
    label               TEXT NOT NULL,
    window_days         INTEGER NOT NULL,
    baseline_days       INTEGER NOT NULL,
    baseline_value      REAL NOT NULL,
    current_value       REAL NOT NULL,
    pct_change          REAL NOT NULL,
    z_score             REAL NOT NULL,
    severity            TEXT NOT NULL,   -- 'low' | 'medium' | 'high'
    status              TEXT NOT NULL,   -- 'active' | 'resolved'
    first_detected_at   TEXT NOT NULL,
    last_seen_at        TEXT NOT NULL,
    resolved_at         TEXT,
    UNIQUE(dimension, label, window_days, baseline_days)
);

CREATE INDEX IF NOT EXISTS idx_trends_status ON trends(status);
CREATE INDEX IF NOT EXISTS idx_trends_dim_label ON trends(dimension, label);
