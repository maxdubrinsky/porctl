package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestOpenInEditor verifies the temp-file round trip and editor invocation using
// a fake $EDITOR script (the harness has no TTY for an interactive editor).
func TestOpenInEditor(t *testing.T) {
	dir := t.TempDir()
	ed := filepath.Join(dir, "fake-editor.sh")
	// The "editor" appends a line to the file it is given.
	if err := os.WriteFile(ed, []byte("#!/bin/sh\nprintf 'ADDED-LINE\\n' >> \"$1\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", ed)

	out, err := openInEditor("original-content\n", "zone")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "original-content") {
		t.Errorf("initial content missing from editor output: %q", out)
	}
	if !strings.Contains(out, "ADDED-LINE") {
		t.Errorf("editor change not captured: %q", out)
	}
}
