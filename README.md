# podcast2markdown

Turns YouTube videos and podcast episodes into Markdown text files. You give it a link, it gives you the words. It works out what kind of link you gave it on its own.

## Install

### What you need first

```bash
brew install ffmpeg cmake just
pip install yt-dlp
```

### Build it yourself

```bash
git clone https://github.com/fclesio/podcast2markdown
cd podcast2markdown
just setup          # downloads whisper.cpp, builds it, gets the base model, builds the program
```

**If you already had a copy from before:** whisper.cpp used to live in the `vendor` folder and now lives in `third_party`. The build tool remembers the old folder and will stop with an error saying `CMakeCache.txt directory ... is different`. Clear the old files once and you are fine:

```bash
rm -rf third_party/whisper.cpp/build vendor
just libs
```

### Ready-made download (Mac with Apple Silicon)

```bash
curl -L https://github.com/fclesio/podcast2markdown/releases/latest/download/podcast2markdown_darwin_arm64.tar.gz | tar xz
./podcast2markdown --version
```

There is no ready-made download for Intel Macs or for Linux. On those, build it yourself using the steps above.

### Run it from any folder

Once you have the program, move it somewhere your shell looks for commands. Pick one:

```bash
# Option A: ~/.local/bin (just for you, no admin password needed, easiest)
mkdir -p ~/.local/bin
mv podcast2markdown ~/.local/bin/
# Tell your shell to look there (add this to ~/.zshrc once):
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc

# Option B: /usr/local/bin (for everyone on the machine, needs your admin password)
sudo mv podcast2markdown /usr/local/bin/

# Option C: /opt/homebrew/bin (Homebrew on Apple Silicon, no password if you own the folder)
mv podcast2markdown /opt/homebrew/bin/
```

Check it worked:

```bash
which podcast2markdown
podcast2markdown --version
```

Now you can run it anywhere:

```bash
cd ~/anywhere
podcast2markdown "https://www.youtube.com/watch?v=fij_ixfjiZE"
```

## Where the speech model lives

To turn speech into text, the program needs a model file. If you do not tell it where that file is, it looks in these places, in this order:

1. Wherever `$PODCAST2MARKDOWN_MODEL` points, if you set it
2. `./third_party/whisper.cpp/models/ggml-base.bin`, if that file is there (you get this after running `just model`)
3. `~/.local/share/podcast2markdown/models/ggml-base.bin`

Because the last one is a fixed spot in your home folder, the program finds the same file no matter which folder you run it from. It will not download a fresh copy every time.

To keep the file somewhere else:

```bash
export PODCAST2MARKDOWN_MODEL="$HOME/models/ggml-base.bin"   # downloaded for you if not there yet
```

If you pass `--model <path>` on the command line, the program will not download anything. The file has to already be there, or it stops with an error.

The default model file, `ggml-base.bin`, is about 141 MB. It downloads from HuggingFace the first time you need it and never again. The download picks up where it left off if it gets interrupted, and the program checks the finished file against a known fingerprint before using it, so a corrupted or swapped file is rejected.

You can also fetch it ahead of time:

```bash
just model
```

## Usage

```
podcast2markdown <URL|FILE>... [flags]
podcast2markdown --from-file <list> [flags]
```

The program works out what you gave it:

| What you pass | What it treats it as |
|---|---|
| `https://youtube.com/watch?v=...` or `https://youtu.be/...` | YouTube video |
| `https://open.spotify.com/episode/...` | Spotify podcast episode |
| `https://podcasts.apple.com/.../id...?i=...` | Apple Podcasts episode |
| `https://.../episode.mp3` | Direct link to an audio file (`.mp3`, `.m4a`, `.aac`, `.ogg`, `.opus`, `.wav`, `.flac`) |
| `./episode.mp3` | Audio file on your computer |

## Examples

### A YouTube video

If the video already has subtitles in the language it is spoken in, those are used, because they are faster and usually more accurate. YouTube also offers automatic translations of subtitles into many languages; those are never used, since they would give you a translation instead of what was said. If there are no subtitles in the spoken language, or that language is unknown, the audio is transcribed instead.

```bash
./podcast2markdown "https://www.youtube.com/watch?v=fij_ixfjiZE"
```

### A YouTube video, ignoring the subtitles

```bash
./podcast2markdown "https://www.youtube.com/watch?v=fij_ixfjiZE" --force-whisper
```

### A YouTube video, keeping the video file

```bash
./podcast2markdown "https://www.youtube.com/watch?v=fij_ixfjiZE" --download-video
```

### A Spotify episode

Spotify does not hand out the audio, so the program finds the show's public feed for you by looking the episode up on Apple Podcasts. No account or key needed. Just pass the link:

```bash
./podcast2markdown "https://open.spotify.com/episode/26oID8OpccbtqB5Ai98Wme"
```

If the show is small or is not listed on Apple Podcasts, the lookup can come up empty. In that case find the show's feed address yourself, on the show's page at Apple Podcasts, at podcastindex.org, or on the show's own website, and pass it in:

```bash
./podcast2markdown "https://open.spotify.com/episode/26oID8OpccbtqB5Ai98Wme" \
  --rss "https://feeds.megaphone.fm/modernwisdom"
```

To keep the audio file afterwards:

```bash
./podcast2markdown "https://open.spotify.com/episode/26oID8OpccbtqB5Ai98Wme" \
  --save-media
```

### An Apple Podcasts episode

Open the episode (not the show) and copy its link; it ends in `?i=<number>`. The program finds the show's feed through Apple and the episode in it:

```bash
./podcast2markdown "https://podcasts.apple.com/us/podcast/the-character-traits-that-drive-optimal-performance/id332516054?i=1000534711721"
```

### A direct link to an audio file

Any link whose address ends in an audio file name is downloaded and transcribed. The folder is named after the file:

```bash
./podcast2markdown "https://example.com/files/interview.mp3"
```

### An audio file on your computer

```bash
./podcast2markdown ./recording.mp3
./podcast2markdown ./interview.m4a --lang en --no-timestamps
```

### Many at once

Pass several links or files, or put them in a text file, one per line. Blank lines and lines starting with `#` are skipped.

```bash
./podcast2markdown "https://youtu.be/fij_ixfjiZE" ./recording.mp3

cat > list.txt <<'LIST'
# interviews
https://www.youtube.com/watch?v=fij_ixfjiZE
https://open.spotify.com/episode/26oID8OpccbtqB5Ai98Wme
./recording.mp3
LIST
./podcast2markdown --from-file list.txt
```

If one item fails, the rest still run. At the end you get a summary (`done: 100 ok, 18 skipped, 2 failed`) and the failed links are written to `failed.txt` in the output folder, so you can try them again:

```bash
./podcast2markdown --from-file podcast2markdown-output/failed.txt
```

`failed.txt` is replaced on every run with several items, and removed when nothing failed. The exit code is not zero when anything failed, so scripts can tell.

Use `--from-file -` to read the list from another program. Each item is shown as `==> [3/120] <link>` as it starts. Flags apply to every item, so `--rss` only makes sense when every Spotify link in the run is from the same show.

### Tidying up the text afterwards

Raw speech-to-text has no punctuation, no capital letters, and plenty of "um" and "you know". You can have a language model running on your own machine clean that up. This needs Ollama, and it is off unless you ask for it.

```bash
ollama serve &
ollama pull llama3.2:3b

./podcast2markdown "https://www.youtube.com/watch?v=fij_ixfjiZE" \
  --llm llama3.2:3b
```

Works for English, Brazilian Portuguese, and German. Before anything is transcribed, the program checks that Ollama is running and has the model, and stops with a clear message if not. If some paragraphs cannot be cleaned during the run, they are kept as transcribed and a warning says how many.

## Flags

| Flag | Default | What it does |
|---|---|---|
| `--model` | see [Where the speech model lives](#where-the-speech-model-lives) | Path to the speech model file. If you set this yourself, nothing is downloaded for you |
| `--lang` | worked out for you | Language of the audio: `en`, `pt`, `de`, `auto` |
| `-o, --output` | `./podcast2markdown-output` | Folder to write results into. You can also set `$PODCAST2MARKDOWN_OUTPUT` |
| `--save-media` | `false` | Keep the downloaded audio. Spotify keeps `episode.<ext>` (`.mp3`, `.m4a`, whatever the show publishes), YouTube keeps `audio.<ext>`, a local file is copied |
| `--download-video` | `false` | Also save the YouTube video as `video.mp4`. Separate from `--save-media` |
| `--no-timestamps` | `false` | Leave the `[HH:MM:SS]` markers out of the text |
| `--block-words` | `200` | Roughly how many words to put in each paragraph |
| `--force` | `false` | Process items again even when their folder already has a finished transcript |
| `--from-file` | none | Text file with one link or path per line. Blank lines and `#` lines are skipped. `-` reads from stdin |
| `--rss` | none | The show's feed address, for when the Spotify or Apple Podcasts lookup does not find it |
| `--force-whisper` | `false` | Transcribe the audio even when YouTube subtitles are available |
| `--llm` | none | Name of the Ollama model to clean up the text. Off unless you set it |
| `--llm-concurrency` | `4` | How many chunks to clean up at the same time |
| `-V, --verbose` | `false` | Show the full output of the tools running underneath |

## What you get

Every run makes its own folder with everything in it:

```
podcast2markdown-output/
  <Title_Of_The_Episode>__<id>/
    transcript.md       always
    metadata.json       always
    episode.*           Spotify, only with --save-media
    audio.*             YouTube, only with --save-media
    video.mp4           YouTube, only with --download-video
```

The `<id>` at the end of the folder name tells items apart: the YouTube video ID, the Spotify episode ID, or for a file on your computer a short fingerprint of its contents. Two videos with the same title get their own folders, and the same episode always goes to the same folder.

If an item already has a finished folder (with `transcript.md` and `metadata.json`), it is skipped, so you can run the same list again after a crash or after adding links and only the new ones are processed. Folders made by version 0.1.0, which had no `__<id>` in the name, are recognised too for YouTube and Spotify links. Pass `--force` to redo them; that replaces the old folder without asking. If a run fails, the folder it just created is removed, so you are not left with half-finished results.

`transcript.md` looks like this:

```markdown
# Episode Title

**Show:** Modern Wisdom          (podcasts)
**Channel:** Karthick I          (YouTube)
**Date:** 2026-05-14
**Duration:** 1:18:44
**URL:** https://...
**RSS:** https://...             (podcasts only)
**Language:** en
**Transcript:** whisper          (for YouTube, either "captions" or "whisper")

---

## Transcript

[00:00:00] The text, broken into paragraphs of about 200 words.

[00:03:21] And so on.
```

`metadata.json` holds the same facts in a form other programs can read. Fields get added over time, but existing ones are never removed or renamed, so anything you build on top of it keeps working:

```json
{
  "title": "...",
  "source": "youtube | spotify | apple | url | local",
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

`model` is empty when the text came from subtitles, because no speech model was used.

## Other speech models

`ggml-base.bin` is the default. It is small, quick, and good enough for most things. Bigger models are slower and need more memory, but make fewer mistakes, which helps with accents, background noise, and poor recordings. Point `--model` at one to use it. `docs/MODELS.md` compares them and shows how to set up the largest one.

## Summarising a transcript

```
/pod2md output/<Title_Of_The_Episode>__<id>/transcript.md
/pod2md output/<Title_Of_The_Episode>__<id>/transcript.md --format deep
```

`tldr` gives you a few lines, `summary` is the default, and `deep` is a long one. The summary comes back in the language of the episode, taken from `metadata.json`. English, Brazilian Portuguese, and German are the ones supported.
