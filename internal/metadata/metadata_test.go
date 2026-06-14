package metadata

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/fclesio/podcast2markdown/internal/content"
	"github.com/fclesio/podcast2markdown/internal/transcriber"
)

func TestBuildAndWrite(t *testing.T) {
	item := &content.Item{
		Type:        content.TypeYouTube,
		Title:       "Hello",
		Language:    "en",
		ChannelName: "MyChan",
		VideoURL:    "https://www.youtube.com/watch?v=abc",
		PublishedAt: time.Date(2026, 5, 15, 0, 0, 0, 0, time.UTC),
		DurationMs:  1500000,
	}
	segs := []transcriber.Segment{
		{StartMs: 0, EndMs: 1000, Text: "one two three"},
		{StartMs: 1000, EndMs: 2000, Text: "four five"},
	}
	f := Build(item, segs, "ggml-base.bin")

	if f.Title != "Hello" {
		t.Errorf("title: %s", f.Title)
	}
	if f.Source != "youtube" {
		t.Errorf("source: %s", f.Source)
	}
	if f.ShowOrChannel != "MyChan" {
		t.Errorf("channel: %s", f.ShowOrChannel)
	}
	if f.DurationSec != 1500 {
		t.Errorf("duration_sec: %d", f.DurationSec)
	}
	if f.WordCount != 5 {
		t.Errorf("word_count: %d", f.WordCount)
	}
	if f.SegmentCount != 2 {
		t.Errorf("segment_count: %d", f.SegmentCount)
	}
	if f.TranscriptMethod != "whisper" {
		t.Errorf("method: %s", f.TranscriptMethod)
	}
	if f.Date != "2026-05-15" {
		t.Errorf("date: %s", f.Date)
	}

	dir := t.TempDir()
	if err := Write(dir, f); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "metadata.json"))
	if err != nil {
		t.Fatal(err)
	}
	var back File
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if back.Title != "Hello" {
		t.Errorf("roundtrip title: %s", back.Title)
	}
}

func TestBuildCaptions(t *testing.T) {
	item := &content.Item{Type: content.TypeYouTube, Title: "X", CaptionsUsed: true}
	f := Build(item, nil, "ggml-base.bin")
	if f.TranscriptMethod != "captions" {
		t.Errorf("expected captions method, got %s", f.TranscriptMethod)
	}
	if f.Model != "" {
		t.Errorf("expected empty model for captions, got %s", f.Model)
	}
}
