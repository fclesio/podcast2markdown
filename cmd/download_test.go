package cmd

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func shortenDownloadTimeouts(t *testing.T, d time.Duration) {
	t.Helper()
	oldConnect, oldStall := downloadConnectTimeout, downloadStallTimeout
	downloadConnectTimeout, downloadStallTimeout = d, d
	t.Cleanup(func() { downloadConnectTimeout, downloadStallTimeout = oldConnect, oldStall })
}

func TestDownloadFileToStalledBody(t *testing.T) {
	shortenDownloadTimeouts(t, 200*time.Millisecond)
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1000")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("partial"))
		w.(http.Flusher).Flush()
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)

	start := time.Now()
	err := downloadFileTo(srv.URL, filepath.Join(t.TempDir(), "ep.mp3"), nil)
	if err == nil || !strings.Contains(err.Error(), "stalled") {
		t.Fatalf("want stall error, got %v", err)
	}
	if time.Since(start) > 5*time.Second {
		t.Fatalf("stall not detected in time: %s", time.Since(start))
	}
}

func TestDownloadFileToNoHeaders(t *testing.T) {
	shortenDownloadTimeouts(t, 200*time.Millisecond)
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)

	if err := downloadFileTo(srv.URL, filepath.Join(t.TempDir(), "ep.mp3"), nil); err == nil {
		t.Fatal("want error when server never answers")
	}
}

func TestDownloadFileToOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("audio-bytes"))
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "ep.mp3")
	if err := downloadFileTo(srv.URL, dest, nil); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(dest)
	if string(got) != "audio-bytes" {
		t.Fatalf("got %q", got)
	}
}
