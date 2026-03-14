package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"gopkg.in/yaml.v3"

	"offline-proxy/analytics"
	"offline-proxy/cache"
	"offline-proxy/proxy"
)

// Config holds application configuration loaded from config.yaml.
type Config struct {
	ProxyPort     int    `yaml:"proxy_port"`
	DashboardPort int    `yaml:"dashboard_port"`
	Cache         struct {
		Dir       string `yaml:"dir"`
		MaxSizeMB int    `yaml:"max_size_mb"`
		DBPath    string `yaml:"db_path"`
	} `yaml:"cache"`
	Blocklists    []string `yaml:"blocklists"`
	WhitelistPath string   `yaml:"whitelist_path"`
	Analytics     struct {
		BatchIntervalSeconds int `yaml:"batch_interval_seconds"`
		MaxBufferSize        int `yaml:"max_buffer_size"`
	} `yaml:"analytics"`
}

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("=== LOWNET — Privacy Proxy ===")

	// Load config
	cfg := loadConfig("config.yaml")

	// --- Boot Module 2: Cache Engine ---
	cacheStore, err := cache.NewStore(cfg.Cache.Dir, cfg.Cache.DBPath, cfg.Cache.MaxSizeMB)
	if err != nil {
		log.Fatalf("failed to initialize cache: %v", err)
	}
	defer cacheStore.Close()

	// --- Boot Module 3: Analytics ---
	batchInterval := cfg.Analytics.BatchIntervalSeconds
	if batchInterval <= 0 {
		batchInterval = 5
	}
	collector, err := analytics.NewCollector(cfg.Cache.DBPath, batchInterval)
	if err != nil {
		log.Fatalf("failed to initialize analytics: %v", err)
	}
	defer collector.Close()

	hub := analytics.NewHub()

	// Start dashboard in background
	go analytics.ServeDashboard(
		cfg.DashboardPort,
		collector,
		hub,
		cacheStore.SetOfflineMode,
		cacheStore.IsOffline,
	)

	// --- Boot Module 1: Proxy Core + Filter ---
	filter := proxy.NewFilter()
	if err := filter.LoadBlocklists(cfg.Blocklists); err != nil {
		log.Printf("warning: blocklist loading had errors: %v", err)
	}
	if cfg.WhitelistPath != "" {
		if err := filter.LoadWhitelist(cfg.WhitelistPath); err != nil {
			log.Printf("warning: whitelist loading failed: %v", err)
		}
	}

	// Wire pipeline hooks
	hooks := proxy.PipelineHooks{
		ShouldBlock: filter.ShouldBlock,
		CacheLookup: func(req *http.Request) (*proxy.CachedResponse, bool) {
			cached, ok := cacheStore.Lookup(req)
			if !ok {
				return nil, false
			}
			return &proxy.CachedResponse{
				StatusCode: cached.StatusCode,
				Header:     cached.Header,
				Body:       cached.Body,
			}, true
		},
		CacheStore: func(req *http.Request, resp *http.Response, bodyBytes []byte) {
			cacheStore.Save(req, resp, bodyBytes)
		},
		LogRequest: func(entry analytics.LogEntry) {
			collector.Record(entry)
			hub.Broadcast(entry)
		},
	}

	// Create proxy server
	ps := proxy.NewProxyServer(cfg.ProxyPort, hooks)

	// Handle graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Println("\n[lownet] shutting down...")
		proxy.UnsetWindowsProxy()
		collector.Close()
		cacheStore.Close()
		os.Exit(0)
	}()

	// Print startup info
	log.Printf("========================================")
	log.Printf("  Proxy:     http://localhost:%d", cfg.ProxyPort)
	log.Printf("  Dashboard: http://localhost:%d", cfg.DashboardPort)
	log.Printf("  Blocked:   %d domains", filter.BlockedCount())
	log.Printf("  Whitelist: %d domains", filter.WhitelistCount())
	log.Printf("========================================")

	// Start proxy (blocking)
	if err := ps.Start(); err != nil {
		log.Fatalf("proxy server error: %v", err)
	}
}

// loadConfig reads and parses the YAML config file.
func loadConfig(path string) Config {
	cfg := Config{
		ProxyPort:     8080,
		DashboardPort: 9090,
	}
	cfg.Cache.Dir = "./data/cache"
	cfg.Cache.MaxSizeMB = 500
	cfg.Cache.DBPath = "./data/lownet.db"
	cfg.Analytics.BatchIntervalSeconds = 5

	data, err := os.ReadFile(path)
	if err != nil {
		log.Printf("[config] using defaults (could not read %s: %v)", path, err)
		return cfg
	}

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		log.Printf("[config] parse error, using defaults: %v", err)
	}

	return cfg
}
