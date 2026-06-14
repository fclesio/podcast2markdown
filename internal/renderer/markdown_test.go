package renderer

import (
	"strings"
	"testing"
	"time"

	"github.com/fclesio/podcast2markdown/internal/content"
	"github.com/fclesio/podcast2markdown/internal/transcriber"
)

func TestRenderPodcastHeader(t *testing.T) {
	item := &content.Item{
		Type:          content.TypePodcast,
		Title:         "The Art of Clear Thinking",
		ShowName:      "The Knowledge Project",
		Publisher:     "Farnam Street",
		PublishedAt:   time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC),
		DurationMs:    4354000,
		Season:        1,
		EpisodeNumber: 312,
		SpotifyURL:    "https://open.spotify.com/episode/4rOoJ6Egrf8K2IrywzwOMk",
		RSSURL:        "https://feeds.simplecast.com/54nAGcIl",
		Language:      "en",
	}
	got := Render(item, nil, Options{})

	checks := []string{
		"# The Art of Clear Thinking",
		"**Show:** The Knowledge Project",
		"**Publisher:** Farnam Street",
		"**Date:** 2026-05-01",
		"**Season:** 1",
		"**Episode:** 312",
		"**URL:** https://open.spotify.com/episode/4rOoJ6Egrf8K2IrywzwOMk",
		"**RSS:** https://feeds.simplecast.com/54nAGcIl",
		"**Language:** en",
	}
	for _, c := range checks {
		if !strings.Contains(got, c) {
			t.Errorf("missing %q in output", c)
		}
	}
}

func TestRenderYouTubeHeader(t *testing.T) {
	item := &content.Item{
		Type:        content.TypeYouTube,
		Title:       "Senior Partners Emergency Meeting",
		ChannelName: "Karthick I",
		ChannelURL:  "https://www.youtube.com/@karthicki",
		PublishedAt: time.Date(2023, 6, 8, 0, 0, 0, 0, time.UTC),
		DurationMs:  540000,
		VideoID:     "fij_ixfjiZE",
		VideoURL:    "https://www.youtube.com/watch?v=fij_ixfjiZE",
		Language:    "en",
	}
	got := Render(item, nil, Options{})

	checks := []string{
		"# Senior Partners Emergency Meeting",
		"**Channel:** Karthick I",
		"**Date:** 2023-06-08",
		"**URL:** https://www.youtube.com/watch?v=fij_ixfjiZE",
		"**Language:** en",
	}
	for _, c := range checks {
		if !strings.Contains(got, c) {
			t.Errorf("missing %q in output", c)
		}
	}
	if strings.Contains(got, "**Show:**") {
		t.Error("YouTube output should not contain Show field")
	}
}

func TestRenderWordCountBlocks(t *testing.T) {
	item := &content.Item{Type: content.TypePodcast, Title: "Test Episode"}
	segments := []transcriber.Segment{
		{StartMs: 0, EndMs: 10000, Text: "one two three four five six seven eight nine ten"},
		{StartMs: 10000, EndMs: 20000, Text: "eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty"},
	}
	got := Render(item, segments, Options{BlockWords: 15})
	if !strings.Contains(got, "[00:00:00]") {
		t.Error("expected inline timestamp [00:00:00]")
	}
	if !strings.Contains(got, "[00:00:10]") {
		t.Error("expected inline timestamp [00:00:10] for second block")
	}
}

func TestRenderNoTimestamps(t *testing.T) {
	item := &content.Item{Type: content.TypePodcast, Title: "Test"}
	segments := []transcriber.Segment{
		{StartMs: 0, EndMs: 5000, Text: "Some text."},
	}
	got := Render(item, segments, Options{NoTimestamps: true})
	if strings.Contains(got, "[00:00:00]") {
		t.Error("expected no timestamps when NoTimestamps=true")
	}
	if !strings.Contains(got, "Some text.") {
		t.Error("expected segment text present")
	}
}

func TestRenderCleanFn(t *testing.T) {
	item := &content.Item{Type: content.TypePodcast, Title: "Test"}
	segments := []transcriber.Segment{
		{StartMs: 0, EndMs: 5000, Text: "raw text"},
	}
	opts := Options{
		CleanFn: func(s string) string { return "CLEANED" },
	}
	got := Render(item, segments, opts)
	if !strings.Contains(got, "CLEANED") {
		t.Error("CleanFn not applied")
	}
}

func TestRenderChapters(t *testing.T) {
	item := &content.Item{
		Type:  content.TypeYouTube,
		Title: "Video With Chapters",
		Chapters: []content.Chapter{
			{StartMs: 0, Title: "Intro"},
			{StartMs: 30000, Title: "Main Topic"},
		},
	}
	segments := []transcriber.Segment{
		{StartMs: 0, EndMs: 15000, Text: "Welcome to the show."},
		{StartMs: 30000, EndMs: 60000, Text: "Now the main topic."},
	}
	got := Render(item, segments, Options{BlockWords: 5})
	if !strings.Contains(got, "### Intro") {
		t.Error("missing ### Intro chapter header")
	}
	if !strings.Contains(got, "### Main Topic") {
		t.Error("missing ### Main Topic chapter header")
	}
	introIdx := strings.Index(got, "### Intro")
	mainIdx := strings.Index(got, "### Main Topic")
	if introIdx >= mainIdx {
		t.Error("Intro chapter must appear before Main Topic")
	}
}

func TestStripHTML(t *testing.T) {
	input := `<p>Hello <a href="x">world</a>!</p>`
	got := stripHTML(input)
	if strings.Contains(got, "<") || strings.Contains(got, ">") {
		t.Errorf("HTML tags not stripped: %q", got)
	}
	if !strings.Contains(got, "Hello") || !strings.Contains(got, "world") {
		t.Errorf("text content lost: %q", got)
	}
}

func TestFmtTimestamp(t *testing.T) {
	cases := []struct {
		ms   int64
		want string
	}{
		{0, "00:00:00"},
		{61000, "00:01:01"},
		{3661000, "01:01:01"},
	}
	for _, tc := range cases {
		got := fmtTimestamp(tc.ms)
		if got != tc.want {
			t.Errorf("fmtTimestamp(%d) = %q, want %q", tc.ms, got, tc.want)
		}
	}
}
