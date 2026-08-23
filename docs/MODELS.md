# Whisper models (advanced)

`podcast2markdown` uses `ggml-base.bin` as the default. The model auto-downloads from HuggingFace on first run (SHA256 pinned + verified, resumable). Override with `--model <path>` to use a different model — `--model` paths other than the default are NOT auto-downloaded.

| Model | Size | Speed | Accuracy |
|---|---|---|---|
| `ggml-base.bin` | 140 MB | fast | good (default) |
| `ggml-small.bin` | 465 MB | medium | better |
| `ggml-medium.bin` | 1.5 GB | slow | very good |
| `ggml-large-v3.bin` | 3 GB | slowest | best |

## Download

```bash
# base (recommended)
just model

# manually, any size
curl -L https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-large-v3.bin \
  -o third_party/whisper.cpp/models/ggml-large-v3.bin
```

## Use a non-default model

```bash
./podcast2markdown "<URL>" --model third_party/whisper.cpp/models/ggml-large-v3.bin
```
