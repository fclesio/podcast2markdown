package resolver

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

const itunesEpisodeHit = `{
  "resultCount": 1,
  "results": [
    {
      "wrapperType": "podcastEpisode",
      "kind": "podcast-episode",
      "collectionName": "The Knowledge Project with Shane Parrish",
      "trackName": "The Art of Clear Thinking",
      "feedUrl": "https://feeds.simplecast.com/54nAGcIl"
    }
  ]
}`

const itunesShowHit = `{
  "resultCount": 1,
  "results": [
    {
      "wrapperType": "track",
      "kind": "podcast",
      "collectionName": "The Knowledge Project with Shane Parrish",
      "feedUrl": "https://feeds.simplecast.com/SHOWFEED"
    }
  ]
}`

const itunesEmpty = `{"resultCount":0,"results":[]}`

func TestDiscoverFeedURL_EpisodeMatch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(itunesEpisodeHit))
	}))
	defer srv.Close()

	old := itunesSearchURL
	itunesSearchURL = srv.URL
	defer func() { itunesSearchURL = old }()

	feed, err := DiscoverFeedURL("The Art of Clear Thinking", "")
	if err != nil {
		t.Fatalf("DiscoverFeedURL error: %v", err)
	}
	if feed != "https://feeds.simplecast.com/54nAGcIl" {
		t.Errorf("feed = %q, want simplecast 54nAGcIl", feed)
	}
}

func TestDiscoverFeedURL_ShowFallback(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		// First call (episode search) misses, second (show search) hits.
		if r.URL.Query().Get("entity") == "podcastEpisode" {
			w.Write([]byte(itunesEmpty))
			return
		}
		w.Write([]byte(itunesShowHit))
	}))
	defer srv.Close()

	old := itunesSearchURL
	itunesSearchURL = srv.URL
	defer func() { itunesSearchURL = old }()

	feed, err := DiscoverFeedURL("Some Unknown Episode", "The Knowledge Project with Shane Parrish")
	if err != nil {
		t.Fatalf("DiscoverFeedURL error: %v", err)
	}
	if feed != "https://feeds.simplecast.com/SHOWFEED" {
		t.Errorf("feed = %q, want SHOWFEED", feed)
	}
	if calls < 2 {
		t.Errorf("expected episode+show searches, got %d calls", calls)
	}
}

func TestDiscoverFeedURL_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(itunesEmpty))
	}))
	defer srv.Close()

	old := itunesSearchURL
	itunesSearchURL = srv.URL
	defer func() { itunesSearchURL = old }()

	if _, err := DiscoverFeedURL("Nope", "Also Nope"); err == nil {
		t.Error("expected error when nothing found")
	}
}

func TestLookupShowFeed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("id") != "332516054" {
			w.Write([]byte(`{"resultCount":0,"results":[]}`))
			return
		}
		w.Write([]byte(`{"resultCount":1,"results":[{"collectionName":"The Art of Manliness","feedUrl":"https://rss.art19.com/the-art-of-manliness"}]}`))
	}))
	defer srv.Close()
	old := itunesLookupURL
	itunesLookupURL = srv.URL
	defer func() { itunesLookupURL = old }()

	feed, err := LookupShowFeed("332516054")
	if err != nil || feed != "https://rss.art19.com/the-art-of-manliness" {
		t.Fatalf("got %q, %v", feed, err)
	}
	if _, err := LookupShowFeed("1"); err == nil {
		t.Fatal("want error for an unknown show")
	}
}
