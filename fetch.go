package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// maxBody caps remote JSONL downloads so a bad endpoint cannot exhaust memory.
const maxBody = 32 << 20

// FetchJSONL streams a JSONL document from an HTTP(S) endpoint.
func FetchJSONL(ctx context.Context, url string, timeout time.Duration) (io.ReadCloser, error) {
	client := &http.Client{Timeout: timeout}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "application/x-ndjson, application/jsonl, application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", url, err)
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("fetch %s: unexpected status %s", url, resp.Status)
	}
	return struct {
		io.Reader
		io.Closer
	}{io.LimitReader(resp.Body, maxBody), resp.Body}, nil
}
