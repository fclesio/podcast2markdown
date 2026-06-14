package audio

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/fclesio/podcast2markdown/internal/content"
)

// ToWAV converts any audio file to a 16kHz mono WAV suitable for whisper.
// Caller is responsible for removing the returned temp file.
func ToWAV(inputPath string, stderr io.Writer) (string, error) {
	f, err := os.CreateTemp("", "podcast2markdown-wav-*.wav")
	if err != nil {
		return "", err
	}
	f.Close()

	wavPath := f.Name()
	cmd := exec.Command("ffmpeg",
		"-i", inputPath,
		"-ar", "16000",
		"-ac", "1",
		"-f", "wav",
		"-y",
		wavPath,
	)
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		os.Remove(wavPath)
		return "", fmt.Errorf("ffmpeg: %w", err)
	}
	return wavPath, nil
}

// EmbedM4AMetadata writes metadata into an M4A file using ffmpeg.
// Returns a new file path (ffmpeg requires a separate output file).
func EmbedM4AMetadata(inputPath string, item *content.Item, stderr io.Writer) (string, error) {
	if !isM4A(inputPath) {
		return inputPath, nil
	}

	outPath := strings.TrimSuffix(inputPath, ".m4a") + "_tagged.m4a"
	args := []string{"-i", inputPath}

	args = append(args, "-metadata", "title="+item.Title)

	switch item.Type {
	case content.TypePodcast:
		args = append(args, "-metadata", "artist="+item.Publisher)
		args = append(args, "-metadata", "album="+item.ShowName)
		args = append(args, "-metadata", "genre=Podcast")
		if item.EpisodeNumber > 0 {
			args = append(args, "-metadata", fmt.Sprintf("track=%d", item.EpisodeNumber))
		}
		if item.Season > 0 {
			args = append(args, "-metadata", fmt.Sprintf("disc=%d", item.Season))
		}
		// stik=21 marks as podcast content type
		args = append(args, "-metadata", "stik=21")
	case content.TypeYouTube:
		args = append(args, "-metadata", "artist="+item.ChannelName)
		args = append(args, "-metadata", "genre=YouTube")
		args = append(args, "-metadata", "comment="+item.VideoURL)
	}

	if !item.PublishedAt.IsZero() {
		args = append(args, "-metadata", "date="+item.PublishedAt.Format("2006-01-02"))
	}
	if item.Description != "" {
		desc := item.Description
		if len(desc) > 4096 {
			desc = desc[:4096]
		}
		args = append(args, "-metadata", "description="+desc)
	}

	artURL := item.CoverArtURL
	if artURL == "" {
		artURL = item.ShowCoverURL
	}
	if artURL != "" {
		args = append(args, "-metadata:s:v", "title=Cover Art",
			"-metadata:s:v", "comment=Cover (front)")
	}

	args = append(args, "-codec", "copy", "-y", outPath)

	cmd := exec.Command("ffmpeg", args...)
	cmd.Stderr = stderr
	if err := cmd.Run(); err != nil {
		return inputPath, fmt.Errorf("ffmpeg embed metadata: %w", err)
	}

	os.Remove(inputPath)
	os.Rename(outPath, inputPath)
	return inputPath, nil
}

func isM4A(path string) bool {
	lower := strings.ToLower(path)
	return strings.HasSuffix(lower, ".m4a") || strings.HasSuffix(lower, ".mp4")
}
