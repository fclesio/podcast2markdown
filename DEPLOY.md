# Putting out a new version

## Before you start

- Your `origin` remote points at `https://github.com/fclesio/podcast2markdown`
- You are allowed to push to it
- `just` is installed (`brew install just`)

Nothing else. There are no passwords or keys to set up. GitHub hands the build the token it needs on its own.

## The command

```bash
just release v0.1.0
```

That is all you run. The rest happens by itself.

## What that command does on your machine

First it runs the tests and the checks:

```
just test   → go test -tags nocgo -race -count=1 ./...
just vet    → go vet -tags nocgo ./...
```

Both use `-tags nocgo`, which swaps the speech-to-text part for a stand-in. That way the tests run in seconds without building whisper.cpp first. If either one fails, the command stops right there and no version is created, so a broken build never reaches anyone.

If they pass, it creates the tag and pushes it:

```
git tag -a v0.1.0 -m "Release v0.1.0"
git push origin v0.1.0
```

Pushing the tag is what wakes GitHub up.

## What GitHub does next

The steps live in `.github/workflows/release.yml`. It runs on a Mac with Apple Silicon, because the program has to be built on the same kind of machine it will run on. That is why only the Apple Silicon build is published. Intel Macs and Linux have to build from source.

In order:

1. Downloads the code, with the full history so the version number can be worked out.
2. Installs the same Go version the project uses.
3. Installs `cmake` and `just`.
4. Reuses the previous whisper.cpp build if nothing about it changed, which saves several minutes.
5. Runs the tests and the checks again.
6. Builds and publishes:
   - Builds whisper.cpp first, pinned to one exact version so the result is the same every time.
   - Builds the program against it.
   - Puts the program, the README, and the licence into `podcast2markdown_darwin_arm64.tar.gz`.
   - Writes `checksums.txt`, so anyone downloading can confirm the file arrived intact.
   - Writes the release notes from the commit messages since the last version.
   - Creates the release page on GitHub and uploads the files.

The whole thing takes about two minutes.

There is no Homebrew formula. People install by downloading the file.

### One thing worth knowing

The build is pinned to macOS 13, set by `MACOS_MIN` in the `justfile`. GitHub's Macs run a much newer version, and without that pin the program would only start on a Mac as new as the one that built it. Everyone else would get a crash about a missing symbol the moment they ran it. Leave the pin alone unless you mean to drop support for older Macs.

## What comes out

```
podcast2markdown_darwin_arm64.tar.gz
checksums.txt
```

Inside the `.tar.gz`:

```
podcast2markdown    the program
README.md
LICENSE
```

## How people install it afterwards

```bash
curl -L https://github.com/fclesio/podcast2markdown/releases/latest/download/podcast2markdown_darwin_arm64.tar.gz | tar xz
./podcast2markdown --version

# The speech model downloads by itself the first time, and is checked before use.

# Also needed to run it:
brew install ffmpeg
pip install yt-dlp
```

## Choosing the number

| What changed | Which part goes up | Example |
|---|---|---|
| Something that used to work now works differently | First | `v1.0.0 -> v2.0.0` |
| Something new, nothing broken | Second | `v0.1.0 -> v0.2.0` |
| A fix, nothing new | Third | `v0.1.0 -> v0.1.1` |

While the first number is still `0`, the middle one is allowed to break things too.

## Trying it without publishing

```bash
brew install goreleaser
just release-dry
```

This does the whole build on your machine and leaves the files in `dist/`. Nothing is tagged and nothing is uploaded. Worth doing after any change to the build setup.

## Taking a bad version back down

```bash
gh release delete v0.1.0 --yes --cleanup-tag
git fetch --prune --prune-tags origin
```

The first line removes the release page and the tag from GitHub. The second clears the tag from your own copy, which otherwise still thinks it exists.
