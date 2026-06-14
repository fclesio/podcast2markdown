package id3

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	id3v2 "github.com/bogem/id3v2/v2"
	"github.com/fclesio/podcast2markdown/internal/content"
)

// Write embeds ID3v2.3 tags into an MP3 file.
// Skips silently if the file is not MP3 (M4A gets metadata via ffmpeg instead).
func Write(audioPath string, item *content.Item) error {
	if !isMP3(audioPath) {
		return nil
	}

	tag, err := id3v2.Open(audioPath, id3v2.Options{Parse: false})
	if err != nil {
		return fmt.Errorf("id3 open: %w", err)
	}
	defer tag.Close()

	tag.SetVersion(3)
	tag.SetTitle(item.Title)
	tag.SetGenre("Podcast")

	switch item.Type {
	case content.TypePodcast:
		tag.SetArtist(item.Publisher)
		tag.SetAlbum(item.ShowName)
		if item.EpisodeNumber > 0 {
			tag.AddTextFrame(tag.CommonID("Track number/Position in set"),
				id3v2.EncodingUTF8, fmt.Sprintf("%d", item.EpisodeNumber))
		}
		if item.Season > 0 {
			tag.AddTextFrame(tag.CommonID("Part of a set"),
				id3v2.EncodingUTF8, fmt.Sprintf("%d", item.Season))
		}
		if item.SpotifyURL != "" {
			tag.AddFrame(tag.CommonID("Official audio source URL"),
				id3v2.TextFrame{Encoding: id3v2.EncodingUTF8, Text: item.SpotifyURL})
		}
	case content.TypeYouTube:
		tag.SetArtist(item.ChannelName)
		tag.SetAlbum(item.ChannelName)
		if item.VideoURL != "" {
			tag.AddFrame(tag.CommonID("Official audio source URL"),
				id3v2.TextFrame{Encoding: id3v2.EncodingUTF8, Text: item.VideoURL})
		}
	}

	if !item.PublishedAt.IsZero() {
		tag.AddTextFrame(tag.CommonID("Recording time"),
			id3v2.EncodingUTF8, item.PublishedAt.Format("2006-01-02"))
	}
	if item.Description != "" {
		desc := item.Description
		if len(desc) > 65535 {
			desc = desc[:65535]
		}
		tag.AddCommentFrame(id3v2.CommentFrame{
			Encoding:    id3v2.EncodingUTF8,
			Language:    "eng",
			Description: "",
			Text:        desc,
		})
	}

	// Cover art
	artURL := item.CoverArtURL
	if artURL == "" {
		artURL = item.ShowCoverURL
	}
	if artURL != "" {
		if data, mime, err := fetchImage(artURL); err == nil {
			tag.AddAttachedPicture(id3v2.PictureFrame{
				Encoding:    id3v2.EncodingUTF8,
				MimeType:    mime,
				PictureType: id3v2.PTFrontCover,
				Description: "Cover",
				Picture:     data,
			})
		}
	}

	return tag.Save()
}

func isMP3(path string) bool {
	lower := strings.ToLower(path)
	return strings.HasSuffix(lower, ".mp3")
}

func fetchImage(u string) ([]byte, string, error) {
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Get(u)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", err
	}
	mime := resp.Header.Get("Content-Type")
	if mime == "" {
		mime = "image/jpeg"
	}
	return data, mime, nil
}
