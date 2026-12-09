package metadata

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/fclesio/podcast2markdown/internal/content"
	"github.com/fclesio/podcast2markdown/internal/transcriber"
)

// File is the v1 metadata.json schema. Additive-only after v1.
type File struct {
	Title             string `json:"title"`
	Source            string `json:"source"`
	URL               string `json:"url"`
	RSS               string `json:"rss"`
	ShowOrChannel     string `json:"show_or_channel"`
	Date              string `json:"date"`
	DurationSec       int64  `json:"duration_sec"`
	Language          string `json:"language"`
	TranscriptMethod  string `json:"transcript_method"`
	Model             string `json:"model"`
	GeneratedAt       string `json:"generated_at"`
	WordCount         int    `json:"word_count"`
	SegmentCount      int    `json:"segment_count"`
}

// Build maps an Item + segments into a File.
func Build(item *content.Item, segments []transcriber.Segment, model string) *File {
	method := "whisper"
	if item.CaptionsUsed {
		method = "captions"
	}

	source := "local"
	switch item.Type {
	case content.TypeYouTube:
		source = "youtube"
	case content.TypePodcast:
		source = "spotify"
		if item.Origin != "" {
			source = item.Origin
		}
	}

	url := item.VideoURL
	if url == "" {
		url = item.SpotifyURL
	}
	if url == "" {
		url = item.SourceURL
	}

	showOrChannel := item.ShowName
	if showOrChannel == "" {
		showOrChannel = item.ChannelName
	}

	date := ""
	if !item.PublishedAt.IsZero() {
		date = item.PublishedAt.Format("2006-01-02")
	}

	wc := 0
	for _, s := range segments {
		wc += wordCount(s.Text)
	}

	modelStr := model
	if method == "captions" {
		modelStr = ""
	}

	return &File{
		Title:            item.Title,
		Source:           source,
		URL:              url,
		RSS:              item.RSSURL,
		ShowOrChannel:    showOrChannel,
		Date:             date,
		DurationSec:      item.DurationMs / 1000,
		Language:         item.Language,
		TranscriptMethod: method,
		Model:            modelStr,
		GeneratedAt:      time.Now().UTC().Format(time.RFC3339),
		WordCount:        wc,
		SegmentCount:     len(segments),
	}
}

// Write serialises File to <dir>/metadata.json.
func Write(dir string, f *File) error {
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "metadata.json"), append(data, '\n'), 0644)
}

func wordCount(s string) int {
	n := 0
	inWord := false
	for _, r := range s {
		if r == ' ' || r == '\t' || r == '\n' {
			if inWord {
				n++
				inWord = false
			}
		} else {
			inWord = true
		}
	}
	if inWord {
		n++
	}
	return n
}
