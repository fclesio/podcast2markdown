package resolver

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestFetchAndMatch_ByTitle(t *testing.T) {
	xml, err := os.ReadFile("../../testdata/rss_full.xml")
	if err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		w.Write(xml)
	}))
	defer srv.Close()

	item, err := FetchAndMatch(srv.URL, "The Art of Clear Thinking", time.Time{})
	if err != nil {
		t.Fatalf("FetchAndMatch error: %v", err)
	}
	if item.Title != "The Art of Clear Thinking" {
		t.Errorf("Title = %q, want %q", item.Title, "The Art of Clear Thinking")
	}
	if item.EnclosureURL == "" {
		t.Error("EnclosureURL should not be empty")
	}
	if item.ShowName != "The Knowledge Project" {
		t.Errorf("ShowName = %q, want %q", item.ShowName, "The Knowledge Project")
	}
}

func TestFetchAndMatch_NoEnclosure(t *testing.T) {
	xml, err := os.ReadFile("../../testdata/rss_no_enclosure.xml")
	if err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		w.Write(xml)
	}))
	defer srv.Close()

	_, err = FetchAndMatch(srv.URL, "Episode Without Enclosure", time.Time{})
	if err == nil {
		t.Fatal("expected error for episode without enclosure")
	}
	if _, ok := err.(*ErrNoEnclosure); !ok {
		t.Errorf("expected ErrNoEnclosure, got %T: %v", err, err)
	}
}

func TestFetchAndMatch_FallsBackToFirstItem(t *testing.T) {
	xml, err := os.ReadFile("../../testdata/rss_full.xml")
	if err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(xml)
	}))
	defer srv.Close()

	item, err := FetchAndMatch(srv.URL, "completely unknown title xyz", time.Time{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.EnclosureURL == "" {
		t.Error("expected fallback to first item with enclosure")
	}
}

func TestNormalizeTitle(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Hello, World!", "helloworld"},
		{"The Art of Clear Thinking", "theartofclearthinking"},
		{"  spaces   ", "spaces"},
	}
	for _, tc := range cases {
		got := normalizeTitle(tc.in)
		if got != tc.want {
			t.Errorf("normalizeTitle(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestParseDurationToMs(t *testing.T) {
	cases := []struct {
		in   string
		want int64
	}{
		{"1:12:34", 4354000},
		{"05:30", 330000},
		{"90", 90000},
	}
	for _, tc := range cases {
		got := parseDurationToMs(tc.in)
		if got != tc.want {
			t.Errorf("parseDurationToMs(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
}
