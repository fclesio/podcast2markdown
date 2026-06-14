package model

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestVerifySHA256Mismatch(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "fake.bin")
	if err := os.WriteFile(p, []byte("not the model"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Verify(p); err == nil {
		t.Error("expected SHA256 mismatch error")
	}
}

func TestVerifySHA256OnTinyFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "tiny.bin")
	data := []byte("hello")
	if err := os.WriteFile(p, data, 0644); err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(data)
	if err := verifySHA256(p, hex.EncodeToString(h[:])); err != nil {
		t.Errorf("verifySHA256: %v", err)
	}
}
