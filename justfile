WHISPER_REPO   := "https://github.com/ggerganov/whisper.cpp"
WHISPER_COMMIT := "3e9b7d0fef3528ee2208da3cdb873a2c53d2ae2f"
WHISPER_DIR    := "third_party/whisper.cpp"
WHISPER_BUILD  := WHISPER_DIR / "build"
WHISPER_LIB    := WHISPER_BUILD / "lib"
WHISPER_INC    := WHISPER_DIR / "include"
GGML_INC       := WHISPER_DIR / "ggml/include"
BINARY         := "podcast2markdown"
MODEL          := WHISPER_DIR / "models/ggml-base.bin"

CGO_CFLAGS_VAL  := "-I" + absolute_path(WHISPER_INC) + " -I" + absolute_path(GGML_INC)
CGO_LDFLAGS_VAL := "-L" + absolute_path(WHISPER_LIB)

# List recipes (alias: just --list)
default:
    @just --list

# Clone and pin whisper.cpp (runs once; safe to re-run)
deps:
    #!/usr/bin/env bash
    set -euo pipefail
    if [ ! -d "{{WHISPER_DIR}}/.git" ]; then
      echo "[deps] cloning whisper.cpp..."
      git clone --depth 1 {{WHISPER_REPO}} {{WHISPER_DIR}}
      git -C {{WHISPER_DIR}} fetch --depth 1 origin {{WHISPER_COMMIT}}
      git -C {{WHISPER_DIR}} checkout {{WHISPER_COMMIT}}
    else
      echo "[deps] whisper.cpp already present ({{WHISPER_COMMIT}})"
    fi

# Build whisper.cpp static libraries
libs: deps
    cmake -S {{WHISPER_DIR}} -B {{WHISPER_BUILD}} \
      -DCMAKE_BUILD_TYPE=Release \
      -DBUILD_SHARED_LIBS=OFF \
      -DWHISPER_BUILD_TESTS=OFF \
      -DWHISPER_BUILD_EXAMPLES=OFF
    cmake --build {{WHISPER_BUILD}} --config Release -j4
    @mkdir -p {{WHISPER_LIB}}
    cp {{WHISPER_BUILD}}/src/libwhisper.a                    {{WHISPER_LIB}}/
    cp {{WHISPER_BUILD}}/ggml/src/libggml.a                  {{WHISPER_LIB}}/
    cp {{WHISPER_BUILD}}/ggml/src/libggml-base.a             {{WHISPER_LIB}}/
    cp {{WHISPER_BUILD}}/ggml/src/libggml-cpu.a              {{WHISPER_LIB}}/
    cp {{WHISPER_BUILD}}/ggml/src/ggml-metal/libggml-metal.a {{WHISPER_LIB}}/
    cp {{WHISPER_BUILD}}/ggml/src/ggml-blas/libggml-blas.a   {{WHISPER_LIB}}/

# Download the default ggml-base.bin whisper model
model: deps
    cd {{WHISPER_DIR}} && bash models/download-ggml-model.sh base

# Compile the podcast2markdown binary
build:
    #!/usr/bin/env bash
    set -euo pipefail
    VERSION=$(git describe --tags --always --dirty 2>/dev/null || echo "dev")
    LDFLAGS="-s -w -X github.com/fclesio/podcast2markdown/cmd.version=$VERSION"
    CGO_CFLAGS="{{CGO_CFLAGS_VAL}}" \
      CGO_LDFLAGS="{{CGO_LDFLAGS_VAL}}" \
      go build -trimpath -ldflags "$LDFLAGS" -o {{BINARY}} .

# go vet on pure (non-CGo) packages
vet:
    go vet -tags nocgo ./...

# Run tests on pure (non-CGo) packages, no whisper build required
test:
    go test -tags nocgo -race -count=1 ./...

# Full first-time setup: deps + libs + model + build
setup: libs model build

# Remove binary and whisper build artifacts (keeps source and models)
clean:
    rm -f {{BINARY}}
    rm -rf {{WHISPER_BUILD}}

# Build the release artefact goreleaser expects (native arch only; CGo cannot cross-compile)
build-artifact: libs
    #!/usr/bin/env bash
    set -euo pipefail
    VERSION=$(git describe --tags --always --dirty 2>/dev/null || echo "dev")
    LDFLAGS="-s -w -X github.com/fclesio/podcast2markdown/cmd.version=$VERSION"
    ARCH=$(go env GOARCH)
    CGO_CFLAGS="{{CGO_CFLAGS_VAL}}" \
      CGO_LDFLAGS="{{CGO_LDFLAGS_VAL}}" \
      go build -trimpath -ldflags "$LDFLAGS" -o {{BINARY}}_darwin_$ARCH .

# Build darwin arm64 + amd64 binaries locally (amd64 needs a matching CGo toolchain)
build-all:
    #!/usr/bin/env bash
    set -euo pipefail
    VERSION=$(git describe --tags --always --dirty 2>/dev/null || echo "dev")
    LDFLAGS="-s -w -X github.com/fclesio/podcast2markdown/cmd.version=$VERSION"
    for ARCH in arm64 amd64; do
      echo "[build] darwin/$ARCH..."
      CGO_CFLAGS="{{CGO_CFLAGS_VAL}}" \
        CGO_LDFLAGS="{{CGO_LDFLAGS_VAL}}" \
        GOARCH=$ARCH \
        go build -trimpath -ldflags "$LDFLAGS" \
        -o podcast2markdown_darwin_$ARCH .
    done
    echo "[build-all] releases ship darwin/arm64 only; CGo cannot be cross-compiled"

# Tag and push a release (triggers GitHub Actions goreleaser). Usage: just release VERSION=v0.1.0
release VERSION:
    #!/usr/bin/env bash
    set -euo pipefail
    just test
    just vet
    echo "[release] tagging {{VERSION}}..."
    git tag -a {{VERSION}} -m "Release {{VERSION}}"
    git push origin {{VERSION}}

# Local goreleaser snapshot (requires goreleaser installed, darwin binaries only)
release-dry:
    just build-all
    goreleaser release --snapshot --clean
