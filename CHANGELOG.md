# Changelog

All notable changes to podcast2markdown are documented here.

## [Unreleased]

### Added
- YouTube chapter support: chapter headers (`### Chapter Title`) are injected into the transcript at the correct timestamps
- Caption fallback chain: when no language is specified, tries `pt-orig → pt → en-orig → en` (better support for Portuguese-language videos)
- Default output folder: first run prompts for a default save location, stored in `~/.podcast2markdown.json`
- Config file (`~/.podcast2markdown.json`) with `default_output_dir` field; overridable via `PODCAST2MARKDOWN_CONFIG` env var
- Multi-platform releases: darwin/arm64, darwin/amd64, linux/amd64, linux/arm64
- Homebrew tap support (`fclesio/homebrew-tap`)

## [0.1.0] - Initial release

### Features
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
