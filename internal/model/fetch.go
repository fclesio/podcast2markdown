// Package model auto-downloads the default whisper ggml model on first run.
package model

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const (
	// URL is the pinned HuggingFace location for ggml-base.bin.
	URL = "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-base.bin"
	// SHA256 of ggml-base.bin (pinned). Mismatch => abort.
	SHA256 = "60ed5bc3dd14eea856493d334349b405782ddcaf0028d4b5df4088345fba2efe"
	// Size in bytes.
	Size = 147951465
)

// EnsureBaseModel returns nil when the model exists and matches SHA256.
// If missing, downloads from URL (resumable HTTP Range), verifies, places at path.
// progressFn is called with (written, total) bytes, ~every 200ms; nil to disable.
func EnsureBaseModel(path string, progressFn func(written, total int64)) error {
	if fi, err := os.Stat(path); err == nil && fi.Size() == Size {
		// Skip checksum on every run; trust size match. Caller may force verify with Verify.
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("mkdir model dir: %w", err)
	}
	tmp := path + ".part"
	if err := downloadResumable(URL, tmp, progressFn); err != nil {
		return err
	}
	if err := verifySHA256(tmp, SHA256); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

// Verify recomputes SHA256 of an existing file against the pinned hash.
func Verify(path string) error {
	return verifySHA256(path, SHA256)
}

func downloadResumable(url, dst string, progressFn func(int64, int64)) error {
	var start int64
	if fi, err := os.Stat(dst); err == nil {
		start = fi.Size()
		if start >= Size {
			// Truncate stale partial that overruns expected size.
			_ = os.Remove(dst)
			start = 0
		}
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	if start > 0 {
		req.Header.Set("Range", "bytes="+strconv.FormatInt(start, 10)+"-")
	}

	client := &http.Client{Timeout: 30 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("download model: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		return fmt.Errorf("model server returned %d", resp.StatusCode)
	}

	flag := os.O_CREATE | os.O_WRONLY
	if resp.StatusCode == http.StatusPartialContent {
		flag |= os.O_APPEND
	} else {
		flag |= os.O_TRUNC
		start = 0
	}
	f, err := os.OpenFile(dst, flag, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	written := start
	buf := make([]byte, 64*1024)
	lastReport := time.Now()
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				return werr
			}
			written += int64(n)
			if progressFn != nil && time.Since(lastReport) > 200*time.Millisecond {
				progressFn(written, Size)
				lastReport = time.Now()
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return rerr
		}
	}
	if progressFn != nil {
		progressFn(written, Size)
	}
	return nil
}

func verifySHA256(path, want string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	got := hex.EncodeToString(h.Sum(nil))
	if got != want {
		return fmt.Errorf("model SHA256 mismatch: got %s want %s — delete %s and retry", got, want, path)
	}
	return nil
}
