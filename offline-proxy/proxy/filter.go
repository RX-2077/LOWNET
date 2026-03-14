package proxy

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"sync"
)

// Filter holds the blocklist and whitelist for domain matching.
type Filter struct {
	mu        sync.RWMutex
	blocklist map[string]struct{}
	whitelist map[string]struct{}
}

// NewFilter creates a new Filter instance.
func NewFilter() *Filter {
	return &Filter{
		blocklist: make(map[string]struct{}),
		whitelist: make(map[string]struct{}),
	}
}

// LoadBlocklists loads domains from multiple blocklist files.
// Supports two formats per line:
//   - hosts format: "0.0.0.0 domain.com" or "127.0.0.1 domain.com"
//   - plain domain:  "domain.com"
//
// Lines starting with '#' are comments and are skipped.
func (f *Filter) LoadBlocklists(paths []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	total := 0
	for _, path := range paths {
		count, err := f.loadFile(path, f.blocklist)
		if err != nil {
			log.Printf("[filter] warning: failed to load blocklist %s: %v", path, err)
			continue
		}
		total += count
		log.Printf("[filter] loaded %d domains from %s", count, path)
	}
	log.Printf("[filter] total blocked domains: %d", total)
	return nil
}

// LoadWhitelist loads safe domains that bypass filtering.
func (f *Filter) LoadWhitelist(path string) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	count, err := f.loadFile(path, f.whitelist)
	if err != nil {
		return fmt.Errorf("failed to load whitelist: %w", err)
	}
	log.Printf("[filter] loaded %d whitelisted domains from %s", count, path)
	return nil
}

// loadFile parses a hosts-format or plain-domain file into the given map.
func (f *Filter) loadFile(path string, dest map[string]struct{}) (int, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	count := 0
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip comments and empty lines
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		domain := parseDomainLine(line)
		if domain == "" || domain == "localhost" {
			continue
		}

		dest[domain] = struct{}{}
		count++
	}

	return count, scanner.Err()
}

// parseDomainLine extracts the domain from a hosts-format or plain line.
func parseDomainLine(line string) string {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return ""
	}

	// hosts format: "0.0.0.0 domain.com" or "127.0.0.1 domain.com"
	if len(fields) >= 2 && (fields[0] == "0.0.0.0" || fields[0] == "127.0.0.1") {
		return strings.ToLower(fields[1])
	}

	// plain domain format
	return strings.ToLower(fields[0])
}

// ShouldBlock returns true if the given host should be blocked.
// It strips the port, checks whitelist first, then matches against
// exact domains and suffix (subdomain) matches in the blocklist.
func (f *Filter) ShouldBlock(host string) bool {
	f.mu.RLock()
	defer f.mu.RUnlock()

	// Strip port if present
	h := stripPort(host)
	h = strings.ToLower(h)

	if h == "" {
		return false
	}

	// Whitelist takes priority — never block whitelisted domains
	if _, ok := f.whitelist[h]; ok {
		return false
	}
	// Also check if any whitelisted domain is a suffix match
	for wl := range f.whitelist {
		if h == wl || strings.HasSuffix(h, "."+wl) {
			return false
		}
	}

	// Check exact match
	if _, ok := f.blocklist[h]; ok {
		return true
	}

	// Check subdomain match: if "tracker.google.com" check "google.com"
	for blocked := range f.blocklist {
		if strings.HasSuffix(h, "."+blocked) {
			return true
		}
	}

	return false
}

// stripPort removes the port from a host:port string.
func stripPort(host string) string {
	h, _, err := net.SplitHostPort(host)
	if err != nil {
		// No port present, return as-is
		return host
	}
	return h
}

// BlockedCount returns the number of domains in the blocklist.
func (f *Filter) BlockedCount() int {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return len(f.blocklist)
}

// WhitelistCount returns the number of domains in the whitelist.
func (f *Filter) WhitelistCount() int {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return len(f.whitelist)
}
