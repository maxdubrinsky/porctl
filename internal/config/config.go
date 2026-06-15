// Package config loads and saves porctl's optional TOML configuration file,
// which supplies default credentials and settings beneath any flags or
// environment variables.
package config

import (
	"fmt"
	"os"
	"path/filepath"

	toml "github.com/pelletier/go-toml/v2"
)

// Config holds the values porctl can read from its configuration file. Every
// field is optional: a missing file yields a zero-value Config, and empty
// fields fall through to flags and environment variables.
type Config struct {
	APIKey    string `toml:"api_key,omitempty"`
	SecretKey string `toml:"secret_key,omitempty"`
	Output    string `toml:"output,omitempty"`
	BaseURL   string `toml:"base_url,omitempty"`
	ReadOnly  bool   `toml:"read_only,omitempty"`
}

// DefaultPath returns the location of porctl's configuration file. It honors
// $XDG_CONFIG_HOME and otherwise falls back to ~/.config, even on macOS, so the
// path is predictable across platforms.
func DefaultPath() string {
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			// Fall back to a relative path; callers surface any later error.
			return filepath.Join(".config", "porctl", "config.toml")
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "porctl", "config.toml")
}

// Load reads and parses the TOML config at path. A missing file is not an
// error: it returns a zero-value *Config so callers can treat "no config" the
// same as "empty config".
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{}, nil
		}
		return nil, fmt.Errorf("config: read %s: %w", path, err)
	}
	var c Config
	if err := toml.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("config: parse %s: %w", path, err)
	}
	return &c, nil
}

// Save writes c as TOML to path, creating the parent directory (0700) if
// needed. The file is written 0600 because it may contain credentials.
func Save(path string, c *Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("config: create directory for %s: %w", path, err)
	}
	data, err := toml.Marshal(c)
	if err != nil {
		return fmt.Errorf("config: encode %s: %w", path, err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("config: write %s: %w", path, err)
	}
	return nil
}
