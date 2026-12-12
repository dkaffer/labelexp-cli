package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFetchJSONLReadsBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if accept := r.Header.Get("Accept"); !strings.Contains(accept, "ndjson") {
			t.Errorf("accept = %q", accept)
		}
		io.WriteString(w, "{\"id\":\"r1\"}\n")
	}))
	defer srv.Close()

	body, err := FetchJSONL(context.Background(), srv.URL, 5*time.Second)
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	defer body.Close()
	data, err := io.ReadAll(body)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(data) != "{\"id\":\"r1\"}\n" {
		t.Fatalf("body = %q", data)
	}
}

func TestFetchJSONLErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "upstream down", http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	if _, err := FetchJSONL(context.Background(), srv.URL, 5*time.Second); err == nil {
		t.Fatal("expected an error for a 503 response")
	}
}

func TestFetchJSONLBadURL(t *testing.T) {
	if _, err := FetchJSONL(context.Background(), "://nope", time.Second); err == nil {
		t.Fatal("expected an error for a malformed url")
	}
}
