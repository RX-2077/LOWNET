-- LOWNET SQLite Schema

CREATE TABLE IF NOT EXISTS cache_entries (
    key TEXT PRIMARY KEY,
    url TEXT NOT NULL,
    method TEXT NOT NULL,
    status_code INTEGER NOT NULL,
    headers TEXT NOT NULL,          -- JSON encoded
    body_path TEXT NOT NULL,        -- filesystem path to body blob
    size_bytes INTEGER NOT NULL,
    original_size INTEGER NOT NULL, -- pre-compression size
    cached_at INTEGER NOT NULL,     -- unix timestamp
    expires_at INTEGER NOT NULL,    -- unix timestamp
    last_accessed INTEGER NOT NULL, -- for LRU eviction
    hit_count INTEGER DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_cache_expires ON cache_entries(expires_at);
CREATE INDEX IF NOT EXISTS idx_cache_lru ON cache_entries(last_accessed ASC);

CREATE TABLE IF NOT EXISTS request_log (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    ts INTEGER NOT NULL,
    host TEXT NOT NULL,
    url TEXT NOT NULL,
    method TEXT NOT NULL,
    status INTEGER,
    outcome TEXT NOT NULL,          -- 'cache_hit' | 'blocked' | 'proxied'
    bytes_upstream INTEGER DEFAULT 0,
    bytes_saved INTEGER DEFAULT 0,
    latency_ms INTEGER DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_log_ts ON request_log(ts);
CREATE INDEX IF NOT EXISTS idx_log_outcome ON request_log(outcome);

CREATE TABLE IF NOT EXISTS hourly_stats (
    hour INTEGER PRIMARY KEY,      -- unix timestamp truncated to hour
    requests_total INTEGER DEFAULT 0,
    requests_blocked INTEGER DEFAULT 0,
    requests_cached INTEGER DEFAULT 0,
    bytes_upstream INTEGER DEFAULT 0,
    bytes_saved INTEGER DEFAULT 0
);
