# Contributing to podcast2markdown

## Prerequisites

- Go 1.23+
- cmake
- ffmpeg
- yt-dlp (`pip install yt-dlp`) or uv (`pip install uv`)
- [just](https://just.systems) task runner

## Build

```bash
just setup        # clone whisper.cpp, build libs, download model, compile binary
just build        # compile only (after setup)
```

## Test

```bash
just test         # run all tests (no whisper build required)
just vet          # go vet on pure packages
```

Tests use the `nocgo` build tag to skip CGo packages (whisper bindings). No yt-dlp or ffmpeg required to run tests.

## Making changes

1. Fork the repo and create a branch from `main`
2. Make your changes
3. Run `just test` and `just vet` — both must pass
4. Open a pull request

## Adding a new input source

- Add a new `MediaType` constant in `internal/content/item.go`
- Implement a resolver in `internal/resolver/`
- Wire it up in `cmd/root.go` `run()` dispatch switch
- Add a renderer header case in `internal/renderer/markdown.go` `writeHeader()`

## Release

Releases are automated via GitHub Actions on tag push. Use:

```bash
just release VERSION=v1.2.3
```

This tags, pushes, and triggers the CI release workflow.
