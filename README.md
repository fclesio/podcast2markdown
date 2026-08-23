# podcast2markdown

Transcribe YouTube videos and podcast episodes to Markdown. Auto-detects input type from the URL.

## Install

### Prerequisites

```bash
brew install ffmpeg cmake just
pip install yt-dlp
```

### Build from source

```bash
git clone https://github.com/fclesio/podcast2markdown
cd podcast2markdown
just setup          # clones whisper.cpp, builds libs, downloads base model, compiles binary
```

**Upgrading an existing checkout:** whisper.cpp moved from `vendor/` to `third_party/`. CMake caches its source directory, so a checkout built before the move fails with `CMakeCache.txt directory ... is different`. Clear it once:

```bash
rm -rf third_party/whisper.cpp/build vendor
just libs
```

### Pre-built binary (macOS Apple Silicon)

```bash
curl -L https://github.com/fclesio/podcast2markdown/releases/latest/download/podcast2markdown_darwin_arm64.tar.gz | tar xz
./podcast2markdown --version
```

### Install to PATH (run as `podcast2markdown` from anywhere)

After building or extracting the binary, move it into a directory on your `$PATH`. Pick one:

```bash
# Option A: ~/.local/bin (user-only, no sudo, recommended)
mkdir -p ~/.local/bin
mv podcast2markdown ~/.local/bin/
# Ensure ~/.local/bin is on PATH (add to ~/.zshrc once):
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc

# Option B: /usr/local/bin (system-wide, needs sudo)
sudo mv podcast2markdown /usr/local/bin/

# Option C: /opt/homebrew/bin (Homebrew Apple Silicon, no sudo if you own it)
mv podcast2markdown /opt/homebrew/bin/
```

Verify:

```bash
which podcast2markdown
podcast2markdown --version
```

Now run from any directory:

```bash
cd ~/anywhere
podcast2markdown "https://www.youtube.com/watch?v=fij_ixfjiZE"
```

**Note on model path:** when `--model` is omitted, the model location is resolved in this order:

1. `$PODCAST2MARKDOWN_MODEL`, if set
2. `./third_party/whisper.cpp/models/ggml-base.bin`, if it exists (source checkout after `just model`)
3. `~/.local/share/podcast2markdown/models/ggml-base.bin`

So running from any directory reuses the same model — no per-directory re-download. To pin a different location:

```bash
export PODCAST2MARKDOWN_MODEL="$HOME/models/ggml-base.bin"   # auto-downloaded if missing
```

Passing `--model <path>` explicitly disables auto-download: the file must already exist there.

The Whisper model `ggml-base.bin` (~141 MB) auto-downloads from HuggingFace on **first run only** when using the default `--model` path. SHA256 pinned and verified. Resumable. No manual download needed.

Manual download (optional):

```bash
just model
```

---

## Usage

```
podcast2markdown <URL|FILE> [flags]
```

Input is auto-detected:

| Input | Detected as |
|---|---|
| `https://youtube.com/watch?v=...` / `https://youtu.be/...` | YouTube video |
| `https://open.spotify.com/episode/...` (RSS auto-discovered) | Spotify podcast episode |
| `./episode.mp3` (local file path) | Local audio file |

---

## Examples

### YouTube video (captions used if available, whisper as fallback)

```bash
./podcast2markdown "https://www.youtube.com/watch?v=fij_ixfjiZE"
```

### YouTube video — force whisper instead of captions

```bash
./podcast2markdown "https://www.youtube.com/watch?v=fij_ixfjiZE" --force-whisper
```

### YouTube video — keep the video file as `video.mp4`

```bash
./podcast2markdown "https://www.youtube.com/watch?v=fij_ixfjiZE" --download-video
```

### Spotify podcast episode

The RSS feed is **auto-discovered** via the keyless iTunes Search API — no API key, no manual step. Just pass the episode URL:

```bash
./podcast2markdown "https://open.spotify.com/episode/26oID8OpccbtqB5Ai98Wme"
```

If auto-discovery fails (obscure show, or title not on Apple Podcasts), override the feed with `--rss <feed-url>`. Find it at the show page on Apple Podcasts, podcastindex.org, or the show's website:

```bash
./podcast2markdown "https://open.spotify.com/episode/26oID8OpccbtqB5Ai98Wme" \
  --rss "https://feeds.megaphone.fm/modernwisdom"
```

Keep `episode.mp3` after transcription:

```bash
./podcast2markdown "https://open.spotify.com/episode/26oID8OpccbtqB5Ai98Wme" \
  --save-media
```

### Local audio file

```bash
./podcast2markdown ./recording.mp3
./podcast2markdown ./interview.m4a --lang en --no-timestamps
```

### Clean transcript with a local LLM (Ollama only)

```bash
ollama serve &
ollama pull llama3.2:3b

./podcast2markdown "https://www.youtube.com/watch?v=fij_ixfjiZE" \
  --llm llama3.2:3b
```

The LLM fixes punctuation, capitalisation, and removes filler words. Supports English, Portuguese (BR), and German. Off by default.

---

## Flags

| Flag | Default | Description |
|---|---|---|
| `--model` | resolved (see [Note on model path](#note-on-model-path)) | Path to ggml Whisper model file. Explicit paths are never auto-downloaded |
| `--lang` | detected | Language: `en`, `pt`, `de`, `auto` |
| `-o, --output` | `./podcast2markdown-output` | Output directory (also via `$PODCAST2MARKDOWN_OUTPUT`) |
| `--save-media` | `false` | Keep downloaded media (Spotify→`episode.mp3`, YouTube→audio, local→copy of input) |
| `--download-video` | `false` | Download and save `video.mp4` for YouTube (independent of `--save-media`) |
| `--no-timestamps` | `false` | Omit `[HH:MM:SS]` from transcript paragraphs |
| `--block-words` | `200` | Target words per paragraph |
| `--rss` | — | RSS feed URL override for Spotify (auto-discovered via iTunes when omitted) |
| `--force-whisper` | `false` | Always use Whisper even if YouTube captions exist |
| `--llm` | — | Ollama model name to clean transcript (off by default) |
| `--llm-concurrency` | `4` | Parallel LLM calls |
| `-V, --verbose` | `false` | Show ffmpeg, yt-dlp, and Whisper output |

---

## Output

Each run creates a self-contained directory:

```
podcast2markdown-output/
  <Sanitised_Title>/
    transcript.md       always
    metadata.json       always
    episode.mp3         Spotify, only with --save-media
    audio.*             YouTube, only with --save-media
    video.mp4           YouTube, only with --download-video
```

Re-runs with the same title **overwrite** silently.

`transcript.md`:

```markdown
# Episode Title

**Show:** Modern Wisdom          (podcast)
**Channel:** Karthick I          (YouTube)
**Date:** 2026-05-14
**Duration:** 1:18:44
**URL:** https://...
**RSS:** https://...             (podcast only)
**Language:** en
**Transcript:** whisper          (YouTube: "captions" or "whisper")

---

## Transcript

[00:00:00] Transcript text grouped into ~200-word paragraphs by default.

[00:03:21] More transcript text...
```

`metadata.json` (v1 schema, additive-only):

```json
{
  "title": "...",
  "source": "youtube | spotify | local",
  "url": "...",
  "rss": "...",
  "show_or_channel": "...",
  "date": "YYYY-MM-DD",
  "duration_sec": 0,
  "language": "...",
  "transcript_method": "captions | whisper",
  "model": "...",
  "generated_at": "RFC3339",
  "word_count": 0,
  "segment_count": 0
}
```

---

## Whisper models

`ggml-base.bin` (~141 MB) is the default and auto-downloads on first run with SHA256 verification. Override with `--model <path>` to use a different ggml model. See `docs/MODELS.md` for the comparison table and large-model setup.

---

## Summarise a transcript

```
/pod2md output/<Sanitised_Title>/transcript.md
/pod2md output/<Sanitised_Title>/transcript.md --format deep
```

Available formats: `tldr`, `summary` (default), `deep`. Summary language is auto-selected from `metadata.json`. Only `en-US`, `pt-BR`, `de-DE` are supported.
