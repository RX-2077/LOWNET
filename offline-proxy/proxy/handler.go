package proxy

import (
	"net/http"

	"offline-proxy/analytics"
)

// CachedResponse represents a response served from cache.
type CachedResponse struct {
	StatusCode int
	Header     http.Header
	Body       []byte
}

// PipelineHooks connects the proxy core to cache and analytics modules.
// All hooks are optional — nil hooks are safely skipped.
type PipelineHooks struct {
	// ShouldBlock returns true if the given host should be blocked.
	ShouldBlock func(host string) bool

	// CacheLookup checks the cache for a stored response.
	// Returns nil if not cached.
	CacheLookup func(req *http.Request) (*CachedResponse, bool)

	// CacheStore saves a response into the cache.
	CacheStore func(req *http.Request, resp *http.Response, bodyBytes []byte)

	// LogRequest records a request for analytics.
	LogRequest func(entry analytics.LogEntry)
}
