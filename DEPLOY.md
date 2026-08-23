# Deploying podcast2markdown

## Prerequisites

- Git remote `origin` pointed at `https://github.com/fclesio/podcast2markdown`
- Push access to the repo
- `GITHUB_TOKEN` is provided automatically by GitHub Actions. No manual setup needed.
- `just` installed locally (`brew install just`)

## Release command

```bash
just release v0.1.0
```

That is the only command you need to run. Everything else is automated.

---

## What `just release` does

### 1. Local checks (your machine)

```
just test   → go test -tags nocgo -mod=mod -race -count=1 ./internal/resolver/... ./internal/renderer/... ./internal/metadata/... ./internal/llm/... ./cmd/...
just vet    → go vet  -tags nocgo -mod=mod ./internal/resolver/... ./internal/renderer/... ./internal/audio/... ./internal/metadata/... ./internal/llm/... ./cmd/...
```

`-tags nocgo` skips the whisper.cpp CGo package, so tests run without building whisper. If either fails the release aborts before any tag is created.

### 2. Git tag + push

```
git tag -a v0.1.0 -m "Release v0.1.0"
git push origin v0.1.0
```

That triggers the GitHub Actions release workflow.

---

## What GitHub Actions does

Workflow: `.github/workflows/release.yml`. Runs on **macos-latest (Apple Silicon, arm64)**. CGo cannot be cross-compiled; macOS runner builds `darwin/arm64` only.

Steps:

1. Checkout with full git history.
2. Set up Go from `go.mod`.
3. `brew install cmake just`.
4. `just test` and `just vet`.
5. `goreleaser release --clean`:
   - `before` hook runs `just libs`: clones whisper.cpp at pinned commit, runs cmake, builds static libs.
   - Builds the CGo binary with `CGO_CFLAGS`/`CGO_LDFLAGS` pointing at those libs.
   - Packages binary into `podcast2markdown_darwin_arm64.tar.gz` with `README.md` and `LICENSE`.
   - Generates `checksums.txt`.
   - Generates changelog from commits since last tag.
   - Creates GitHub Release and uploads artifacts.

No Homebrew tap is published: install is via the release tarball.

---

## Artifacts

```
podcast2markdown_darwin_arm64.tar.gz
checksums.txt
```

Each `.tar.gz` contains:
```
podcast2markdown    binary (CGo, linked against whisper.cpp)
README.md
LICENSE
```

---

## User install after release

```bash
curl -L https://github.com/fclesio/podcast2markdown/releases/latest/download/podcast2markdown_darwin_arm64.tar.gz | tar xz
./podcast2markdown --version

# Whisper model auto-downloads on first run (SHA256-verified).

# Runtime deps:
brew install ffmpeg
pip install yt-dlp
```

---

## Semantic versioning

| Change | Bump | Example |
|---|---|---|
| Breaking change | Major | `v1.0.0 -> v2.0.0` |
| New feature | Minor | `v0.1.0 -> v0.2.0` |
| Bug fix | Patch | `v0.1.0 -> v0.1.1` |

Pre-stable (`v0.x.y`): minor bumps may include breaking changes.

---

## Dry run

```bash
brew install goreleaser
just release-dry
```

---

## Delete a bad release

```bash
gh release delete v0.1.0 --yes
git tag -d v0.1.0
git push origin --delete v0.1.0
```
