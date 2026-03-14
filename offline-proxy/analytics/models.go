package analytics

// LogEntry represents a single proxied request for logging.
type LogEntry struct {
	Timestamp     int64  `json:"timestamp"`
	Host          string `json:"host"`
	URL           string `json:"url"`
	Method        string `json:"method"`
	Status        int    `json:"status"`
	Outcome       string `json:"outcome"` // "cache_hit" | "blocked" | "proxied"
	BytesUpstream int64  `json:"bytes_upstream"`
	BytesSaved    int64  `json:"bytes_saved"`
	LatencyMs     int64  `json:"latency_ms"`
}

// HourlyStat holds aggregated stats per hour.
type HourlyStat struct {
	Hour            int64 `json:"hour"`
	RequestsTotal   int   `json:"requests_total"`
	RequestsBlocked int   `json:"requests_blocked"`
	RequestsCached  int   `json:"requests_cached"`
	BytesUpstream   int64 `json:"bytes_upstream"`
	BytesSaved      int64 `json:"bytes_saved"`
}

// Summary holds overall session statistics for the dashboard.
type Summary struct {
	TotalRequests   int64   `json:"total_requests"`
	BlockedRequests int64   `json:"blocked_requests"`
	CachedRequests  int64   `json:"cached_requests"`
	ProxiedRequests int64   `json:"proxied_requests"`
	BytesUpstream   int64   `json:"bytes_upstream"`
	BytesSaved      int64   `json:"bytes_saved"`
	BlockRate       float64 `json:"block_rate"`
	CacheHitRate    float64 `json:"cache_hit_rate"`
}
