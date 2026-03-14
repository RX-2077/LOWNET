package proxy

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseDomainLine(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"0.0.0.0 doubleclick.net", "doubleclick.net"},
		{"127.0.0.1 tracker.example.com", "tracker.example.com"},
		{"ad.server.com", "ad.server.com"},
		{"0.0.0.0 UPPERCASE.COM", "uppercase.com"},
		{"", ""},
		{"0.0.0.0 localhost", "localhost"},
	}

	for _, tt := range tests {
		got := parseDomainLine(tt.input)
		if got != tt.expected {
			t.Errorf("parseDomainLine(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestStripPort(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"example.com:8080", "example.com"},
		{"example.com", "example.com"},
		{"tracker.ad.com:443", "tracker.ad.com"},
		{"[::1]:8080", "::1"},
	}

	for _, tt := range tests {
		got := stripPort(tt.input)
		if got != tt.expected {
			t.Errorf("stripPort(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestFilterShouldBlock(t *testing.T) {
	// Create temp blocklist
	tmpDir := t.TempDir()
	blocklistPath := filepath.Join(tmpDir, "blocklist.txt")
	whitelistPath := filepath.Join(tmpDir, "whitelist.txt")

	// Write blocklist
	blocklistContent := `# Test blocklist
0.0.0.0 doubleclick.net
0.0.0.0 google-analytics.com
0.0.0.0 ads.facebook.com
tracker.example.com
`
	os.WriteFile(blocklistPath, []byte(blocklistContent), 0644)

	// Write whitelist
	whitelistContent := `google.com
www.google.com
facebook.com
`
	os.WriteFile(whitelistPath, []byte(whitelistContent), 0644)

	filter := NewFilter()
	if err := filter.LoadBlocklists([]string{blocklistPath}); err != nil {
		t.Fatalf("LoadBlocklists failed: %v", err)
	}
	if err := filter.LoadWhitelist(whitelistPath); err != nil {
		t.Fatalf("LoadWhitelist failed: %v", err)
	}

	tests := []struct {
		host    string
		blocked bool
		desc    string
	}{
		// Exact matches in blocklist
		{"doubleclick.net", true, "exact match blocked"},
		{"google-analytics.com", true, "exact match blocked"},
		{"tracker.example.com", true, "exact match blocked"},

		// Subdomain matches
		{"ad.doubleclick.net", true, "subdomain of blocked domain"},
		{"ssl.google-analytics.com", true, "subdomain of blocked domain"},

		// Whitelisted domains override blocklist
		{"google.com", false, "whitelisted exact"},
		{"www.google.com", false, "whitelisted exact"},
		{"facebook.com", false, "whitelisted exact"},

		// Non-blocked domains
		{"example.com", false, "not in blocklist"},
		{"github.com", false, "not in blocklist"},

		// Port stripping
		{"doubleclick.net:443", true, "blocked with port"},
		{"example.com:8080", false, "not blocked with port"},

		// Empty host
		{"", false, "empty host"},
	}

	for _, tt := range tests {
		got := filter.ShouldBlock(tt.host)
		if got != tt.blocked {
			t.Errorf("ShouldBlock(%q) = %v, want %v (%s)", tt.host, got, tt.blocked, tt.desc)
		}
	}
}

func TestFilterBlockedCount(t *testing.T) {
	tmpDir := t.TempDir()
	blocklistPath := filepath.Join(tmpDir, "blocklist.txt")

	content := `0.0.0.0 domain1.com
0.0.0.0 domain2.com
0.0.0.0 domain3.com
# comment
0.0.0.0 localhost
`
	os.WriteFile(blocklistPath, []byte(content), 0644)

	filter := NewFilter()
	filter.LoadBlocklists([]string{blocklistPath})

	// localhost is skipped, so we should have 3
	if filter.BlockedCount() != 3 {
		t.Errorf("BlockedCount() = %d, want 3", filter.BlockedCount())
	}
}
