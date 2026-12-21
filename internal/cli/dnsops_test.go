package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDNSOpsMutatingCommandsRegistered(t *testing.T) {
	NewRootCommand("test")
	for _, key := range []string{"dns import", "dns restore"} {
		if !mutatingCommands[key] {
			t.Errorf("mutatingCommands[%q] = false, want true", key)
		}
	}
}

func TestDNSOpsBlockedInReadOnly(t *testing.T) {
	for _, args := range [][]string{
		{"--read-only", "dns", "import", "example.com"},
		{"--read-only", "dns", "restore", "example.com", "1234", "--yes"},
	} {
		root := NewRootCommand("test")
		root.SetArgs(args)
		err := root.Execute()
		if err == nil || !strings.Contains(err.Error(), "read-only") {
			t.Errorf("args %v: err = %v, want read-only refusal", args, err)
		}
	}
}

func TestReadImportRecords(t *testing.T) {
	dir := t.TempDir()
	arrayPath := filepath.Join(dir, "array.json")
	if err := os.WriteFile(arrayPath, []byte(`[{"name":"www","type":"A","content":"1.2.3.4","ttl":600}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	recs, err := readImportRecords(arrayPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 1 || recs[0].Name != "www" || recs[0].Type != "A" || recs[0].Content != "1.2.3.4" || recs[0].TTL != 600 {
		t.Errorf("array records = %+v", recs)
	}

	objectPath := filepath.Join(dir, "object.json")
	if err := os.WriteFile(objectPath, []byte(`{"domain":"example.com","recordCount":2,"records":[{"name":"www","type":"A","content":"1.2.3.4"},{"name":"example.com","type":"MX","content":"mail.example.com","prio":10}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	recs, err = readImportRecords(objectPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 2 || recs[1].Prio == nil || *recs[1].Prio != 10 {
		t.Errorf("object records = %+v", recs)
	}

	badPath := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(badPath, []byte(`{"domain":"example.com"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := readImportRecords(badPath); err == nil {
		t.Error("expected error for object without records field")
	}
}
