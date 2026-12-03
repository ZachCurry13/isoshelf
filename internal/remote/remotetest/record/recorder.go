package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"github.com/ZachCurry13/isoshelf/internal/remote/remotetest"
)

// recorder is a transport that saves every successful response it passes on.
type recorder struct {
	base http.RoundTripper
	dir  string
	mu   sync.Mutex
}

func (r *recorder) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := r.base.RoundTrip(req)
	if err != nil {
		return resp, err
	}
	if loc := resp.Header.Get("Location"); resp.StatusCode >= 300 && resp.StatusCode < 400 && loc != "" {
		// Tests can't replay redirects, and checksum files must not redirect
		// to another host, so the catalog should use the final address.
		fmt.Printf("note  %s redirects (%d) to %s; use that address in the catalog\n", req.URL, resp.StatusCode, loc)
	}
	if resp.StatusCode != http.StatusOK {
		return resp, nil
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return nil, err
	}
	resp.Body = io.NopCloser(bytes.NewReader(body))

	saved, err := trim(req.URL, body)
	if err != nil {
		return nil, fmt.Errorf("trimming %s: %w", req.URL, err)
	}
	name := filepath.Join(r.dir, filepath.FromSlash(remotetest.Name(req.URL)))
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return nil, err
	}
	return resp, os.WriteFile(name, saved, 0o644)
}
