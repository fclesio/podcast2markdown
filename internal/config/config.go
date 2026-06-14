package config

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Config holds user preferences persisted across runs.
type Config struct {
	DefaultOutputDir string `json:"default_output_dir,omitempty"`
}

// ConfigPath returns the path to the config file.
// Overridable via PODCAST2MARKDOWN_CONFIG for testing.
func ConfigPath() string {
	if v := os.Getenv("PODCAST2MARKDOWN_CONFIG"); v != "" {
		return v
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ".podcast2markdown.json"
	}
	return filepath.Join(home, ".podcast2markdown.json")
}

// Load reads the config file. Returns an empty Config on missing or invalid file.
func Load() *Config {
	data, err := os.ReadFile(ConfigPath())
	if err != nil {
		return &Config{}
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return &Config{}
	}
	return &cfg
}

// Save writes the config file with 0600 permissions.
func Save(cfg *Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(ConfigPath(), data, 0600)
}

// PromptOutputDir asks the user for a default output directory on first run.
// Returns the chosen path (already tilde-expanded). Only call when stdin is a TTY.
func PromptOutputDir(fallback string) string {
	fmt.Fprintf(os.Stderr, "\nNo default output folder configured.\nWhere should podcast2markdown save transcripts? [%s]: ", fallback)
	reader := bufio.NewReader(os.Stdin)
	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(line)
	if line == "" {
		return fallback
	}
	return expandHome(line)
}

func expandHome(p string) string {
	if !strings.HasPrefix(p, "~/") {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return p
	}
	return filepath.Join(home, p[2:])
}
