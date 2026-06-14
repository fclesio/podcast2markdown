package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSpotifyEpisodeID(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"https://open.spotify.com/episode/4rOoJ6Egrf8K2IrywzwOMk", "4rOoJ6Egrf8K2IrywzwOMk"},
		{"https://open.spotify.com/episode/4rOoJ6Egrf8K2IrywzwOMk?si=abc123", "4rOoJ6Egrf8K2IrywzwOMk"},
		{"https://example.com/not-spotify", ""},
	}
	for _, tc := range cases {
		var got string
		if m := reSpotify.FindStringSubmatch(tc.in); len(m) >= 2 {
			got = m[1]
		}
		if got != tc.want {
			t.Errorf("reSpotify on %q = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestSanitizePath(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"The Knowledge Project_The Art of Clear Thinking", "The_Knowledge_Project_The_Art_of_Clear_Thinking"},
		{"Hello: World!", "Hello_World"},
		{"episode/name", "episodename"},
	}
	for _, tc := range cases {
		got := sanitizePath(tc.in)
		if got != tc.want {
			t.Errorf("sanitizePath(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestResolveOutputBase(t *testing.T) {
	tmp := t.TempDir()
	// point config to a non-existent file so tests are hermetic
	t.Setenv("PODCAST2MARKDOWN_CONFIG", filepath.Join(tmp, "config.json"))

	// flag set
	flagOutput = "/tmp/out1"
	t.Setenv(envOutputDir, "")
	if got := resolveOutputBase(); got != "/tmp/out1" {
		t.Errorf("flag override: got %q", got)
	}
	// env only
	flagOutput = ""
	t.Setenv(envOutputDir, "/tmp/out2")
	if got := resolveOutputBase(); got != "/tmp/out2" {
		t.Errorf("env override: got %q", got)
	}
	// config file
	flagOutput = ""
	t.Setenv(envOutputDir, "")
	cfgPath := filepath.Join(tmp, "config.json")
	data, _ := json.Marshal(map[string]string{"default_output_dir": "/tmp/from-config"})
	os.WriteFile(cfgPath, data, 0600)
	if got := resolveOutputBase(); got != "/tmp/from-config" {
		t.Errorf("config override: got %q want %q", got, "/tmp/from-config")
	}
	// default (no flag, no env, no config)
	os.Remove(cfgPath)
	if got := resolveOutputBase(); got != defaultOutputDir {
		t.Errorf("default: got %q want %q", got, defaultOutputDir)
	}
}
