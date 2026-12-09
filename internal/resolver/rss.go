package resolver

import (
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/fclesio/podcast2markdown/internal/content"
	"github.com/fclesio/podcast2markdown/internal/useragent"
	"github.com/mmcdole/gofeed"
)

// FetchAndMatch fetches an RSS feed and finds the matching episode.
// Matching priority: GUID match -> title match -> publish date proximity.
// Returns ErrNoEnclosure if the episode is found but has no enclosure URL.
func FetchAndMatch(rssURL, episodeTitle string, publishedAt time.Time) (*content.Item, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequest("GET", rssURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", useragent.String)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch RSS %s: %w", rssURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("RSS feed returned %d", resp.StatusCode)
	}

	fp := gofeed.NewParser()
	feed, err := fp.Parse(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("parse RSS: %w", err)
	}

	if len(feed.Items) == 0 {
		return nil, fmt.Errorf("RSS feed has no items")
	}

	item := matchItem(feed.Items, episodeTitle, publishedAt)
	if item == nil {
		return nil, fmt.Errorf("no matching episode found in RSS feed")
	}

	ep := &content.Item{
		Type:   content.TypePodcast,
		RSSURL: rssURL,
	}

	if item.GUID != "" {
		ep.GUID = item.GUID
	}
	ep.Title = item.Title
	if item.Description != "" {
		ep.Description = item.Description
	}
	if item.Content != "" && len(item.Content) > len(ep.Description) {
		ep.Description = item.Content
	}
	if item.PublishedParsed != nil {
		ep.PublishedAt = *item.PublishedParsed
	}

	// itunes extensions
	if item.ITunesExt != nil {
		ep.EpisodeType = item.ITunesExt.EpisodeType
		if item.ITunesExt.Season != "" {
			fmt.Sscanf(item.ITunesExt.Season, "%d", &ep.Season)
		}
		if item.ITunesExt.Episode != "" {
			fmt.Sscanf(item.ITunesExt.Episode, "%d", &ep.EpisodeNumber)
		}
		ep.Explicit = strings.ToLower(item.ITunesExt.Explicit) == "yes" ||
			item.ITunesExt.Explicit == "true"
		if item.ITunesExt.Duration != "" {
			ep.DurationMs = parseDurationToMs(item.ITunesExt.Duration)
		}
		if item.ITunesExt.Keywords != "" {
			ep.Keywords = splitKeywords(item.ITunesExt.Keywords)
		}
		if item.ITunesExt.Image != "" {
			ep.CoverArtURL = item.ITunesExt.Image
		}
	}

	// feed-level show metadata
	ep.ShowName = feed.Title
	if feed.ITunesExt != nil {
		ep.Publisher = feed.ITunesExt.Author
		if ep.Publisher == "" && feed.ITunesExt.Owner != nil {
			ep.Publisher = feed.ITunesExt.Owner.Name
		}
		if feed.ITunesExt.Image != "" {
			ep.ShowCoverURL = feed.ITunesExt.Image
		}
	}
	if ep.Publisher == "" && len(feed.Authors) > 0 {
		ep.Publisher = feed.Authors[0].Name
	}

	if feed.Language != "" {
		ep.Language = feed.Language
	}

	// enclosure
	if len(item.Enclosures) == 0 {
		return nil, &ErrNoEnclosure{Title: ep.Title}
	}
	ep.EnclosureURL = item.Enclosures[0].URL
	ep.EnclosureType = item.Enclosures[0].Type

	return ep, nil
}

// ErrNoEnclosure is returned when an RSS item has no enclosure.
type ErrNoEnclosure struct {
	Title string
}

func (e *ErrNoEnclosure) Error() string {
	return fmt.Sprintf("episode %q has no enclosure URL in RSS feed", e.Title)
}

func matchItem(items []*gofeed.Item, title string, publishedAt time.Time) *gofeed.Item {
	normalTitle := normalizeTitle(title)

	// Pass 1: exact title match
	if normalTitle != "" {
		for _, item := range items {
			if normalizeTitle(item.Title) == normalTitle {
				return item
			}
		}
	}

	// Pass 1.5: substring match — handles Spotify appending " - Show Name" to the episode title
	if normalTitle != "" {
		for _, item := range items {
			itemNorm := normalizeTitle(item.Title)
			if itemNorm == "" {
				continue
			}
			// RSS title contained in Spotify title, or Spotify title contained in RSS title
			if strings.Contains(normalTitle, itemNorm) || strings.Contains(itemNorm, normalTitle) {
				return item
			}
		}
	}

	// Pass 2: closest publish date within 48h
	if !publishedAt.IsZero() {
		var best *gofeed.Item
		bestDiff := time.Duration(1<<63 - 1)
		for _, item := range items {
			if item.PublishedParsed == nil {
				continue
			}
			diff := item.PublishedParsed.Sub(publishedAt)
			if diff < 0 {
				diff = -diff
			}
			if diff < 48*time.Hour && diff < bestDiff {
				bestDiff = diff
				best = item
			}
		}
		if best != nil {
			return best
		}
	}

	// Pass 3: first item (newest episode heuristic)
	return items[0]
}

func normalizeTitle(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func parseDurationToMs(s string) int64 {
	parts := strings.Split(s, ":")
	var total int64
	for _, p := range parts {
		var v int64
		fmt.Sscanf(p, "%d", &v)
		total = total*60 + v
	}
	return total * 1000
}

func splitKeywords(s string) []string {
	var out []string
	for _, k := range strings.Split(s, ",") {
		k = strings.TrimSpace(k)
		if k != "" {
			out = append(out, k)
		}
	}
	return out
}
