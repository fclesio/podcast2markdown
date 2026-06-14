package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadMissing(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("PODCAST2MARKDOWN_CONFIG", filepath.Join(tmp, "nonexistent.json"))
	cfg := Load()
	if cfg == nil {
		t.Fatal("Load returned nil")
	}
	if cfg.DefaultOutputDir != "" {
		t.Errorf("expected empty DefaultOutputDir, got %q", cfg.DefaultOutputDir)
	}
}

func TestSaveLoad(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("PODCAST2MARKDOWN_CONFIG", filepath.Join(tmp, "config.json"))

	want := &Config{DefaultOutputDir: "/tmp/transcripts"}
	if err := Save(want); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got := Load()
	if got.DefaultOutputDir != want.DefaultOutputDir {
		t.Errorf("got %q, want %q", got.DefaultOutputDir, want.DefaultOutputDir)
	}
}

func TestConfigPathEnvOverride(t *testing.T) {
	custom := "/tmp/custom-config.json"
	t.Setenv("PODCAST2MARKDOWN_CONFIG", custom)
	if got := ConfigPath(); got != custom {
		t.Errorf("ConfigPath() = %q, want %q", got, custom)
	}
}

func TestConfigPathDefault(t *testing.T) {
	t.Setenv("PODCAST2MARKDOWN_CONFIG", "")
	p := ConfigPath()
	home, _ := os.UserHomeDir()
	want := filepath.Join(home, ".podcast2markdown.json")
	if p != want {
		t.Errorf("ConfigPath() = %q, want %q", p, want)
	}
}

func TestSavePermissions(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("PODCAST2MARKDOWN_CONFIG", filepath.Join(tmp, "config.json"))
	if err := Save(&Config{DefaultOutputDir: "/tmp"}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	fi, err := os.Stat(ConfigPath())
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if mode := fi.Mode().Perm(); mode != 0600 {
		t.Errorf("file permissions = %o, want 0600", mode)
	}
}
