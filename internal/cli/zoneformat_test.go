package cli

import (
	"strings"
	"testing"

	"go.rpc.cafe/porctl/porkbun"
)

func sampleRecords() []porkbun.Record {
	return []porkbun.Record{
		{ID: "1", Name: "example.com", Type: "A", Content: "1.2.3.4", TTL: 600},
		{ID: "2", Name: "www.example.com", Type: "CNAME", Content: "example.com", TTL: 600},
		{ID: "3", Name: "example.com", Type: "MX", Content: "mail.example.com", TTL: 600, Prio: 10},
		{ID: "4", Name: "example.com", Type: "TXT", Content: "v=spf1 -all", TTL: 3600},
	}
}

func TestZoneRoundTrip(t *testing.T) {
	recs := sampleRecords()
	buf := marshalZone(recs, "example.com")

	got, err := parseZone(buf, "example.com")
	if err != nil {
		t.Fatalf("parseZone: %v", err)
	}
	if len(got) != 4 {
		t.Fatalf("got %d records, want 4:\n%s", len(got), buf)
	}

	// Apex A
	if got[0].ID != "1" || got[0].Name != "" || got[0].Type != "A" || got[0].Content != "1.2.3.4" || got[0].TTL != 600 {
		t.Errorf("apex A round-trip: %+v", got[0])
	}
	// CNAME with trailing dot tolerated; subdomain reduced
	if got[1].Name != "www" || got[1].Content != "example.com" {
		t.Errorf("www CNAME: %+v", got[1])
	}
	// MX priority folded out of content
	if got[2].Type != "MX" || got[2].Prio == nil || *got[2].Prio != 10 || got[2].Content != "mail.example.com" {
		t.Errorf("MX prio: %+v (prio=%v)", got[2], got[2].Prio)
	}
	// TXT with a space survives quoting
	if got[3].Type != "TXT" || got[3].Content != "v=spf1 -all" {
		t.Errorf("TXT: %+v", got[3])
	}

	// A clean round-trip should diff to zero changes.
	plan, err := diffRecords(recs, got, "example.com")
	if err != nil {
		t.Fatalf("diff: %v", err)
	}
	if len(plan) != 0 {
		t.Errorf("clean round-trip should yield no changes, got %d: %+v", len(plan), plan)
	}
}

func TestZoneParseQuirks(t *testing.T) {
	buf := `
; a comment line
$TTL 900
@        IN  A   9.9.9.9      ; #1   inline ; semicolons ignored
blog         CNAME  example.com.    ; #2
@        300 TXT  "hello ; world"    ; #3
`
	got, err := parseZone(buf, "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("want 3, got %d: %+v", len(got), got)
	}
	if got[0].TTL != 900 { // class IN skipped, $TTL applied... actually explicit ttl absent -> default
		t.Errorf("apex A ttl = %d, want 900 (from $TTL)", got[0].TTL)
	}
	if got[0].ID != "1" {
		t.Errorf("apex A id = %q", got[0].ID)
	}
	if got[1].TTL != 900 || got[1].Name != "blog" {
		t.Errorf("blog defaults: %+v", got[1])
	}
	// semicolon inside quotes must not be treated as a comment
	if got[2].Content != "hello ; world" || got[2].TTL != 300 {
		t.Errorf("quoted TXT with semicolon: %+v", got[2])
	}
}

func TestDiffCreateUpdateDelete(t *testing.T) {
	current := sampleRecords()
	desired := []desiredRecord{
		// unchanged apex A (id 1)
		{ID: "1", Name: "", Type: "A", Content: "1.2.3.4", TTL: 600},
		// changed CNAME content (id 2)
		{ID: "2", Name: "www", Type: "CNAME", Content: "other.com", TTL: 600},
		// id 3 (MX) and id 4 (TXT) dropped -> delete
		// new record -> create
		{Name: "blog", Type: "A", Content: "5.5.5.5", TTL: 600},
	}
	plan, err := diffRecords(current, desired, "example.com")
	if err != nil {
		t.Fatal(err)
	}
	var nc, nu, nd int
	for _, c := range plan {
		switch c.action {
		case actionCreate:
			nc++
		case actionUpdate:
			nu++
		case actionDelete:
			nd++
		}
	}
	if nc != 1 || nu != 1 || nd != 2 {
		t.Errorf("plan counts: create=%d update=%d delete=%d (want 1/1/2)", nc, nu, nd)
	}
}

func TestDiffRejectsUnknownAndDuplicateID(t *testing.T) {
	current := sampleRecords()

	_, err := diffRecords(current, []desiredRecord{
		{ID: "999", Name: "x", Type: "A", Content: "1.1.1.1"},
	}, "example.com")
	if err == nil || !strings.Contains(err.Error(), "unknown record id") {
		t.Errorf("unknown id: want error, got %v", err)
	}

	_, err = diffRecords(current, []desiredRecord{
		{ID: "1", Name: "", Type: "A", Content: "1.2.3.4"},
		{ID: "1", Name: "", Type: "A", Content: "9.9.9.9"},
	}, "example.com")
	if err == nil || !strings.Contains(err.Error(), "duplicate record id") {
		t.Errorf("duplicate id: want error, got %v", err)
	}
}

func TestYAMLRoundTrip(t *testing.T) {
	recs := sampleRecords()
	buf := marshalYAML(recs, "example.com")
	got, err := parseYAML(buf, "example.com")
	if err != nil {
		t.Fatalf("parseYAML: %v", err)
	}
	plan, err := diffRecords(recs, got, "example.com")
	if err != nil {
		t.Fatalf("diff: %v", err)
	}
	if len(plan) != 0 {
		t.Errorf("YAML round-trip should yield no changes, got %d: %+v", len(plan), plan)
	}
	// apex name renders as "@"
	if !strings.Contains(buf, `name: "@"`) && !strings.Contains(buf, "name: '@'") {
		t.Errorf("apex should render as @ in YAML:\n%s", buf)
	}
}
