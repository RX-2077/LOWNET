package proxy

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/elazarl/goproxy"

	"offline-proxy/analytics"
)

// ProxyServer wraps goproxy and the pipeline hooks.
type ProxyServer struct {
	proxy *goproxy.ProxyHttpServer
	hooks PipelineHooks
	port  int
}

// NewProxyServer creates and configures the proxy server.
func NewProxyServer(port int, hooks PipelineHooks) *ProxyServer {
	ps := &ProxyServer{
		proxy: goproxy.NewProxyHttpServer(),
		hooks: hooks,
		port:  port,
	}

	ps.proxy.Verbose = false

	// --- HTTP Request Handler ---
	ps.proxy.OnRequest().DoFunc(func(req *http.Request, ctx *goproxy.ProxyCtx) (*http.Request, *http.Response) {
		start := time.Now()
		host := req.Host

		// 1. Check if domain should be blocked
		if ps.hooks.ShouldBlock != nil && ps.hooks.ShouldBlock(host) {
			log.Printf("[proxy] BLOCKED: %s %s", req.Method, req.URL.String())
			resp := BlockedResponse(req)

			// Log the blocked request
			if ps.hooks.LogRequest != nil {
				ps.hooks.LogRequest(analytics.LogEntry{
					Timestamp:     time.Now().Unix(),
					Host:          host,
					URL:           req.URL.String(),
					Method:        req.Method,
					Status:        resp.StatusCode,
					Outcome:       "blocked",
					BytesUpstream: 0,
					BytesSaved:    estimateRequestSize(req),
					LatencyMs:     time.Since(start).Milliseconds(),
				})
			}
			return req, resp
		}

		// 2. Check cache for stored response
		if ps.hooks.CacheLookup != nil {
			if cached, ok := ps.hooks.CacheLookup(req); ok {
				log.Printf("[proxy] CACHE HIT: %s %s", req.Method, req.URL.String())
				resp := &http.Response{
					StatusCode:    cached.StatusCode,
					Status:        fmt.Sprintf("%d %s", cached.StatusCode, http.StatusText(cached.StatusCode)),
					Proto:         "HTTP/1.1",
					ProtoMajor:    1,
					ProtoMinor:    1,
					Header:        cached.Header,
					Body:          io.NopCloser(bytes.NewReader(cached.Body)),
					ContentLength: int64(len(cached.Body)),
					Request:       req,
				}
				resp.Header.Set("X-LOWNET-Cache", "HIT")

				if ps.hooks.LogRequest != nil {
					ps.hooks.LogRequest(analytics.LogEntry{
						Timestamp:     time.Now().Unix(),
						Host:          host,
						URL:           req.URL.String(),
						Method:        req.Method,
						Status:        cached.StatusCode,
						Outcome:       "cache_hit",
						BytesUpstream: 0,
						BytesSaved:    int64(len(cached.Body)),
						LatencyMs:     time.Since(start).Milliseconds(),
					})
				}
				return req, resp
			}
		}

		// 3. Forward to upstream (goproxy handles this by returning nil response)
		// Store start time in context for the response handler
		ctx.UserData = start
		return req, nil
	})

	// --- HTTP Response Handler ---
	ps.proxy.OnResponse().DoFunc(func(resp *http.Response, ctx *goproxy.ProxyCtx) *http.Response {
		if resp == nil || ctx.Req == nil {
			return resp
		}

		start, ok := ctx.UserData.(time.Time)
		if !ok {
			start = time.Now()
		}

		req := ctx.Req

		// Read response body for caching
		var bodyBytes []byte
		var bodySize int64
		if resp.Body != nil {
			bodyBytes, _ = io.ReadAll(resp.Body)
			resp.Body.Close()
			bodySize = int64(len(bodyBytes))
			resp.Body = io.NopCloser(bytes.NewReader(bodyBytes))
		}

		// Store in cache
		if ps.hooks.CacheStore != nil && resp.StatusCode == http.StatusOK {
			ps.hooks.CacheStore(req, resp, bodyBytes)
		}

		resp.Header.Set("X-LOWNET-Cache", "MISS")

		// Log the proxied request
		if ps.hooks.LogRequest != nil {
			ps.hooks.LogRequest(analytics.LogEntry{
				Timestamp:     time.Now().Unix(),
				Host:          req.Host,
				URL:           req.URL.String(),
				Method:        req.Method,
				Status:        resp.StatusCode,
				Outcome:       "proxied",
				BytesUpstream: bodySize,
				BytesSaved:    0,
				LatencyMs:     time.Since(start).Milliseconds(),
			})
		}

		return resp
	})

	// HTTPS CONNECT: goproxy tunnels by default (no MITM), which is what we want.
	// The browser sees the padlock, zero cert configuration needed.

	return ps
}

// Start begins listening for proxy connections.
func (ps *ProxyServer) Start() error {
	addr := fmt.Sprintf(":%d", ps.port)
	log.Printf("[proxy] starting on %s", addr)
	log.Printf("[proxy] configure your browser/system proxy to http://localhost:%d", ps.port)
	return http.ListenAndServe(addr, ps.proxy)
}

// estimateRequestSize gives a rough estimate of bytes that would have been sent.
func estimateRequestSize(req *http.Request) int64 {
	// Rough estimate: URL length + headers
	size := int64(len(req.URL.String()) + 200) // 200 bytes for typical headers
	if req.ContentLength > 0 {
		size += req.ContentLength
	}
	return size
}
