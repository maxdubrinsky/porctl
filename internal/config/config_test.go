package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "config.toml")
	want := &Config{
		APIKey:    "pk1_abc",
		SecretKey: "sk1_xyz",
		Output:    "json",
		BaseURL:   "https://api.example",
		ReadOnly:  true,
	}
	if err := Save(path, want); err != nil {
		t.Fatal(err)
	}
	// The file may hold secrets — it must be 0600.
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := fi.Mode().Perm(); perm != 0o600 {
		t.Errorf("perm = %v, want 0600", perm)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if *got != *want {
		t.Errorf("round trip = %+v, want %+v", got, want)
	}
}

func TestLoadMissingFileIsEmpty(t *testing.T) {
	got, err := Load(filepath.Join(t.TempDir(), "does-not-exist.toml"))
	if err != nil {
		t.Fatalf("missing file should not error: %v", err)
	}
	if got == nil || *got != (Config{}) {
		t.Errorf("missing file should yield empty Config, got %+v", got)
	}
}

func TestDefaultPathHonorsXDG(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/tmp/xdg-test")
	if p := DefaultPath(); p != "/tmp/xdg-test/porctl/config.toml" {
		t.Errorf("DefaultPath = %q", p)
	}
}
