package captions

import (
	"bufio"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/fclesio/podcast2markdown/internal/transcriber"
)

var reVTTTiming = regexp.MustCompile(`^(\d{2}:\d{2}:\d{2}\.\d{3})\s+-->\s+(\d{2}:\d{2}:\d{2}\.\d{3})`)
var reSRTTiming = regexp.MustCompile(`^(\d{2}:\d{2}:\d{2}[,\.]\d{3})\s+-->\s+(\d{2}:\d{2}:\d{2}[,\.]\d{3})`)
var reVTTTag = regexp.MustCompile(`<[^>]+>`)
var reNoise = regexp.MustCompile(`(?i)\[(music|applause|laughter|cheering|clapping|silence|inaudible)[^\]]*\]`)

// ParseVTT parses WebVTT caption data into transcriber segments.
func ParseVTT(data string) ([]transcriber.Segment, error) {
	return parseCaptions(data, reVTTTiming)
}

// ParseSRT parses SRT caption data into transcriber segments.
func ParseSRT(data string) ([]transcriber.Segment, error) {
	return parseCaptions(data, reSRTTiming)
}

func parseCaptions(data string, timingRe *regexp.Regexp) ([]transcriber.Segment, error) {
	var segs []transcriber.Segment
	scanner := bufio.NewScanner(strings.NewReader(data))

	var startMs, endMs int64
	var textLines []string
	inBlock := false

	flush := func() {
		if len(textLines) == 0 {
			return
		}
		text := cleanCaption(strings.Join(textLines, " "))
		if text != "" {
			segs = append(segs, transcriber.Segment{
				StartMs: startMs,
				EndMs:   endMs,
				Text:    text,
			})
		}
		textLines = nil
	}

	for scanner.Scan() {
		line := scanner.Text()

		if m := timingRe.FindStringSubmatch(line); m != nil {
			flush()
			var err error
			startMs, err = parseCaptionTime(m[1])
			if err != nil {
				inBlock = false
				continue
			}
			endMs, err = parseCaptionTime(m[2])
			if err != nil {
				inBlock = false
				continue
			}
			inBlock = true
			continue
		}

		if inBlock {
			if line == "" {
				flush()
				inBlock = false
			} else if !isNumericBlock(line) {
				textLines = append(textLines, line)
			}
		}
	}
	flush()

	return deduplicateSegs(segs), nil
}

// isNumericBlock returns true for SRT sequence numbers (lines containing only digits).
func isNumericBlock(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func deduplicateSegs(segs []transcriber.Segment) []transcriber.Segment {
	if len(segs) == 0 {
		return segs
	}
	out := []transcriber.Segment{segs[0]}
	for i := 1; i < len(segs); i++ {
		if segs[i].Text != segs[i-1].Text {
			out = append(out, segs[i])
		}
	}
	return out
}

// parseCaptionTime parses HH:MM:SS.mmm or HH:MM:SS,mmm into milliseconds.
func parseCaptionTime(s string) (int64, error) {
	s = strings.ReplaceAll(s, ",", ".")
	var h, m, sec, ms int
	_, err := fmt.Sscanf(s, "%d:%d:%d.%d", &h, &m, &sec, &ms)
	if err != nil {
		return 0, err
	}
	d := time.Duration(h)*time.Hour +
		time.Duration(m)*time.Minute +
		time.Duration(sec)*time.Second +
		time.Duration(ms)*time.Millisecond
	return d.Milliseconds(), nil
}

func cleanCaption(s string) string {
	s = reVTTTag.ReplaceAllString(s, "")
	s = reNoise.ReplaceAllString(s, "")
	return strings.TrimSpace(s)
}
