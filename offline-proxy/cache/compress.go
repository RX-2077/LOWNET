package cache

import (
	"bytes"
	"compress/gzip"
	"io"
	"log"
	"net/http"

	"github.com/andybalholm/brotli"
)

// InjectCompression adds Accept-Encoding: gzip, br to upstream requests
// to request compressed responses from the server.
func InjectCompression(req *http.Request) {
	req.Header.Set("Accept-Encoding", "gzip, br")
}

// DecompressResponse decompresses gzip or brotli encoded response bodies.
// Returns the decompressed body bytes and the original compressed size.
func DecompressResponse(resp *http.Response, body []byte) ([]byte, int) {
	encoding := resp.Header.Get("Content-Encoding")
	originalSize := len(body)

	if encoding == "" {
		return body, originalSize
	}

	var reader io.Reader
	var err error

	switch encoding {
	case "gzip":
		reader, err = gzip.NewReader(bytes.NewReader(body))
		if err != nil {
			log.Printf("[compress] gzip decode error: %v", err)
			return body, originalSize
		}
	case "br":
		reader = brotli.NewReader(bytes.NewReader(body))
	default:
		return body, originalSize
	}

	decompressed, err := io.ReadAll(reader)
	if err != nil {
		log.Printf("[compress] decompression error (%s): %v", encoding, err)
		return body, originalSize
	}

	// Remove Content-Encoding header since we've decompressed
	resp.Header.Del("Content-Encoding")
	resp.Header.Del("Content-Length")

	return decompressed, originalSize
}

// CompressGzip compresses data using gzip for cache storage.
func CompressGzip(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	w, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(data); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// StripNonCriticalHeaders removes non-essential headers to reduce response size.
func StripNonCriticalHeaders(resp *http.Response) {
	headersToRemove := []string{
		"X-Powered-By",
		"Server",
		"X-AspNet-Version",
		"X-Generator",
		"X-Runtime",
		"X-Request-Id",
	}
	for _, h := range headersToRemove {
		resp.Header.Del(h)
	}
}
