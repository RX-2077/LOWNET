package cache

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

// CachedResponse represents a stored HTTP response.
type CachedResponse struct {
	StatusCode int
	Header     http.Header
	Body       []byte
}

// CacheStats holds current cache statistics.
type CacheStats struct {
	TotalEntries int
	TotalSizeBytes int64
	HitCount     int64
}

// Store manages HTTP response caching with SQLite metadata and filesystem blobs.
type Store struct {
	mu          sync.RWMutex
	db          *sql.DB
	blobDir     string
	maxSizeMB   int
	offlineMode bool
}

// NewStore creates a new cache store.
func NewStore(cacheDir string, dbPath string, maxSizeMB int) (*Store, error) {
	blobDir := filepath.Join(cacheDir, "blobs")
	if err := os.MkdirAll(blobDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create cache dir: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("failed to open cache db: %w", err)
	}

	// Create cache table
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS cache_entries (
		key TEXT PRIMARY KEY,
		url TEXT NOT NULL,
		method TEXT NOT NULL,
		status_code INTEGER NOT NULL,
		headers TEXT NOT NULL,
		body_path TEXT NOT NULL,
		size_bytes INTEGER NOT NULL,
		original_size INTEGER NOT NULL,
		cached_at INTEGER NOT NULL,
		expires_at INTEGER NOT NULL,
		last_accessed INTEGER NOT NULL,
		hit_count INTEGER DEFAULT 0
	)`)
	if err != nil {
		return nil, fmt.Errorf("failed to create cache table: %w", err)
	}

	s := &Store{
		db:        db,
		blobDir:   blobDir,
		maxSizeMB: maxSizeMB,
	}

	log.Printf("[cache] initialized at %s (max %d MB)", cacheDir, maxSizeMB)
	return s, nil
}

// Lookup checks the cache for a stored response.
func (s *Store) Lookup(req *http.Request) (*CachedResponse, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	key := CacheKey(req)
	now := time.Now().Unix()

	var url, headersJSON, bodyPath string
	var statusCode int
	var expiresAt int64

	err := s.db.QueryRow(
		`SELECT url, status_code, headers, body_path, expires_at FROM cache_entries WHERE key = ?`,
		key,
	).Scan(&url, &statusCode, &headersJSON, &bodyPath, &expiresAt)

	if err != nil {
		return nil, false
	}

	// Check TTL (unless offline mode)
	if !s.offlineMode && now > expiresAt {
		return nil, false
	}

	// Read body from filesystem
	body, err := os.ReadFile(bodyPath)
	if err != nil {
		log.Printf("[cache] failed to read blob %s: %v", bodyPath, err)
		return nil, false
	}

	// Parse headers
	header := make(http.Header)
	json.Unmarshal([]byte(headersJSON), &header)

	// Update hit count and last_accessed (non-blocking)
	go func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.db.Exec(
			`UPDATE cache_entries SET hit_count = hit_count + 1, last_accessed = ? WHERE key = ?`,
			time.Now().Unix(), key,
		)
	}()

	return &CachedResponse{
		StatusCode: statusCode,
		Header:     header,
		Body:       body,
	}, true
}

// Save stores an HTTP response in the cache.
func (s *Store) Save(req *http.Request, resp *http.Response, bodyBytes []byte) {
	if req.Method != http.MethodGet {
		return // Only cache GET requests
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	key := CacheKey(req)
	now := time.Now().Unix()

	// Determine TTL
	expiresAt := s.calculateExpiry(resp, now)

	// Serialize headers
	headersJSON, _ := json.Marshal(resp.Header)

	// Write body blob to filesystem
	bodyPath := filepath.Join(s.blobDir, key)
	if err := os.WriteFile(bodyPath, bodyBytes, 0644); err != nil {
		log.Printf("[cache] failed to write blob: %v", err)
		return
	}

	// Upsert metadata
	_, err := s.db.Exec(
		`INSERT OR REPLACE INTO cache_entries 
		(key, url, method, status_code, headers, body_path, size_bytes, original_size, cached_at, expires_at, last_accessed, hit_count)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0)`,
		key, req.URL.String(), req.Method, resp.StatusCode,
		string(headersJSON), bodyPath, len(bodyBytes), len(bodyBytes),
		now, expiresAt, now,
	)
	if err != nil {
		log.Printf("[cache] failed to store entry: %v", err)
		return
	}

	// Check if eviction is needed
	go s.evictIfNeeded()
}

// calculateExpiry determines the cache expiry time from response headers.
func (s *Store) calculateExpiry(resp *http.Response, now int64) int64 {
	cc := resp.Header.Get("Cache-Control")

	// Check for max-age directive
	if cc != "" {
		for _, part := range strings.Split(cc, ",") {
			part = strings.TrimSpace(part)
			if strings.HasPrefix(part, "max-age=") {
				if seconds, err := strconv.ParseInt(strings.TrimPrefix(part, "max-age="), 10, 64); err == nil {
					return now + seconds
				}
			}
			// Don't cache no-store/no-cache responses (unless offline mode)
			if part == "no-store" || part == "no-cache" {
				if !s.offlineMode {
					return now // Already expired
				}
			}
		}
	}

	// Heuristic fallback: cache for 1 hour
	return now + 3600
}

// SetOfflineMode enables or disables offline mode.
// In offline mode, all cached responses are served regardless of TTL.
func (s *Store) SetOfflineMode(enabled bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.offlineMode = enabled
	log.Printf("[cache] offline mode: %v", enabled)
}

// IsOffline returns whether offline mode is enabled.
func (s *Store) IsOffline() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.offlineMode
}

// Stats returns current cache statistics.
func (s *Store) Stats() CacheStats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var stats CacheStats
	s.db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(size_bytes), 0), COALESCE(SUM(hit_count), 0) FROM cache_entries`).
		Scan(&stats.TotalEntries, &stats.TotalSizeBytes, &stats.HitCount)
	return stats
}

// Close closes the cache store.
func (s *Store) Close() error {
	return s.db.Close()
}
