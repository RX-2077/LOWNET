package cache

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"strings"
)

// CacheKey generates a unique key for a request based on method + URL.
// Returns the SHA256 hex digest.
func CacheKey(req *http.Request) string {
	raw := req.Method + "|" + normalizeURL(req)
	hash := sha256.Sum256([]byte(raw))
	return fmt.Sprintf("%x", hash)
}

// normalizeURL creates a canonical URL string for cache keying.
func normalizeURL(req *http.Request) string {
	u := req.URL

	scheme := u.Scheme
	if scheme == "" {
		scheme = "http"
	}

	host := u.Host
	if host == "" {
		host = req.Host
	}
	host = strings.ToLower(host)

	path := u.Path
	if path == "" {
		path = "/"
	}

	// Include query string but sort it for consistency
	query := u.RawQuery

	result := scheme + "://" + host + path
	if query != "" {
		result += "?" + query
	}
	return result
}
