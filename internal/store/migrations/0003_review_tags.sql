CREATE TABLE IF NOT EXISTS review_tags (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    review_id   INTEGER NOT NULL REFERENCES reviews(id) ON DELETE CASCADE,
    dimension   TEXT NOT NULL,          -- 'type' | 'theme'
    label       TEXT NOT NULL,
    source      TEXT NOT NULL,          -- 'rule' | 'llm' | 'human'
    confidence  REAL NOT NULL DEFAULT 0,
    detail      TEXT NOT NULL DEFAULT '',
    created_at  TEXT NOT NULL,
    UNIQUE(review_id, dimension, label)
);

CREATE INDEX IF NOT EXISTS idx_review_tags_review ON review_tags(review_id);
CREATE INDEX IF NOT EXISTS idx_review_tags_dim_label ON review_tags(dimension, label);
CREATE INDEX IF NOT EXISTS idx_review_tags_source ON review_tags(source);
