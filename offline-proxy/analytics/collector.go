package analytics

import (
	"database/sql"
	"log"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

// Collector buffers log entries and batch-writes them to SQLite.
type Collector struct {
	mu       sync.Mutex
	db       *sql.DB
	buffer   []LogEntry
	interval time.Duration
	stopCh   chan struct{}

	// In-memory counters for fast summary access
	totalRequests   int64
	blockedRequests int64
	cachedRequests  int64
	proxiedRequests int64
	bytesUpstream   int64
	bytesSaved      int64
}

// NewCollector creates a new analytics collector.
func NewCollector(dbPath string, batchIntervalSec int) (*Collector, error) {
	db, err := sql.Open("sqlite", dbPath+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}

	// Create tables
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS request_log (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			ts INTEGER NOT NULL,
			host TEXT NOT NULL,
			url TEXT NOT NULL,
			method TEXT NOT NULL,
			status INTEGER,
			outcome TEXT NOT NULL,
			bytes_upstream INTEGER DEFAULT 0,
			bytes_saved INTEGER DEFAULT 0,
			latency_ms INTEGER DEFAULT 0
		);
		CREATE TABLE IF NOT EXISTS hourly_stats (
			hour INTEGER PRIMARY KEY,
			requests_total INTEGER DEFAULT 0,
			requests_blocked INTEGER DEFAULT 0,
			requests_cached INTEGER DEFAULT 0,
			bytes_upstream INTEGER DEFAULT 0,
			bytes_saved INTEGER DEFAULT 0
		);
		CREATE INDEX IF NOT EXISTS idx_log_ts ON request_log(ts);
	`)
	if err != nil {
		return nil, err
	}

	c := &Collector{
		db:       db,
		buffer:   make([]LogEntry, 0, 100),
		interval: time.Duration(batchIntervalSec) * time.Second,
		stopCh:   make(chan struct{}),
	}

	go c.flushLoop()
	log.Printf("[analytics] collector started (batch interval: %ds)", batchIntervalSec)
	return c, nil
}

// Record adds a log entry to the buffer (non-blocking).
func (c *Collector) Record(entry LogEntry) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.buffer = append(c.buffer, entry)

	// Update in-memory counters
	c.totalRequests++
	c.bytesUpstream += entry.BytesUpstream
	c.bytesSaved += entry.BytesSaved

	switch entry.Outcome {
	case "blocked":
		c.blockedRequests++
	case "cache_hit":
		c.cachedRequests++
	case "proxied":
		c.proxiedRequests++
	}
}

// GetSummary returns current session statistics.
func (c *Collector) GetSummary() Summary {
	c.mu.Lock()
	defer c.mu.Unlock()

	s := Summary{
		TotalRequests:   c.totalRequests,
		BlockedRequests: c.blockedRequests,
		CachedRequests:  c.cachedRequests,
		ProxiedRequests: c.proxiedRequests,
		BytesUpstream:   c.bytesUpstream,
		BytesSaved:      c.bytesSaved,
	}

	if s.TotalRequests > 0 {
		s.BlockRate = float64(s.BlockedRequests) / float64(s.TotalRequests) * 100
		s.CacheHitRate = float64(s.CachedRequests) / float64(s.TotalRequests) * 100
	}

	return s
}

// flushLoop periodically writes buffered entries to SQLite.
func (c *Collector) flushLoop() {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.flush()
		case <-c.stopCh:
			c.flush() // Final flush
			return
		}
	}
}

// flush writes all buffered entries to the database.
func (c *Collector) flush() {
	c.mu.Lock()
	if len(c.buffer) == 0 {
		c.mu.Unlock()
		return
	}
	entries := c.buffer
	c.buffer = make([]LogEntry, 0, 100)
	c.mu.Unlock()

	tx, err := c.db.Begin()
	if err != nil {
		log.Printf("[analytics] failed to begin transaction: %v", err)
		return
	}

	stmt, err := tx.Prepare(
		`INSERT INTO request_log (ts, host, url, method, status, outcome, bytes_upstream, bytes_saved, latency_ms) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
	)
	if err != nil {
		tx.Rollback()
		log.Printf("[analytics] failed to prepare statement: %v", err)
		return
	}
	defer stmt.Close()

	for _, e := range entries {
		stmt.Exec(e.Timestamp, e.Host, e.URL, e.Method, e.Status, e.Outcome, e.BytesUpstream, e.BytesSaved, e.LatencyMs)
	}

	if err := tx.Commit(); err != nil {
		log.Printf("[analytics] failed to commit batch: %v", err)
	}
}

// Close stops the collector and flushes remaining entries.
func (c *Collector) Close() {
	close(c.stopCh)
	c.db.Close()
}
