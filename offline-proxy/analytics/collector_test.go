package analytics

import (
	"testing"
	"time"
)

func TestCollectorRecord(t *testing.T) {
	// Use in-memory SQLite for testing
	c, err := NewCollector(":memory:", 60)
	if err != nil {
		t.Fatalf("NewCollector failed: %v", err)
	}
	defer c.Close()

	c.Record(LogEntry{
		Timestamp: time.Now().Unix(),
		Host:      "example.com",
		URL:       "http://example.com/",
		Method:    "GET",
		Status:    200,
		Outcome:   "proxied",
		BytesUpstream: 1000,
	})

	c.Record(LogEntry{
		Timestamp: time.Now().Unix(),
		Host:      "doubleclick.net",
		URL:       "http://doubleclick.net/ad",
		Method:    "GET",
		Status:    204,
		Outcome:   "blocked",
		BytesSaved: 500,
	})

	c.Record(LogEntry{
		Timestamp: time.Now().Unix(),
		Host:      "example.com",
		URL:       "http://example.com/",
		Method:    "GET",
		Status:    200,
		Outcome:   "cache_hit",
		BytesSaved: 1000,
	})

	summary := c.GetSummary()

	if summary.TotalRequests != 3 {
		t.Errorf("TotalRequests = %d, want 3", summary.TotalRequests)
	}
	if summary.BlockedRequests != 1 {
		t.Errorf("BlockedRequests = %d, want 1", summary.BlockedRequests)
	}
	if summary.CachedRequests != 1 {
		t.Errorf("CachedRequests = %d, want 1", summary.CachedRequests)
	}
	if summary.ProxiedRequests != 1 {
		t.Errorf("ProxiedRequests = %d, want 1", summary.ProxiedRequests)
	}
	if summary.BytesSaved != 1500 {
		t.Errorf("BytesSaved = %d, want 1500", summary.BytesSaved)
	}
}
