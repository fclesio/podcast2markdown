package renderer

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/fclesio/podcast2markdown/internal/content"
	"github.com/fclesio/podcast2markdown/internal/transcriber"
)



const defaultBlockWords = 200

// Options controls transcript rendering.
type Options struct {
	NoTimestamps     bool
	BlockWords       int
	CleanFn          func(string) string
	CleanConcurrency int
}

type block struct {
	startMs int64
	text    string
}

// Render produces transcript.md content.
func Render(item *content.Item, segments []transcriber.Segment, opts Options) string {
	var b strings.Builder
	writeHeader(&b, item)
	writeShowNotes(&b, item)
	writeTranscript(&b, segments, item.Chapters, opts)
	return b.String()
}

func writeHeader(b *strings.Builder, item *content.Item) {
	b.WriteString("# " + item.Title + "\n\n")

	switch item.Type {
	case content.TypeYouTube:
		if item.ChannelName != "" {
			b.WriteString("**Channel:** " + item.ChannelName + "\n")
		}
		if item.ChannelURL != "" {
			b.WriteString("**Channel URL:** " + item.ChannelURL + "\n")
		}
	case content.TypePodcast:
		if item.ShowName != "" {
			b.WriteString("**Show:** " + item.ShowName + "\n")
		}
		if item.Publisher != "" {
			b.WriteString("**Publisher:** " + item.Publisher + "\n")
		}
	}

	if !item.PublishedAt.IsZero() {
		b.WriteString("**Date:** " + item.PublishedAt.Format("2006-01-02") + "\n")
	}
	if item.DurationMs > 0 {
		b.WriteString("**Duration:** " + fmtDuration(item.DurationMs) + "\n")
	}

	if item.Type == content.TypePodcast {
		if item.Season > 0 && item.EpisodeNumber > 0 {
			b.WriteString(fmt.Sprintf("**Season:** %d  **Episode:** %d\n", item.Season, item.EpisodeNumber))
		} else if item.EpisodeNumber > 0 {
			b.WriteString(fmt.Sprintf("**Episode:** %d\n", item.EpisodeNumber))
		}
	}

	switch item.Type {
	case content.TypeYouTube:
		if item.VideoURL != "" {
			b.WriteString("**URL:** " + item.VideoURL + "\n")
		}
		if item.CaptionsUsed {
			b.WriteString("**Transcript:** captions\n")
		} else {
			b.WriteString("**Transcript:** whisper\n")
		}
	case content.TypePodcast:
		if item.SpotifyURL != "" {
			b.WriteString("**URL:** " + item.SpotifyURL + "\n")
		} else if item.SourceURL != "" {
			b.WriteString("**URL:** " + item.SourceURL + "\n")
		}
		if item.RSSURL != "" {
			b.WriteString("**RSS:** " + item.RSSURL + "\n")
		}
	}

	if item.Language != "" {
		b.WriteString("**Language:** " + item.Language + "\n")
	}
	b.WriteString("\n---\n\n")
}

func writeShowNotes(b *strings.Builder, item *content.Item) {
	if item.Description == "" {
		return
	}
	b.WriteString("## Show Notes\n\n")
	b.WriteString(stripHTML(item.Description))
	b.WriteString("\n\n---\n\n")
}

func writeTranscript(b *strings.Builder, segments []transcriber.Segment, chapters []content.Chapter, opts Options) {
	b.WriteString("## Transcript\n\n")
	if len(segments) == 0 {
		b.WriteString("_No transcript available._\n")
		return
	}

	blocks := buildWordCountBlocks(segments, opts.BlockWords)
	blocks = cleanBlocksParallel(blocks, opts)

	nextChapter := 0
	for _, bl := range blocks {
		for nextChapter < len(chapters) && bl.startMs >= chapters[nextChapter].StartMs {
			fmt.Fprintf(b, "\n### %s\n\n", chapters[nextChapter].Title)
			nextChapter++
		}
		writeBlock(b, bl, opts.NoTimestamps)
	}
}

func buildWordCountBlocks(segments []transcriber.Segment, limit int) []block {
	if limit <= 0 {
		limit = defaultBlockWords
	}
	var blocks []block
	var cur []transcriber.Segment
	wordCount := 0
	for _, seg := range segments {
		w := len(strings.Fields(seg.Text))
		if wordCount+w > limit && len(cur) > 0 {
			blocks = append(blocks, block{startMs: cur[0].StartMs, text: joinText(cur)})
			cur = nil
			wordCount = 0
		}
		cur = append(cur, seg)
		wordCount += w
	}
	if len(cur) > 0 {
		blocks = append(blocks, block{startMs: cur[0].StartMs, text: joinText(cur)})
	}
	return blocks
}

func cleanBlocksParallel(blocks []block, opts Options) []block {
	if opts.CleanFn == nil || len(blocks) == 0 {
		return blocks
	}
	concurrency := opts.CleanConcurrency
	if concurrency <= 0 {
		concurrency = 4
	}
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup
	for i := range blocks {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int) {
			defer wg.Done()
			defer func() { <-sem }()
			blocks[i].text = opts.CleanFn(blocks[i].text)
		}(i)
	}
	wg.Wait()
	out := blocks[:0]
	for _, bl := range blocks {
		if strings.TrimSpace(bl.text) != "" {
			out = append(out, bl)
		}
	}
	return out
}

func writeBlock(b *strings.Builder, bl block, noTimestamps bool) {
	if !noTimestamps {
		b.WriteString("[" + fmtTimestamp(bl.startMs) + "] ")
	}
	b.WriteString(bl.text + "\n\n")
}

func joinText(segs []transcriber.Segment) string {
	var parts []string
	for _, s := range segs {
		if t := strings.TrimSpace(s.Text); t != "" {
			parts = append(parts, t)
		}
	}
	return strings.Join(parts, " ")
}

func fmtTimestamp(ms int64) string {
	d := time.Duration(ms) * time.Millisecond
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}

func fmtDuration(ms int64) string {
	d := time.Duration(ms) * time.Millisecond
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}

func stripHTML(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			b.WriteRune(r)
		}
	}
	out := b.String()
	for strings.Contains(out, "\n\n\n") {
		out = strings.ReplaceAll(out, "\n\n\n", "\n\n")
	}
	return strings.TrimSpace(out)
}
