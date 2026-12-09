package resolver

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/fclesio/podcast2markdown/internal/content"
)

var reVideoID = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

// ExpandYouTubeURL normalises user input into a full YouTube URL.
// Accepts a bare 11-char video ID, full URL, or shell-escaped URL.
func ExpandYouTubeURL(input string) string {
	input = strings.ReplaceAll(input, `\?`, "?")
	input = strings.ReplaceAll(input, `\=`, "=")
	if reVideoID.MatchString(input) {
		return "https://www.youtube.com/watch?v=" + input
	}
	return input
}

// ytdlp returns an exec.Cmd for yt-dlp, preferring uvx for automatic updates.
func ytdlp(args ...string) *exec.Cmd {
	if _, err := exec.LookPath("uvx"); err == nil {
		return exec.Command("uvx", append([]string{"yt-dlp"}, args...)...)
	}
	return exec.Command("yt-dlp", args...)
}

// CheckYtDlp verifies yt-dlp (or uvx) is installed and reachable.
func CheckYtDlp() error {
	if _, err := exec.LookPath("uvx"); err == nil {
		return nil
	}
	if _, err := exec.LookPath("yt-dlp"); err != nil {
		return fmt.Errorf("yt-dlp not found — install with: pip install yt-dlp  (or: pip install uv && uvx yt-dlp)")
	}
	return nil
}

type ytDlpInfo struct {
	ID          string             `json:"id"`
	Title       string             `json:"title"`
	Description string             `json:"description"`
	Channel     string             `json:"channel"`
	ChannelURL  string             `json:"channel_url"`
	Duration    float64            `json:"duration"`
	UploadDate  string             `json:"upload_date"`
	Language    string             `json:"language"`
	Thumbnail   string             `json:"thumbnail"`
	Subtitles   map[string][]ytSub `json:"subtitles"`
	AutoSubs    map[string][]ytSub `json:"automatic_captions"`
	Chapters    []ytChapter        `json:"chapters"`
}

type ytSub struct {
	URL  string `json:"url"`
	Ext  string `json:"ext"`
	Name string `json:"name"`
}

type ytChapter struct {
	StartTime float64 `json:"start_time"`
	Title     string  `json:"title"`
}

// YouTubeMeta fetches metadata for a YouTube URL via yt-dlp --dump-json.
func YouTubeMeta(videoURL string) (*content.Item, bool, error) {
	cmd := ytdlp("--dump-json", "--no-playlist", videoURL)
	out, err := cmd.Output()
	if err != nil {
		return nil, false, fmt.Errorf("yt-dlp metadata: %w", err)
	}

	var info ytDlpInfo
	if err := json.Unmarshal(out, &info); err != nil {
		return nil, false, fmt.Errorf("yt-dlp JSON parse: %w", err)
	}

	item := &content.Item{
		Type:        content.TypeYouTube,
		Title:       info.Title,
		Description: info.Description,
		Language:    originalLanguage(info),
		DurationMs:  int64(info.Duration * 1000),
		VideoID:     info.ID,
		VideoURL:    videoURL,
		ChannelName: info.Channel,
		ChannelURL:  info.ChannelURL,
		CoverArtURL: info.Thumbnail,
	}

	if info.UploadDate != "" {
		if t, err := time.Parse("20060102", info.UploadDate); err == nil {
			item.PublishedAt = t
		}
	}

	for _, ch := range info.Chapters {
		item.Chapters = append(item.Chapters, content.Chapter{
			StartMs: int64(ch.StartTime * 1000),
			Title:   ch.Title,
		})
	}

	hasCaptions := hasCaptionsForLang(info.Subtitles, info.AutoSubs, item.Language)
	return item, hasCaptions, nil
}

// normalizeLang reduces a language tag to its base code: "en-US" -> "en",
// "pt_BR" -> "pt". Whisper and the caption lookup both expect the base code.
func normalizeLang(l string) string {
	l = strings.ToLower(strings.TrimSpace(l))
	if i := strings.IndexAny(l, "-_"); i > 0 {
		l = l[:i]
	}
	return l
}

// originalLanguage returns the spoken language of a video: the language
// yt-dlp reports, else the one YouTube marks as the original ("xx-orig") of
// its automatic captions, else "" (unknown, whisper detects it).
func originalLanguage(info ytDlpInfo) string {
	if info.Language != "" {
		return normalizeLang(info.Language)
	}
	for k := range info.AutoSubs {
		if strings.HasSuffix(k, "-orig") {
			return normalizeLang(strings.TrimSuffix(k, "-orig"))
		}
	}
	return ""
}

// hasCaptionsForLang reports whether captions exist in the spoken language.
// YouTube offers automatic translations into many languages, so captions in
// any other language would be a machine translation, not a transcript; when
// the language is unknown no captions are used and whisper runs instead.
func hasCaptionsForLang(subs, autoSubs map[string][]ytSub, lang string) bool {
	if lang == "" {
		return false
	}
	for k := range subs {
		if normalizeLang(k) == lang {
			return true
		}
	}
	_, orig := autoSubs[lang+"-orig"]
	_, auto := autoSubs[lang]
	return orig || auto
}

// DownloadCaptions downloads captions in lang, the spoken language, as SRT to
// outDir: uploaded captions first, then YouTube's automatic ones. It never
// falls back to another language. Returns the SRT file path.
func DownloadCaptions(videoURL, outDir, lang string) (string, error) {
	if lang == "" || lang == "auto" {
		return "", fmt.Errorf("spoken language unknown, not using captions")
	}
	tries := []struct{ flag, langs string }{
		{"--write-sub", "^" + regexp.QuoteMeta(lang) + "([-_].*)?$"},
		{"--write-auto-sub", lang + "-orig"},
		{"--write-auto-sub", lang},
	}
	capsBase := outDir + "/caps"
	for _, t := range tries {
		cmd := ytdlp(t.flag, "--sub-langs", t.langs, "--sub-format", "srt",
			"--skip-download", "--no-playlist", "-o", capsBase, videoURL)
		_ = cmd.Run()
		matches, _ := filepath.Glob(capsBase + "*.srt")
		if len(matches) > 0 {
			return matches[0], nil
		}
	}
	return "", fmt.Errorf("no %s captions found", lang)
}

// DownloadYTVideo downloads the best video+audio stream as MP4 to the exact path provided.
func DownloadYTVideo(videoURL, dstPath string, stderr io.Writer) error {
	cmd := ytdlp("--no-playlist",
		"-f", "bv*[ext=mp4]+ba[ext=m4a]/b[ext=mp4]/b",
		"--merge-output-format", "mp4",
		"--no-progress",
		"-o", dstPath, videoURL)
	if stderr != nil {
		cmd.Stdout = stderr
		cmd.Stderr = stderr
	}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("yt-dlp video download: %w", err)
	}
	if _, err := os.Stat(dstPath); err != nil {
		// yt-dlp may have appended a different extension
		matches, _ := filepath.Glob(strings.TrimSuffix(dstPath, ".mp4") + ".*")
		if len(matches) > 0 {
			if err := os.Rename(matches[0], dstPath); err != nil {
				return err
			}
		} else {
			return fmt.Errorf("downloaded video not found at %s", dstPath)
		}
	}
	return nil
}

// DownloadYTAudio downloads the best audio stream to outDir.
// Returns the path of the downloaded file; caller handles cleanup.
func DownloadYTAudio(videoURL, outDir string, stderr io.Writer) (string, error) {
	// Use a temp base path to avoid collisions; yt-dlp appends the real extension
	f, err := os.CreateTemp(outDir, "ytaudio-*")
	if err != nil {
		return "", err
	}
	f.Close()
	os.Remove(f.Name())
	tmpl := f.Name() + ".%(ext)s"

	cmd := ytdlp("--no-playlist", "-f", "bestaudio/best", "--no-progress", "-o", tmpl, videoURL)
	if stderr != nil {
		cmd.Stdout = stderr
		cmd.Stderr = stderr
	}
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("yt-dlp audio download: %w", err)
	}

	matches, err := filepath.Glob(f.Name() + ".*")
	if err != nil || len(matches) == 0 {
		return "", fmt.Errorf("downloaded audio file not found at %s.*", f.Name())
	}
	return matches[0], nil
}
