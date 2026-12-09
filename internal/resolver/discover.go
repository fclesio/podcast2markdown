package resolver

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/fclesio/podcast2markdown/internal/useragent"
)

// itunesResult is a single entry from the iTunes Search API.
type itunesResult struct {
	WrapperType    string `json:"wrapperType"`
	Kind           string `json:"kind"`
	CollectionName string `json:"collectionName"`
	TrackName      string `json:"trackName"`
	FeedURL        string `json:"feedUrl"`
}

type itunesResponse struct {
	ResultCount int            `json:"resultCount"`
	Results     []itunesResult `json:"results"`
}

// itunesSearchURL is overridable in tests.
var itunesSearchURL = "https://itunes.apple.com/search"

// DiscoverFeedURL finds an RSS feed URL for a podcast episode using the
// keyless iTunes Search API. It first searches episodes by title, then falls
// back to searching shows by name. Returns the best-matching feedUrl.
func DiscoverFeedURL(episodeTitle, showName string) (string, error) {
	// Pass 1: episode search — most precise, returns the show's feedUrl.
	if episodeTitle != "" {
		results, err := itunesSearch(map[string]string{
			"media":  "podcast",
			"entity": "podcastEpisode",
			"limit":  "25",
			"term":   episodeTitle,
		})
		if err == nil {
			if feed := matchEpisodeFeed(results, episodeTitle); feed != "" {
				return feed, nil
			}
			// No exact episode match but show name known: prefer a result
			// whose collection matches the show.
			if showName != "" {
				if feed := matchShowFeed(results, showName); feed != "" {
					return feed, nil
				}
			}
		}
	}

	// Pass 2: show search by name.
	if showName != "" {
		results, err := itunesSearch(map[string]string{
			"media":  "podcast",
			"entity": "podcast",
			"limit":  "25",
			"term":   showName,
		})
		if err == nil {
			if feed := matchShowFeed(results, showName); feed != "" {
				return feed, nil
			}
			for _, r := range results {
				if r.FeedURL != "" {
					return r.FeedURL, nil
				}
			}
		}
	}

	return "", fmt.Errorf("no RSS feed found via iTunes for episode %q / show %q", episodeTitle, showName)
}

func matchEpisodeFeed(results []itunesResult, episodeTitle string) string {
	want := normalizeTitle(episodeTitle)
	if want == "" {
		return ""
	}
	for _, r := range results {
		if r.FeedURL == "" {
			continue
		}
		got := normalizeTitle(r.TrackName)
		if got == "" {
			continue
		}
		if got == want || strings.Contains(want, got) || strings.Contains(got, want) {
			return r.FeedURL
		}
	}
	return ""
}

func matchShowFeed(results []itunesResult, showName string) string {
	want := normalizeTitle(showName)
	if want == "" {
		return ""
	}
	for _, r := range results {
		if r.FeedURL == "" {
			continue
		}
		got := normalizeTitle(r.CollectionName)
		if got == "" {
			continue
		}
		if got == want || strings.Contains(want, got) || strings.Contains(got, want) {
			return r.FeedURL
		}
	}
	return ""
}

func itunesSearch(params map[string]string) ([]itunesResult, error) {
	q := url.Values{}
	for k, v := range params {
		q.Set(k, v)
	}
	reqURL := itunesSearchURL + "?" + q.Encode()

	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", useragent.String)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("iTunes search returned %d", resp.StatusCode)
	}

	var out itunesResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("decode iTunes response: %w", err)
	}
	return out.Results, nil
}

var itunesLookupURL = "https://itunes.apple.com/lookup"

// LookupShowFeed returns the RSS feed of a show by its Apple Podcasts ID,
// the number after "id" in a podcasts.apple.com link.
func LookupShowFeed(showID string) (string, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest("GET", itunesLookupURL+"?id="+url.QueryEscape(showID), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", useragent.String)
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("iTunes lookup returned %d", resp.StatusCode)
	}
	var out itunesResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", fmt.Errorf("decode iTunes lookup: %w", err)
	}
	for _, r := range out.Results {
		if r.FeedURL != "" {
			return r.FeedURL, nil
		}
	}
	return "", fmt.Errorf("Apple Podcasts show %s has no public RSS feed", showID)
}
