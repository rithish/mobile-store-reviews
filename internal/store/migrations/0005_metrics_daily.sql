CREATE TABLE IF NOT EXISTS metrics_daily (
    day             TEXT NOT NULL,   -- YYYY-MM-DD (UTC)
    dimension       TEXT NOT NULL,   -- 'total' | 'type' | 'theme' | 'store' | 'rating' | 'app_version' | 'country'
    label           TEXT NOT NULL DEFAULT '',
    review_count    INTEGER NOT NULL,
    avg_rating      REAL,
    PRIMARY KEY (day, dimension, label)
);

CREATE INDEX IF NOT EXISTS idx_metrics_daily_dim_label_day ON metrics_daily(dimension, label, day);
