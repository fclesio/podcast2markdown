package content

import "time"

type MediaType string

const (
	TypePodcast MediaType = "podcast"
	TypeYouTube MediaType = "youtube"
	TypeLocal   MediaType = "local"
)

// Chapter is a named section with a start timestamp (YouTube videos).
type Chapter struct {
	StartMs int64
	Title   string
}

// Item is the unified metadata struct for any transcribed media.
type Item struct {
	Type MediaType

	// Common
	Title        string
	Description  string
	PublishedAt  time.Time
	DurationMs   int64
	Language     string
	EnclosureURL string
	CoverArtURL  string

	// Podcast-specific
	ShowName      string
	Publisher     string
	Season        int
	EpisodeNumber int
	EpisodeType   string
	Explicit      bool
	Keywords      []string
	SpotifyID     string
	SpotifyURL    string
	RSSURL        string
	GUID          string
	ShowCoverURL  string
	EnclosureType string
	// Origin says where a podcast item came from: "spotify" (default when
	// empty) or "apple". SourceURL is the link that was given, when it is not
	// a Spotify link.
	Origin    string
	SourceURL string

	// YouTube-specific
	ChannelName  string
	ChannelURL   string
	VideoID      string
	VideoURL     string
	CaptionsUsed bool
	Chapters     []Chapter
}
