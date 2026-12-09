package cmd

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	htmlpkg "html"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/fclesio/podcast2markdown/internal/audio"
	"github.com/fclesio/podcast2markdown/internal/captions"
	"github.com/fclesio/podcast2markdown/internal/config"
	"github.com/fclesio/podcast2markdown/internal/content"
	"github.com/fclesio/podcast2markdown/internal/id3"
	"github.com/fclesio/podcast2markdown/internal/llm"
	"github.com/fclesio/podcast2markdown/internal/metadata"
	"github.com/fclesio/podcast2markdown/internal/model"
	"github.com/fclesio/podcast2markdown/internal/renderer"
	"github.com/fclesio/podcast2markdown/internal/resolver"
	"github.com/fclesio/podcast2markdown/internal/transcriber"
	"github.com/fclesio/podcast2markdown/internal/useragent"
	"github.com/spf13/cobra"
)

var version = "dev"

const (
	defaultOutputDir = "./podcast2markdown-output"
	envOutputDir     = "PODCAST2MARKDOWN_OUTPUT"
	envModelPath     = "PODCAST2MARKDOWN_MODEL"
	// repoModelPath is the in-tree location `just model` writes to. Preferred
	// when present so a source checkout does not re-download the model.
	repoModelPath = "third_party/whisper.cpp/models/ggml-base.bin"
)

var (
	flagModel          string
	flagLang           string
	flagOutput         string
	flagSaveMedia      bool
	flagDownloadVideo  bool
	flagNoTimestamps   bool
	flagBlockWords     int
	flagLLM            string
	flagLLMConcurrency int
	flagVerbose        bool
	flagRSS            string
	flagForceWhisper   bool
	flagFromFile       string
	flagForce          bool
)

// defaultModelPath returns the model location used when --model is omitted.
// Precedence: $PODCAST2MARKDOWN_MODEL, an existing in-tree model under third_party/,
// then a stable per-user path that is independent of the working directory.
func defaultModelPath() string {
	if v := os.Getenv(envModelPath); v != "" {
		return v
	}
	if fi, err := os.Stat(repoModelPath); err == nil && fi.Size() == model.Size {
		return repoModelPath
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return repoModelPath
	}
	return filepath.Join(home, ".local", "share", "podcast2markdown", "models", "ggml-base.bin")
}

var (
	reYouTube = regexp.MustCompile(`(?i)(youtu\.be/|youtube\.com/(watch|shorts|live|embed))`)
	reSpotify = regexp.MustCompile(`open\.spotify\.com/episode/([A-Za-z0-9]+)`)
	reApple   = regexp.MustCompile(`(?i)podcasts\.apple\.com/.*/id(\d+)`)
	reAppleEp = regexp.MustCompile(`[?&]i=(\d+)`)
	reYTID    = regexp.MustCompile(`(?i)(?:[?&]v=|youtu\.be/|/(?:shorts|live|embed)/)([A-Za-z0-9_-]{11})`)
)

// alreadyDoneError reports an item skipped because its folder already holds
// a finished transcript.
type alreadyDoneError struct{ dir string }

func (e *alreadyDoneError) Error() string {
	return fmt.Sprintf("already done: %s (use --force to redo)", e.dir)
}

// checkLegacyDone recognises a finished folder written by v0.1.0, which named
// folders without the "__<id>" suffix. The folder only counts when its
// metadata.json URL contains id, so a different item with the same title is
// not mistaken for it.
func checkLegacyDone(base, legacyName, id string) error {
	if flagForce || legacyName == "" || id == "" {
		return nil
	}
	dir := filepath.Join(base, legacyName)
	if _, err := os.Stat(filepath.Join(dir, "transcript.md")); err != nil {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(dir, "metadata.json"))
	if err != nil {
		return nil
	}
	var meta struct {
		URL string `json:"url"`
	}
	if json.Unmarshal(data, &meta) != nil || !strings.Contains(meta.URL, id) {
		return nil
	}
	return &alreadyDoneError{dir: dir}
}

// checkDone returns an *alreadyDoneError when a folder for id under base
// already has transcript.md and metadata.json, unless --force is set.
func checkDone(base, id string) error {
	id = sanitizeID(id)
	if flagForce || id == "" {
		return nil
	}
	entries, err := os.ReadDir(base)
	if err != nil {
		return nil
	}
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() || (name != id && !strings.HasSuffix(name, "__"+id)) {
			continue
		}
		dir := filepath.Join(base, name)
		_, terr := os.Stat(filepath.Join(dir, "transcript.md"))
		_, merr := os.Stat(filepath.Join(dir, "metadata.json"))
		if terr == nil && merr == nil {
			return &alreadyDoneError{dir: dir}
		}
	}
	return nil
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:     "podcast2markdown <URL|FILE>... | --from-file <list>",
	Short:   "Transcribe YouTube videos and podcast episodes to Markdown",
	Version: version,
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 && flagFromFile == "" {
			return fmt.Errorf("give at least one URL or file, or a list with --from-file")
		}
		return nil
	},
	RunE: run,
}

func init() {
	rootCmd.Flags().StringVar(&flagModel, "model",
		"", "ggml whisper model path (default: $PODCAST2MARKDOWN_MODEL, ./third_party/whisper.cpp/models/ggml-base.bin, or ~/.local/share/podcast2markdown/models/ggml-base.bin; auto-downloaded on first run)")
	rootCmd.Flags().StringVar(&flagLang, "lang", "",
		"Language override: en, pt, de, auto (default: detected)")
	rootCmd.Flags().StringVarP(&flagOutput, "output", "o", "",
		"Output directory (default ./podcast2markdown-output/ or $PODCAST2MARKDOWN_OUTPUT)")
	rootCmd.Flags().BoolVar(&flagSaveMedia, "save-media", false,
		"Keep downloaded media: Spotify -> episode.<ext>, YouTube -> audio.<ext>, local -> copy of input")
	rootCmd.Flags().BoolVar(&flagDownloadVideo, "download-video", false,
		"Download and save video.mp4 for YouTube (independent of --save-media)")
	rootCmd.Flags().BoolVar(&flagNoTimestamps, "no-timestamps", false,
		"Omit [HH:MM:SS] from transcript paragraph headers")
	rootCmd.Flags().IntVar(&flagBlockWords, "block-words", 200,
		"Target words per paragraph (default 200)")
	rootCmd.Flags().StringVar(&flagLLM, "llm", "",
		"Ollama model name to clean transcript (e.g. llama3.2:3b). Off by default.")
	rootCmd.Flags().IntVar(&flagLLMConcurrency, "llm-concurrency", 4,
		"Parallel LLM calls for transcript cleaning")
	rootCmd.Flags().BoolVarP(&flagVerbose, "verbose", "V", false,
		"Show ffmpeg, whisper, yt-dlp details")
	rootCmd.Flags().StringVar(&flagRSS, "rss", "",
		"RSS feed URL override for Spotify episodes (auto-discovered via iTunes when omitted)")
	rootCmd.Flags().BoolVar(&flagForceWhisper, "force-whisper", false,
		"Always use whisper, even if YouTube captions are available")
	rootCmd.Flags().BoolVar(&flagForce, "force", false,
		"Process items again even when their folder already has a transcript")
	rootCmd.Flags().StringVar(&flagFromFile, "from-file", "",
		"Read inputs from a file, one URL or path per line; blank lines and lines starting with # are skipped. Use - for stdin")
}

// readInputList reads one input per line from path ("-" means stdin),
// skipping blank lines and lines that start with #.
func readInputList(path string) ([]string, error) {
	var r io.Reader = os.Stdin
	if path != "-" {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		r = f
	}
	var inputs []string
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		inputs = append(inputs, line)
	}
	return inputs, sc.Err()
}

func resolveOutputBase() string {
	if flagOutput != "" {
		return flagOutput
	}
	if v := os.Getenv(envOutputDir); v != "" {
		return v
	}
	cfg := config.Load()
	if cfg.DefaultOutputDir != "" {
		return cfg.DefaultOutputDir
	}
	// First run: prompt when stdin and stderr are both TTYs.
	if isTTY(os.Stdin) && isTTY(os.Stderr) {
		dir := config.PromptOutputDir(defaultOutputDir)
		cfg.DefaultOutputDir = dir
		_ = config.Save(cfg)
		return dir
	}
	return defaultOutputDir
}

func run(cmd *cobra.Command, args []string) error {
	// Arguments were valid; from here on an error is about the input or the
	// network, and the usage text would only bury it.
	cmd.SilenceUsage = true

	inputs := args
	if flagFromFile != "" {
		list, err := readInputList(flagFromFile)
		if err != nil {
			return fmt.Errorf("read --from-file: %w", err)
		}
		inputs = append(inputs, list...)
	}
	if len(inputs) == 0 {
		return fmt.Errorf("no inputs: %s has no URLs or paths", flagFromFile)
	}

	if flagLLM != "" {
		if err := llm.Check(flagLLM, ""); err != nil {
			return fmt.Errorf("--llm: %w", err)
		}
	}

	defer transcriber.Close()

	base := resolveOutputBase()
	if flagOutput == "" && os.Getenv(envOutputDir) == "" {
		fmt.Fprintf(os.Stderr, "output -> %s/ (override with -o or $%s)\n", base, envOutputDir)
	}

	if len(inputs) == 1 {
		err := runOne(inputs[0], base)
		var done *alreadyDoneError
		if errors.As(err, &done) {
			fmt.Fprintln(os.Stderr, done.Error())
			return nil
		}
		return err
	}
	return runBatch(inputs, base, runOne)
}

// inBatch is set while runBatch runs, so per-item hints are printed once at
// the end instead of after every item.
var inBatch bool

// failedListName is written to the output folder after a run with several
// inputs, holding the ones that failed, ready for --from-file.
const failedListName = "failed.txt"

// runBatch processes every input, carrying on past failures. It prints a
// summary, writes the failed inputs to failed.txt in base (removing a stale
// one when nothing failed) and returns an error when any input failed.
func runBatch(inputs []string, base string, runItem func(input, base string) error) error {
	inBatch = true
	defer func() { inBatch = false }()
	var failed []string
	skipped := 0
	for i, input := range inputs {
		fmt.Fprintf(os.Stderr, "\n==> [%d/%d] %s\n", i+1, len(inputs), input)
		err := runItem(input, base)
		var done *alreadyDoneError
		switch {
		case errors.As(err, &done):
			fmt.Fprintf(os.Stderr, "[%d/%d] skipped, %v\n", i+1, len(inputs), err)
			skipped++
		case err != nil:
			fmt.Fprintf(os.Stderr, "[%d/%d] failed: %v\n", i+1, len(inputs), err)
			failed = append(failed, input)
		}
	}

	ok := len(inputs) - len(failed) - skipped
	fmt.Fprintf(os.Stderr, "\ndone: %d ok, %d skipped, %d failed\n", ok, skipped, len(failed))
	if ok > 0 {
		fmt.Fprintf(os.Stderr, "summarise any of them with /pod2md <folder>/transcript.md\n")
	}

	listPath := filepath.Join(base, failedListName)
	if len(failed) == 0 {
		os.Remove(listPath)
		return nil
	}
	body := "# podcast2markdown: inputs that failed on " + time.Now().Format(time.RFC3339) + "\n" +
		strings.Join(failed, "\n") + "\n"
	if err := os.MkdirAll(base, 0755); err == nil {
		if err := os.WriteFile(listPath, []byte(body), 0644); err == nil {
			fmt.Fprintf(os.Stderr, "retry them with: podcast2markdown --from-file %s\n", listPath)
		}
	}
	return fmt.Errorf("%d of %d items failed", len(failed), len(inputs))
}

// runOne processes a single URL or file path.
func runOne(input, base string) error {
	input = resolver.ExpandYouTubeURL(input)

	switch {
	case reYouTube.MatchString(input):
		if m := reYTID.FindStringSubmatch(input); m != nil {
			if err := checkDone(base, m[1]); err != nil {
				return err
			}
		}
		return runYouTube(input, base)
	case reSpotify.MatchString(input):
		if err := checkDone(base, reSpotify.FindStringSubmatch(input)[1]); err != nil {
			return err
		}
		return runSpotify(input, base)
	case reApple.MatchString(input):
		if m := reAppleEp.FindStringSubmatch(input); m != nil {
			if err := checkDone(base, m[1]); err != nil {
				return err
			}
		}
		return runApple(input, base)
	case (strings.HasPrefix(input, "http://") || strings.HasPrefix(input, "https://")) && audioURLExt(input) != "":
		if err := checkDone(base, shortHash(input)); err != nil {
			return err
		}
		return runAudioURL(input, base)
	case strings.HasPrefix(input, "http://") || strings.HasPrefix(input, "https://"):
		return fmt.Errorf("this kind of link is not supported: use a YouTube, Spotify or Apple Podcasts episode link, a direct link to an audio file, or a file on your computer")
	default:
		if _, err := os.Stat(input); err == nil {
			return runLocalFile(input, base)
		}
		return fmt.Errorf("unrecognized input: %q — provide a YouTube URL, Spotify or Apple Podcasts episode URL, audio file link, local audio file path, or bare YouTube video ID", input)
	}
}

// runYouTube handles any youtube.com or youtu.be URL.
func runYouTube(videoURL, base string) (err error) {
	if err := resolver.CheckYtDlp(); err != nil {
		return err
	}

	p := newProgress("fetch")
	p.set("youtube metadata")
	item, hasCaptions, err := resolver.YouTubeMeta(videoURL)
	if err != nil {
		p.fail()
		return fmt.Errorf("YouTube metadata: %w", err)
	}
	if flagLang != "" {
		item.Language = flagLang
	}
	p.done(item.Title)
	if err := checkDone(base, item.VideoID); err != nil {
		return err
	}
	if err := checkLegacyDone(base, sanitizePath(item.Title), item.VideoID); err != nil {
		return err
	}

	outDir := filepath.Join(base, itemDirName(item.Title, item.VideoID))
	cleanupOut, err := prepareOutDir(outDir)
	if err != nil {
		return err
	}
	defer cleanupOut(&err)

	var segments []transcriber.Segment
	if hasCaptions && !flagForceWhisper {
		p := newProgress("captions")
		p.set("downloading")
		srtPath, err := resolver.DownloadCaptions(videoURL, outDir, item.Language)
		if err == nil {
			data, rerr := os.ReadFile(srtPath)
			if rerr == nil {
				segments, _ = captions.ParseSRT(string(data))
				os.Remove(srtPath)
				item.CaptionsUsed = true
				p.done(fmt.Sprintf("%d segments", len(segments)))
			} else {
				p.fail()
			}
		} else {
			p.set("unavailable, falling back to whisper")
			p.fail()
		}
	}

	videoPath := ""
	if flagDownloadVideo {
		p := newProgress("download")
		p.set("video.mp4")
		videoPath = filepath.Join(outDir, "video.mp4")
		if err := resolver.DownloadYTVideo(videoURL, videoPath, verboseWriter()); err != nil {
			p.fail()
			return fmt.Errorf("download video: %w", err)
		}
		p.done("saved")
	}

	needTranscript := len(segments) == 0
	if needTranscript || flagSaveMedia {
		// Whisper can read the saved video directly, so only fetch the
		// audio track when it is kept or when there is no video to use.
		mediaPath := videoPath
		if flagSaveMedia || mediaPath == "" {
			mediaPath, err = downloadYouTubeAudio(videoURL, outDir)
			if err != nil {
				return err
			}
			if flagSaveMedia {
				_, _ = audio.EmbedM4AMetadata(mediaPath, item, verboseWriter())
			} else {
				defer os.Remove(mediaPath)
			}
		}
		if needTranscript {
			segments, err = transcribeAudio(mediaPath, item.Language)
			if err != nil {
				return err
			}
		}
	}

	return finalise(item, segments, outDir)
}

// downloadYouTubeAudio fetches the audio track. With --save-media it is kept
// as audio.<ext>; otherwise it is a temporary file the caller removes.
func downloadYouTubeAudio(videoURL, outDir string) (string, error) {
	p := newProgress("download")
	if flagSaveMedia {
		p.set("audio")
	} else {
		p.set("audio (temp)")
	}
	tmpPath, err := resolver.DownloadYTAudio(videoURL, outDir, verboseWriter())
	if err != nil {
		p.fail()
		return "", fmt.Errorf("download audio: %w", err)
	}
	if !flagSaveMedia {
		p.done("ready")
		return tmpPath, nil
	}
	dst := filepath.Join(outDir, "audio"+filepath.Ext(tmpPath))
	if err := os.Rename(tmpPath, dst); err != nil {
		p.fail()
		os.Remove(tmpPath)
		return "", fmt.Errorf("save audio: %w", err)
	}
	p.done(filepath.Base(dst))
	return dst, nil
}

// runSpotify resolves a Spotify episode to its RSS feed (auto-discovering the
// feed via the iTunes Search API when --rss is omitted) and processes it.
func runSpotify(spotifyURL, base string) error {
	m := reSpotify.FindStringSubmatch(spotifyURL)
	if len(m) < 2 {
		return fmt.Errorf("not a valid Spotify episode URL: %s", spotifyURL)
	}
	episodeID := m[1]

	p := newProgress("fetch")
	p.set("spotify metadata")
	episodeTitle, showName := scrapeSpotifyMeta(spotifyURL)
	if episodeTitle != "" {
		p.set(fmt.Sprintf("matched %q", episodeTitle))
	}

	rssURL := flagRSS
	if rssURL == "" {
		p.set("discovering RSS feed")
		discovered, derr := resolver.DiscoverFeedURL(episodeTitle, showName)
		if derr != nil {
			p.fail()
			return fmt.Errorf("could not auto-discover RSS feed: %w\nPass it manually with --rss <feed-url> (find it on Apple Podcasts or the show's website).", derr)
		}
		rssURL = discovered
		p.set(fmt.Sprintf("RSS %s", rssURL))
	}

	p.set("RSS")
	item, err := resolver.FetchAndMatch(rssURL, episodeTitle, time.Time{})
	if err != nil {
		p.fail()
		if _, ok := err.(*resolver.ErrNoEnclosure); ok {
			return fmt.Errorf("episode found but RSS feed has no audio enclosure")
		}
		return fmt.Errorf("RSS: %w", err)
	}
	item.SpotifyID = episodeID
	item.SpotifyURL = spotifyURL
	item.RSSURL = rssURL
	if err := checkLegacyDone(base, sanitizePath(item.ShowName+"_"+item.Title), episodeID); err != nil {
		p.done(item.Title)
		return err
	}
	if flagLang != "" {
		item.Language = flagLang
	}
	p.done(item.Title)

	return runPodcastItem(item, base, episodeID)
}

// runApple handles a podcasts.apple.com episode link: the show's feed comes
// from the iTunes lookup by show ID, the episode title from the episode page
// (Apple's API does not look up episodes by ID), and the episode itself is
// then matched in the feed like a Spotify one.
func runApple(appleURL, base string) error {
	show := reApple.FindStringSubmatch(appleURL)
	ep := reAppleEp.FindStringSubmatch(appleURL)
	if show == nil || ep == nil {
		return fmt.Errorf("this Apple Podcasts link points to a show, not an episode: open the episode and copy its link (it has ?i=<number>)")
	}

	p := newProgress("fetch")
	p.set("apple podcasts page")
	page, err := fetchPage(appleURL)
	if err != nil {
		p.fail()
		return fmt.Errorf("Apple Podcasts page: %w", err)
	}
	title := strings.TrimSpace(htmlpkg.UnescapeString(metaContent(page, "og:title")))
	if title == "" {
		p.fail()
		return fmt.Errorf("could not read the episode title from the Apple Podcasts page")
	}
	p.set(fmt.Sprintf("matched %q", title))

	rssURL := flagRSS
	if rssURL == "" {
		rssURL, err = resolver.LookupShowFeed(show[1])
		if err != nil {
			p.fail()
			return fmt.Errorf("find the show's feed: %w\nPass it manually with --rss <feed-url>.", err)
		}
	}
	p.set(fmt.Sprintf("RSS %s", rssURL))
	item, err := resolver.FetchAndMatch(rssURL, title, time.Time{})
	if err != nil {
		p.fail()
		return fmt.Errorf("RSS: %w", err)
	}
	item.Origin = "apple"
	item.SourceURL = appleURL
	item.RSSURL = rssURL
	if flagLang != "" {
		item.Language = flagLang
	}
	p.done(item.Title)

	return runPodcastItem(item, base, ep[1])
}

// fetchPage downloads up to 512 KiB of a web page.
func fetchPage(pageURL string) (string, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest("GET", pageURL, nil)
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
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	return string(body), err
}

// runPodcastItem handles download + transcription for a resolved podcast item.
// id names the item's folder; empty falls back to a hash of the episode.
func runPodcastItem(item *content.Item, base, id string) (err error) {
	if id == "" {
		id = shortHash(item.GUID + item.EnclosureURL)
	}
	outDir := filepath.Join(base, itemDirName(item.ShowName+"_"+item.Title, id))
	cleanupOut, err := prepareOutDir(outDir)
	if err != nil {
		return err
	}
	defer cleanupOut(&err)

	mediaPath := filepath.Join(outDir, "episode"+enclosureExt(item.EnclosureURL, item.EnclosureType))
	p := newProgress("download")
	p.set(filepath.Base(mediaPath))
	if err := downloadEnclosure(item.EnclosureURL, mediaPath, p); err != nil {
		p.fail()
		return fmt.Errorf("download audio: %w", err)
	}
	p.done("saved")

	if flagSaveMedia {
		stderr := verboseWriter()
		_ = id3.Write(mediaPath, item)
		_, _ = audio.EmbedM4AMetadata(mediaPath, item, stderr)
	}

	segments, err := transcribeAudio(mediaPath, item.Language)
	if err != nil {
		return err
	}

	if !flagSaveMedia {
		os.Remove(mediaPath)
	}

	return finalise(item, segments, outDir)
}

// audioExts are the file extensions treated as audio in links.
var audioExts = map[string]bool{".mp3": true, ".m4a": true, ".mp4": true, ".aac": true,
	".ogg": true, ".oga": true, ".opus": true, ".wav": true, ".flac": true}

// audioURLExt returns the extension of a link whose path ends in a known
// audio extension (query strings ignored), else "".
func audioURLExt(link string) string {
	u, err := url.Parse(link)
	if err != nil {
		return ""
	}
	if ext := strings.ToLower(path.Ext(u.Path)); audioExts[ext] {
		return ext
	}
	return ""
}

// runAudioURL handles a direct link to an audio file. The folder is named
// after the file name and a hash of the link.
func runAudioURL(link, base string) error {
	u, _ := url.Parse(link)
	name := strings.TrimSuffix(path.Base(u.Path), path.Ext(u.Path))
	if unescaped, err := url.PathUnescape(name); err == nil {
		name = unescaped
	}
	item := &content.Item{
		Type:         content.TypePodcast,
		Title:        name,
		EnclosureURL: link,
		Origin:       "url",
		SourceURL:    link,
	}
	if flagLang != "" {
		item.Language = flagLang
	}
	return runPodcastItem(item, base, shortHash(link))
}

// enclosureExt picks the file extension for a podcast episode: from the
// enclosure URL when it names a known audio format, else from the MIME type
// the feed declares, else ".mp3", the most common podcast format.
func enclosureExt(enclosureURL, mimeType string) string {
	if ext := audioURLExt(enclosureURL); ext != "" {
		return ext
	}
	mime := strings.ToLower(strings.TrimSpace(strings.SplitN(mimeType, ";", 2)[0]))
	switch mime {
	case "audio/mp4", "audio/x-m4a", "audio/m4a", "video/mp4":
		return ".m4a"
	case "audio/aac", "audio/aacp":
		return ".aac"
	case "audio/ogg", "application/ogg":
		return ".ogg"
	case "audio/opus":
		return ".opus"
	case "audio/wav", "audio/x-wav", "audio/wave":
		return ".wav"
	case "audio/flac", "audio/x-flac":
		return ".flac"
	}
	return ".mp3"
}

// runLocalFile transcribes a local audio file.
func runLocalFile(filePath, base string) (err error) {
	abs, err := filepath.Abs(filePath)
	if err != nil {
		return err
	}
	titleBase := strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath))
	item := &content.Item{
		Type:  content.TypeLocal,
		Title: titleBase,
	}
	if flagLang != "" {
		item.Language = flagLang
	}

	id, err := fileID(abs)
	if err != nil {
		return fmt.Errorf("read %s: %w", filePath, err)
	}
	if err := checkDone(base, id); err != nil {
		return err
	}
	outDir := filepath.Join(base, itemDirName(titleBase, id))
	cleanupOut, err := prepareOutDir(outDir)
	if err != nil {
		return err
	}
	defer cleanupOut(&err)

	if flagSaveMedia {
		dst := filepath.Join(outDir, filepath.Base(filePath))
		if dst != abs {
			if err := copyFile(abs, dst); err != nil {
				return fmt.Errorf("copy media: %w", err)
			}
		}
	}

	segments, err := transcribeAudio(filePath, item.Language)
	if err != nil {
		return err
	}

	return finalise(item, segments, outDir)
}

// prepareOutDir creates an item's output folder. The returned cleanup removes
// the folder again when the run fails and the folder did not exist before, so
// a failed run leaves no empty or half-written folder behind. A folder from an
// earlier run is never removed. Call it as `defer cleanup(&err)`.
func prepareOutDir(dir string) (func(*error), error) {
	_, statErr := os.Stat(dir)
	existed := statErr == nil
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create output dir: %w", err)
	}
	return func(runErr *error) {
		if *runErr != nil && !existed {
			os.RemoveAll(dir)
		}
	}, nil
}

// ensureModel resolves the model path and auto-downloads the default base
// model if it is missing. An explicit --model path is never downloaded to.
func ensureModel() error {
	explicit := flagModel != ""
	if !explicit {
		flagModel = defaultModelPath()
	}
	if explicit {
		if _, err := os.Stat(flagModel); err != nil {
			return fmt.Errorf("model not found at %s: %w", flagModel, err)
		}
		return nil
	}
	if fi, err := os.Stat(flagModel); err == nil && fi.Size() == model.Size {
		return nil
	}
	p := newProgress("model")
	p.set("downloading ggml-base.bin")
	err := model.EnsureBaseModel(flagModel, func(written, total int64) {
		p.set(fmt.Sprintf("ggml-base.bin %d/%d MB", written/1024/1024, total/1024/1024))
	})
	if err != nil {
		p.fail()
		return fmt.Errorf("model download: %w", err)
	}
	p.done("ready")
	return nil
}

// transcribeAudio converts to WAV and runs whisper.
func transcribeAudio(audioPath, lang string) ([]transcriber.Segment, error) {
	if err := ensureModel(); err != nil {
		return nil, err
	}
	p := newProgress("transcribe")
	p.set("wav")
	stderr := verboseWriter()
	wavPath, err := audio.ToWAV(audioPath, stderr)
	if err != nil {
		p.fail()
		return nil, fmt.Errorf("convert to WAV: %w", err)
	}
	defer os.Remove(wavPath)

	if lang == "" {
		lang = "auto"
	}
	p.set(fmt.Sprintf("whisper (%s, %s)", lang, filepath.Base(flagModel)))
	segments, err := transcriber.Transcribe(flagModel, wavPath, lang, flagVerbose)
	if err != nil {
		p.fail()
		return nil, fmt.Errorf("transcribe: %w", err)
	}
	p.done(fmt.Sprintf("%d segments", len(segments)))
	return segments, nil
}

// finalise renders transcript + metadata.
func finalise(item *content.Item, segments []transcriber.Segment, outDir string) error {
	p := newProgress("render")
	opts := renderer.Options{
		NoTimestamps:     flagNoTimestamps,
		BlockWords:       flagBlockWords,
		CleanConcurrency: flagLLMConcurrency,
	}
	var cleanFailed atomic.Int64
	var firstCleanErr atomic.Value
	if flagLLM != "" {
		model := flagLLM
		opts.CleanFn = func(text string) string {
			cleaned, cerr := llm.Clean(model, "", text)
			if cerr != nil {
				cleanFailed.Add(1)
				firstCleanErr.CompareAndSwap(nil, cerr.Error())
				return text
			}
			return cleaned
		}
	}
	md := renderer.Render(item, segments, opts)
	if n := cleanFailed.Load(); n > 0 {
		fmt.Fprintf(os.Stderr, "warning: --llm could not clean %d paragraph(s), left as transcribed: %v\n", n, firstCleanErr.Load())
	}
	mdPath := filepath.Join(outDir, "transcript.md")
	if err := os.WriteFile(mdPath, []byte(md), 0644); err != nil {
		p.fail()
		return fmt.Errorf("write transcript: %w", err)
	}

	modelName := ""
	if flagModel != "" {
		modelName = filepath.Base(flagModel)
	}
	mf := metadata.Build(item, segments, modelName)
	if err := metadata.Write(outDir, mf); err != nil {
		p.fail()
		return fmt.Errorf("write metadata.json: %w", err)
	}
	p.done(mdPath)
	if !inBatch {
		fmt.Fprintf(os.Stderr, "run /pod2md %s to summarise\n", mdPath)
	}
	return nil
}

// downloadEnclosure streams an RSS enclosure URL to dest with retries + progress.
func downloadEnclosure(url, dest string, p *progress) error {
	const maxAttempts = 3
	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if attempt > 1 {
			p.set(fmt.Sprintf("retry %d/%d", attempt, maxAttempts))
			time.Sleep(time.Duration(attempt*2) * time.Second)
		}
		err := downloadFileTo(url, dest, p)
		if err == nil {
			return nil
		}
		lastErr = err
	}
	return fmt.Errorf("after %d attempts: %w", maxAttempts, lastErr)
}

// Download limits. A podcast file can take a long time to arrive, so there is
// no cap on the whole transfer; instead the connection must answer quickly and
// data must keep flowing. Variables so tests can shorten them.
var (
	downloadConnectTimeout = 30 * time.Second
	downloadStallTimeout   = 60 * time.Second
)

func newDownloadClient() *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			DialContext:           (&net.Dialer{Timeout: downloadConnectTimeout}).DialContext,
			TLSHandshakeTimeout:   downloadConnectTimeout,
			ResponseHeaderTimeout: downloadConnectTimeout,
		},
	}
}

func downloadFileTo(url, dest string, p *progress) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// Cancel the request when no data arrives for downloadStallTimeout.
	var stalled atomic.Bool
	watchdog := time.AfterFunc(downloadStallTimeout, func() {
		stalled.Store(true)
		cancel()
	})
	defer watchdog.Stop()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", useragent.String)
	resp, err := newDownloadClient().Do(req)
	if err != nil {
		if stalled.Load() {
			return fmt.Errorf("no response for %s", downloadStallTimeout)
		}
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()

	total := resp.ContentLength
	var written int64
	buf := make([]byte, 64*1024)
	lastReport := time.Now()
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			watchdog.Reset(downloadStallTimeout)
			if _, werr := f.Write(buf[:n]); werr != nil {
				return werr
			}
			written += int64(n)
			if time.Since(lastReport) > 200*time.Millisecond {
				if total > 0 {
					p.set(fmt.Sprintf("%d/%d MB", written/1024/1024, total/1024/1024))
				} else {
					p.set(fmt.Sprintf("%d MB", written/1024/1024))
				}
				lastReport = time.Now()
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			if stalled.Load() {
				return fmt.Errorf("download stalled: no data for %s", downloadStallTimeout)
			}
			return rerr
		}
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

// itemDirName is the folder name for one item: its title followed by "__" and
// an ID that is stable for the same source (YouTube video ID, Spotify episode
// ID, or a hash of a local file's contents). Two items with the same title get
// different folders, and the same item always lands in the same folder.
func itemDirName(title, id string) string {
	t, i := sanitizePath(title), sanitizeID(id)
	switch {
	case i == "":
		return t
	case t == "":
		return i
	}
	return t + "__" + i
}

// sanitizeID keeps only the characters IDs are made of.
func sanitizeID(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r < 128 && (unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// shortHash returns the first 10 hex characters of the SHA-256 of s.
func shortHash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])[:10]
}

// fileID identifies a local file by its contents, so a renamed or moved copy
// keeps the same folder.
func fileID(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil))[:10], nil
}

func sanitizePath(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '_':
			b.WriteRune('_')
		}
	}
	out := b.String()
	// Cap the length in bytes, but only cut between characters: cutting
	// inside an accented letter leaves invalid UTF-8, and macOS refuses to
	// create a folder with that name ("illegal byte sequence").
	if len(out) > 180 {
		cut := 180
		for cut > 0 && !utf8.RuneStart(out[cut]) {
			cut--
		}
		out = out[:cut]
	}
	return strings.Trim(out, "_")
}

// scrapeSpotifyTitle fetches the Spotify episode page and extracts <title>.
func scrapeSpotifyTitle(spotifyURL string) string {
	title, _ := scrapeSpotifyMeta(spotifyURL)
	return title
}

// scrapeSpotifyMeta fetches the Spotify episode page and returns the episode
// title and the show name.
func scrapeSpotifyMeta(spotifyURL string) (episodeTitle, showName string) {
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest("GET", spotifyURL, nil)
	if err != nil {
		return "", ""
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", ""
	}
	defer resp.Body.Close()

	body := make([]byte, 128*1024)
	n, _ := io.ReadFull(resp.Body, body)
	return parseSpotifyPage(string(body[:n]))
}

// parseSpotifyPage reads the episode title and show name from a Spotify
// episode page. Spotify changes its markup now and then, so each field is
// taken from the first source that has it:
//
//	title: og:title, else <title> without Spotify's " | ..." suffix
//	show:  og:description ("<Show> · Episode"), else the description
//	       ("Listen to this episode from <Show> on Spotify."), else a
//	       " - <Show>" suffix on the title
func parseSpotifyPage(page string) (episodeTitle, showName string) {
	episodeTitle = metaContent(page, "og:title")
	if episodeTitle == "" {
		episodeTitle = extractTag(page, "<title>", "</title>")
		for _, suffix := range []string{" | Listen to the Podcast on Spotify", " | Podcast on Spotify", " | Spotify"} {
			if idx := strings.LastIndex(episodeTitle, suffix); idx != -1 {
				episodeTitle = episodeTitle[:idx]
			}
		}
	}
	episodeTitle = strings.TrimSpace(htmlpkg.UnescapeString(episodeTitle))

	ogDesc := metaContent(page, "og:description")
	if i := strings.Index(ogDesc, " · "); i > 0 {
		showName = ogDesc[:i]
	}
	if showName == "" {
		showName = extractShowFromDescription(ogDesc)
	}
	if showName == "" {
		showName = extractShowFromDescription(metaContent(page, "description"))
	}
	if showName == "" {
		// Fallback: Spotify often appends " - <Show>" to the episode title.
		if idx := strings.LastIndex(episodeTitle, " - "); idx != -1 {
			showName = episodeTitle[idx+3:]
		}
	}
	return episodeTitle, strings.TrimSpace(htmlpkg.UnescapeString(showName))
}

// extractTag returns the text between open and close, trimmed.
func extractTag(html, open, close string) string {
	start := strings.Index(html, open)
	if start == -1 {
		return ""
	}
	rest := html[start+len(open):]
	end := strings.Index(rest, close)
	if end == -1 {
		return ""
	}
	return strings.TrimSpace(rest[:end])
}

// metaContent returns the content attribute of a <meta property="<prop>">
// or <meta name="<prop>"> tag.
func metaContent(html, prop string) string {
	idx := strings.Index(html, `property="`+prop+`"`)
	if idx == -1 {
		idx = strings.Index(html, `name="`+prop+`"`)
	}
	if idx == -1 {
		return ""
	}
	// Search the surrounding tag for content="...".
	tagStart := strings.LastIndex(html[:idx], "<")
	tagEnd := strings.Index(html[idx:], ">")
	if tagStart == -1 || tagEnd == -1 {
		return ""
	}
	tag := html[tagStart : idx+tagEnd]
	cidx := strings.Index(tag, `content="`)
	if cidx == -1 {
		return ""
	}
	rest := tag[cidx+len(`content="`):]
	end := strings.Index(rest, `"`)
	if end == -1 {
		return ""
	}
	return strings.TrimSpace(rest[:end])
}

// extractShowFromDescription pulls the show name out of Spotify's og:description.
func extractShowFromDescription(desc string) string {
	const prefix = "Listen to this episode from "
	const suffix = " on Spotify"
	i := strings.Index(desc, prefix)
	if i == -1 {
		return ""
	}
	rest := desc[i+len(prefix):]
	j := strings.Index(rest, suffix)
	if j == -1 {
		return ""
	}
	return strings.TrimSpace(rest[:j])
}

func verboseWriter() io.Writer {
	if flagVerbose {
		return os.Stderr
	}
	return io.Discard
}

// --- progress (single-line carriage-return) ---

type progress struct {
	phase string
	start time.Time
	tty   bool
	last  string
}

func isTTY(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

func newProgress(phase string) *progress {
	tty := !flagVerbose && isTTY(os.Stderr)
	p := &progress{phase: phase, start: time.Now(), tty: tty}
	p.set("...")
	return p
}

func (p *progress) set(detail string) {
	if p == nil {
		return
	}
	elapsed := time.Since(p.start).Round(time.Second)
	msg := fmt.Sprintf("[%s] %s (%s)", p.phase, detail, elapsed)
	if p.tty {
		pad := ""
		if n := len(p.last) - len(msg); n > 0 {
			pad = strings.Repeat(" ", n)
		}
		fmt.Fprintf(os.Stderr, "\r%s%s", msg, pad)
	} else {
		fmt.Fprintln(os.Stderr, msg)
	}
	p.last = msg
}

func (p *progress) done(detail string) {
	if p == nil {
		return
	}
	elapsed := time.Since(p.start).Round(time.Second)
	msg := fmt.Sprintf("[%s] %s (%s)", p.phase, detail, elapsed)
	if p.tty {
		pad := ""
		if n := len(p.last) - len(msg); n > 0 {
			pad = strings.Repeat(" ", n)
		}
		fmt.Fprintf(os.Stderr, "\r%s%s\n", msg, pad)
	} else {
		fmt.Fprintln(os.Stderr, msg)
	}
}

func (p *progress) fail() {
	if p == nil {
		return
	}
	if p.tty {
		fmt.Fprintln(os.Stderr)
	}
}
