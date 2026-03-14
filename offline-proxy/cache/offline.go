package cache

// Offline mode is managed directly by Store.SetOfflineMode() and Store.IsOffline()
// in store.go. This file exists for potential future expansion of offline
// capabilities (e.g., prefetch queue, stale-while-revalidate logic).

// OfflineConfig holds configuration for offline mode behavior.
type OfflineConfig struct {
	// ServeStaleOnError serves cached responses when upstream returns errors
	ServeStaleOnError bool
	// MaxStaleAge is the maximum age (in seconds) of a stale response to serve
	MaxStaleAge int64
}

// DefaultOfflineConfig returns sensible defaults for offline mode.
func DefaultOfflineConfig() OfflineConfig {
	return OfflineConfig{
		ServeStaleOnError: true,
		MaxStaleAge:       86400 * 7, // 7 days
	}
}
