package cache

import (
	"testing"
	"net/http"
	"net/url"
)

func TestCacheKey(t *testing.T) {
	req1 := &http.Request{
		Method: "GET",
		URL:    &url.URL{Scheme: "http", Host: "example.com", Path: "/page"},
		Host:   "example.com",
	}
	req2 := &http.Request{
		Method: "GET",
		URL:    &url.URL{Scheme: "http", Host: "example.com", Path: "/page"},
		Host:   "example.com",
	}
	req3 := &http.Request{
		Method: "GET",
		URL:    &url.URL{Scheme: "http", Host: "example.com", Path: "/other"},
		Host:   "example.com",
	}

	key1 := CacheKey(req1)
	key2 := CacheKey(req2)
	key3 := CacheKey(req3)

	if key1 != key2 {
		t.Errorf("identical requests should produce same key: %s != %s", key1, key2)
	}

	if key1 == key3 {
		t.Errorf("different requests should produce different keys")
	}

	if len(key1) != 64 {
		t.Errorf("key should be 64 hex chars (SHA256), got %d", len(key1))
	}
}

func TestNormalizeURL(t *testing.T) {
	req := &http.Request{
		Method: "GET",
		URL:    &url.URL{Host: "Example.COM", Path: "/Page", RawQuery: "a=1"},
		Host:   "Example.COM",
	}

	result := normalizeURL(req)
	if result != "http://example.com/Page?a=1" {
		t.Errorf("normalizeURL unexpected result: %s", result)
	}
}
