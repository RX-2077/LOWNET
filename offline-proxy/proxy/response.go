package proxy

import (
	"net/http"
	"strings"
)

// 1x1 transparent GIF (43 bytes)
var transparentGIF = []byte{
	0x47, 0x49, 0x46, 0x38, 0x39, 0x61, 0x01, 0x00, 0x01, 0x00,
	0x80, 0x00, 0x00, 0xFF, 0xFF, 0xFF, 0x00, 0x00, 0x00, 0x21,
	0xF9, 0x04, 0x01, 0x00, 0x00, 0x00, 0x00, 0x2C, 0x00, 0x00,
	0x00, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00, 0x02, 0x02, 0x44,
	0x01, 0x00, 0x3B,
}

// BlockedResponse creates an appropriate response for a blocked request.
// - If the client accepts images → returns a 1x1 transparent GIF (prevents broken image icons)
// - Otherwise → returns 204 No Content (clean, doesn't break page layout)
func BlockedResponse(req *http.Request) *http.Response {
	accept := req.Header.Get("Accept")

	if isImageRequest(accept) {
		return newGIFResponse(req)
	}
	return new204Response(req)
}

// new204Response creates a 204 No Content response.
func new204Response(req *http.Request) *http.Response {
	resp := &http.Response{
		StatusCode: http.StatusNoContent,
		Status:     "204 No Content",
		Proto:      "HTTP/1.1",
		ProtoMajor: 1,
		ProtoMinor: 1,
		Header:     make(http.Header),
		Body:       http.NoBody,
		Request:    req,
	}
	resp.Header.Set("X-LOWNET-Blocked", "true")
	resp.Header.Set("Connection", "close")
	return resp
}

// newGIFResponse creates a response with a 1x1 transparent GIF.
func newGIFResponse(req *http.Request) *http.Response {
	resp := &http.Response{
		StatusCode:    http.StatusOK,
		Status:        "200 OK",
		Proto:         "HTTP/1.1",
		ProtoMajor:    1,
		ProtoMinor:    1,
		Header:        make(http.Header),
		Body:          newReadCloser(transparentGIF),
		ContentLength: int64(len(transparentGIF)),
		Request:       req,
	}
	resp.Header.Set("Content-Type", "image/gif")
	resp.Header.Set("X-LOWNET-Blocked", "true")
	resp.Header.Set("Cache-Control", "max-age=86400")
	resp.Header.Set("Connection", "close")
	return resp
}

// isImageRequest checks if the Accept header indicates an image request.
func isImageRequest(accept string) bool {
	accept = strings.ToLower(accept)
	return strings.Contains(accept, "image/")
}

// newReadCloser wraps a byte slice into an io.ReadCloser.
func newReadCloser(data []byte) *readCloser {
	return &readCloser{data: data, pos: 0}
}

type readCloser struct {
	data []byte
	pos  int
}

func (rc *readCloser) Read(p []byte) (int, error) {
	if rc.pos >= len(rc.data) {
		return 0, nil
	}
	n := copy(p, rc.data[rc.pos:])
	rc.pos += n
	if rc.pos >= len(rc.data) {
		return n, nil
	}
	return n, nil
}

func (rc *readCloser) Close() error {
	return nil
}
