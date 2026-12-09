# Changelog

All notable changes to podcast2markdown are documented here.

## [0.3.0] - 2026-12-09

More kinds of links (Apple Podcasts, direct audio files), YouTube subtitles that are never a machine translation, Portuguese and German titles that no longer break folder names, and faster long lists.

### Added
- Apple Podcasts episode links (`podcasts.apple.com/...?i=<id>`): the show feed is found through Apple and the episode matched in it. `metadata.json` reports `"source": "apple"`
- Direct links to audio files (`.mp3`, `.m4a`, `.aac`, `.ogg`, `.opus`, `.wav`, `.flac`, query strings allowed). `metadata.json` reports `"source": "url"`
- Skipping finished items also recognises folders made by v0.1.0 (named without `__<id>`) for YouTube and Spotify links, checked against the URL in their `metadata.json`

### Changed
- The whisper model is loaded once per run instead of once per item. With the `medium` model, three short files went from about 13 seconds to 7: only the first item pays the 4-second load
- Every push and pull request now runs vet and tests, plus a full build with whisper.cpp on macOS, so a broken build is caught before a release

### Fixed
- With several inputs, the `/pod2md` hint is printed once at the end instead of after every item
- Long titles with accented letters no longer fail with `illegal byte sequence`: folder names are now cut between characters, not inside one
- `--llm` no longer fails silently: the program checks up front that Ollama is running and has the model, and warns when paragraphs could not be cleaned during the run
- YouTube subtitles are only used in the language the video is spoken in. Before, a video with no language in its metadata was treated as English, and YouTube's automatic translations (into `pt` or `en`) counted as subtitles, so a Portuguese video could come out as an English machine translation. The spoken language now also comes from YouTube's original-caption marker, regional codes such as `en-US` are reduced to `en`, and uploaded subtitles are preferred over automatic ones
- The stray `ggml_metal_free: deallocating` line no longer appears in the progress output (still shown with `--verbose`)

## [0.2.0] - 2026-12-09

Built for long lists: many inputs per run, failures that do not stop the run, and resuming where a run stopped. Also fixes Spotify links, which had stopped working.

### Added
- Process many items in one run: pass several links or files, or a list with `--from-file <file>` (one per line, `#` comments, `-` for stdin). Progress shows `[n/total]` per item
- With several inputs, a failed item no longer stops the run. A summary is printed at the end, failed inputs are written to `failed.txt` in the output folder for `--from-file`, and the exit code is non-zero when any item failed
- Items whose folder already has `transcript.md` and `metadata.json` are skipped, so rerunning a list resumes where it stopped. `--force` processes them again

### Changed
- **Breaking:** output folders are now named `<Title>__<id>` (YouTube video ID, Spotify episode ID, or a fingerprint of a local file), so items with the same title no longer overwrite each other. Re-running an episode processed by an older version creates a new folder next to the old one

### Fixed
- Spotify links work again: the episode title and show name are read from the current Spotify page markup (`og:title`, `og:description`), with the older formats kept as fallbacks. Before, the show name came back empty and the feed lookup always failed
- Feeds and episodes hosted on art19 (and hosts with the same rule) load again: requests now send a browser-compatible User-Agent, where the old one made the host stall for 30 seconds and answer 503
- An error while processing an item no longer prints the full usage text after the error message
- Podcast audio downloads no longer hang forever: the server must answer within 30 seconds and data must keep arriving, or the download is retried
- A failed run no longer leaves an empty or half-written folder behind. Folders from earlier runs are left alone
- `--save-media` on YouTube now keeps the audio as `audio.<ext>`, as documented, instead of downloading the whole video. It also works when the transcript came from subtitles, and `--download-video` together with `--save-media` no longer downloads the video twice. When only `--download-video` is set, the saved video is transcribed directly instead of fetching the audio a second time
- Podcast episodes are saved with their real extension (`episode.m4a`, `episode.mp3`, ...) instead of always `episode.mp3`

## [0.1.0] - 2026-08-23

First tagged release. Ships a `darwin/arm64` binary; other platforms build from source.

### Added
- YouTube chapter support: chapter headers (`### Chapter Title`) are injected into the transcript at the correct timestamps
- Caption fallback chain: when no language is specified, tries `pt-orig → pt → en-orig → en` (better support for Portuguese-language videos)
- Default output folder: first run prompts for a default save location, stored in `~/.podcast2markdown.json`
- Config file (`~/.podcast2markdown.json`) with `default_output_dir` field; overridable via `PODCAST2MARKDOWN_CONFIG` env var
- Transcribe YouTube videos, Spotify podcast episodes, and local audio files to Markdown
- Auto-detection of input source (YouTube URL, Spotify URL, or local file)
- Whisper transcription with automatic model download
- YouTube captions with Whisper fallback (`--force-whisper` to always use Whisper)
- Spotify episode support via RSS feed (`--rss <feed-url>`)
- LLM-based transcript cleaning via Ollama (`--llm <model>`)
- ID3v2 metadata embedding for podcast MP3 files
- Word-count paragraph blocking (`--block-words`)
- `metadata.json` output with source, language, transcript method, and word count
- `/pod2md` Claude Code skill for transcript summarization

### Fixed
- Whisper model resolution no longer depends on the working directory: `$PODCAST2MARKDOWN_MODEL`, then an in-tree `third_party/whisper.cpp/models/ggml-base.bin`, then `~/.local/share/podcast2markdown/models/ggml-base.bin`
- `go build` works without `-mod=mod`: the stale, manifest-less `vendor/` tree was removed and whisper.cpp moved to `third_party/`
- Release binaries pin `MACOSX_DEPLOYMENT_TARGET=13.0`, so a build on a newer runner still runs on older macOS
- `metadata.json` no longer reports a whisper model for caption-only transcripts

### Notes
- Releases ship `darwin/arm64` only; CGo cannot be cross-compiled
- No Homebrew tap is published; install via the release tarball
