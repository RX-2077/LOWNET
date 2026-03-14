package cache

import (
	"log"
	"os"
)

// evictIfNeeded removes least-recently-accessed entries if total cache
// size exceeds the configured maximum.
func (s *Store) evictIfNeeded() {
	s.mu.Lock()
	defer s.mu.Unlock()

	maxBytes := int64(s.maxSizeMB) * 1024 * 1024

	var totalSize int64
	s.db.QueryRow(`SELECT COALESCE(SUM(size_bytes), 0) FROM cache_entries`).Scan(&totalSize)

	if totalSize <= maxBytes {
		return
	}

	log.Printf("[cache] eviction triggered: %d MB / %d MB", totalSize/(1024*1024), s.maxSizeMB)

	// Delete oldest entries until under limit
	rows, err := s.db.Query(
		`SELECT key, body_path, size_bytes FROM cache_entries ORDER BY last_accessed ASC`,
	)
	if err != nil {
		log.Printf("[cache] eviction query failed: %v", err)
		return
	}
	defer rows.Close()

	var evicted int
	for rows.Next() && totalSize > maxBytes {
		var key, bodyPath string
		var size int64
		if err := rows.Scan(&key, &bodyPath, &size); err != nil {
			continue
		}

		// Delete blob file
		os.Remove(bodyPath)

		// Delete metadata
		s.db.Exec(`DELETE FROM cache_entries WHERE key = ?`, key)

		totalSize -= size
		evicted++
	}

	if evicted > 0 {
		log.Printf("[cache] evicted %d entries, new size: %d MB", evicted, totalSize/(1024*1024))
	}
}
