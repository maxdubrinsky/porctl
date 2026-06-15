package cli

import (
	"bufio"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"text/tabwriter"

	"go.rpc.cafe/porctl/porkbun"
	"gopkg.in/yaml.v3"
)

// desiredRecord is one record as expressed in an edit buffer. A nil pointer
// field means "not specified — preserve the current value on update". An empty
// ID means the record is new and should be created.
type desiredRecord struct {
	ID      string
	Name    string // subdomain only ("" = apex)
	Type    string
	Content string
	TTL     int     // 0 = unspecified / account default
	Prio    *int    // nil = unspecified
	Notes   *string // nil = unspecified (zone format never sets notes)
}

// editFormat is a buffer serialization (zone file or YAML).
type editFormat string

const (
	formatZone editFormat = "zone"
	formatYAML editFormat = "yaml"
)

func parseEditFormat(s string) (editFormat, error) {
	switch editFormat(strings.ToLower(s)) {
	case formatZone, "":
		return formatZone, nil
	case formatYAML, "yml":
		return formatYAML, nil
	default:
		return "", fmt.Errorf("invalid --format %q (want: zone, yaml)", s)
	}
}

func (f editFormat) ext() string {
	if f == formatYAML {
		return "yaml"
	}
	return "zone"
}

func (f editFormat) marshal(records []porkbun.Record, domain string) string {
	if f == formatYAML {
		return marshalYAML(records, domain)
	}
	return marshalZone(records, domain)
}

func (f editFormat) parse(buf, domain string) ([]desiredRecord, error) {
	if f == formatYAML {
		return parseYAML(buf, domain)
	}
	return parseZone(buf, domain)
}

// --- shared helpers ---

// toSubdomain reduces a name token (which may be "@", an FQDN, or already a
// subdomain) to the subdomain portion relative to domain ("" = apex).
func toSubdomain(token, domain string) string {
	token = strings.TrimSuffix(strings.TrimSpace(token), ".")
	if token == "@" || token == "" {
		return ""
	}
	if strings.EqualFold(token, domain) {
		return ""
	}
	if strings.HasSuffix(strings.ToLower(token), "."+strings.ToLower(domain)) {
		return token[:len(token)-len(domain)-1]
	}
	return token
}

// displayName renders a subdomain for a buffer ("" -> "@").
func displayName(sub string) string {
	if sub == "" {
		return "@"
	}
	return sub
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func ptr[T any](v T) *T { return &v }

// --- zone format ---

var zoneIDRe = regexp.MustCompile(`#(\d+)`)

const zoneHeader = `; %s — edit, save and close to apply.
;
; One record per line:  NAME  TTL  TYPE  CONTENT
;   @ = apex, * = wildcard.  MX/SRV priority goes first in CONTENT (e.g. "10 mail.%s.").
;   Lines ending in  ; #<id>  are existing records — keep the id intact.
;   Add a line (no id) to create. Remove a line to delete. Change a line to update.
;
`

func marshalZone(records []porkbun.Record, domain string) string {
	var b strings.Builder
	fmt.Fprintf(&b, zoneHeader, domain, domain)

	tw := tabwriter.NewWriter(&b, 0, 4, 2, ' ', 0)
	for _, r := range records {
		fmt.Fprintf(tw, "%s\t%d\t%s\t%s\t; #%s\n",
			displayName(toSubdomain(r.Name, domain)),
			r.TTL.Int(),
			strings.ToUpper(r.Type),
			zoneRData(r),
			r.ID,
		)
	}
	tw.Flush()
	return b.String()
}

// zoneRData renders a record's content for a zone line, folding MX/SRV priority
// in and quoting TXT.
func zoneRData(r porkbun.Record) string {
	content := r.Content
	if strings.EqualFold(r.Type, "TXT") {
		content = quoteTXT(content)
	}
	if (strings.EqualFold(r.Type, "MX") || strings.EqualFold(r.Type, "SRV")) && r.Prio != 0 {
		return fmt.Sprintf("%d %s", r.Prio.Int(), content)
	}
	return content
}

func parseZone(buf, domain string) ([]desiredRecord, error) {
	var out []desiredRecord
	defaultTTL := 0

	sc := bufio.NewScanner(strings.NewReader(buf))
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for line := 1; sc.Scan(); line++ {
		raw := strings.TrimRight(sc.Text(), "\r")
		data, comment := stripZoneComment(raw)
		data = strings.TrimSpace(data)
		if data == "" {
			continue
		}
		if strings.HasPrefix(data, "$") {
			f := strings.Fields(data)
			if len(f) >= 2 && strings.EqualFold(f[0], "$TTL") && isAllDigits(f[1]) {
				defaultTTL, _ = strconv.Atoi(f[1])
			}
			continue // ignore $ORIGIN and other directives
		}

		fields := zoneFields(data)
		idx := 0

		name := toSubdomain(fields[idx], domain)
		idx++

		ttl := defaultTTL
		if idx < len(fields) && isAllDigits(fields[idx]) {
			ttl, _ = strconv.Atoi(fields[idx])
			idx++
		}
		if idx < len(fields) && strings.EqualFold(fields[idx], "IN") {
			idx++ // optional class
		}
		if idx >= len(fields) {
			return nil, fmt.Errorf("line %d: missing record type", line)
		}
		rtype := strings.ToUpper(fields[idx])
		idx++

		rdata := fields[idx:]
		if len(rdata) == 0 {
			return nil, fmt.Errorf("line %d: %s record %q has no content", line, rtype, displayName(name))
		}

		var prio *int
		if (rtype == "MX" || rtype == "SRV") && isAllDigits(rdata[0]) {
			p, _ := strconv.Atoi(rdata[0])
			prio = &p
			rdata = rdata[1:]
		}

		content := strings.Join(rdata, " ")
		if rtype == "TXT" {
			content = unquoteTXT(content)
		} else {
			content = strings.TrimSuffix(content, ".")
		}

		out = append(out, desiredRecord{
			ID:      zoneID(comment),
			Name:    name,
			Type:    rtype,
			Content: content,
			TTL:     ttl,
			Prio:    prio,
		})
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// stripZoneComment splits a line at its first unquoted ';'.
func stripZoneComment(line string) (data, comment string) {
	inQuote := false
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case '"':
			inQuote = !inQuote
		case ';':
			if !inQuote {
				return line[:i], line[i+1:]
			}
		}
	}
	return line, ""
}

func zoneID(comment string) string {
	if m := zoneIDRe.FindStringSubmatch(comment); m != nil {
		return m[1]
	}
	return ""
}

// zoneFields splits on whitespace while keeping double-quoted spans intact.
func zoneFields(s string) []string {
	var out []string
	var cur strings.Builder
	inQuote := false
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '"':
			inQuote = !inQuote
			cur.WriteByte(c)
		case (c == ' ' || c == '\t') && !inQuote:
			flush()
		default:
			cur.WriteByte(c)
		}
	}
	flush()
	return out
}

func quoteTXT(s string) string {
	return `"` + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), `"`, `\"`) + `"`
}

func unquoteTXT(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		inner := s[1 : len(s)-1]
		inner = strings.ReplaceAll(inner, `\"`, `"`)
		inner = strings.ReplaceAll(inner, `\\`, `\`)
		return inner
	}
	return s
}

// --- YAML format ---

type yamlRecord struct {
	ID      string `yaml:"id,omitempty"`
	Name    string `yaml:"name"`
	Type    string `yaml:"type"`
	Content string `yaml:"content"`
	TTL     int    `yaml:"ttl,omitempty"`
	Prio    *int   `yaml:"prio,omitempty"`
	Notes   string `yaml:"notes,omitempty"`
}

func marshalYAML(records []porkbun.Record, domain string) string {
	rows := make([]yamlRecord, 0, len(records))
	for _, r := range records {
		row := yamlRecord{
			ID:      r.ID,
			Name:    displayName(toSubdomain(r.Name, domain)),
			Type:    strings.ToUpper(r.Type),
			Content: r.Content,
			TTL:     r.TTL.Int(),
			Notes:   r.Notes,
		}
		if r.Prio != 0 {
			row.Prio = ptr(r.Prio.Int())
		}
		rows = append(rows, row)
	}
	data, _ := yaml.Marshal(rows)
	header := fmt.Sprintf("# %s — edit values, save and close to apply.\n"+
		"# Keep 'id' on existing records (omit it to create one). Remove an item to delete it.\n"+
		"# name: \"@\" is the apex.\n", domain)
	return header + string(data)
}

func parseYAML(buf, domain string) ([]desiredRecord, error) {
	var rows []yamlRecord
	if err := yaml.Unmarshal([]byte(buf), &rows); err != nil {
		return nil, fmt.Errorf("parsing YAML: %w", err)
	}
	out := make([]desiredRecord, 0, len(rows))
	for _, row := range rows {
		out = append(out, desiredRecord{
			ID:      strings.TrimSpace(row.ID),
			Name:    toSubdomain(row.Name, domain),
			Type:    strings.ToUpper(strings.TrimSpace(row.Type)),
			Content: row.Content,
			TTL:     row.TTL,
			Prio:    row.Prio,
			Notes:   ptr(row.Notes), // YAML always carries notes, so it can clear them
		})
	}
	return out, nil
}

// --- diff ---

type changeAction string

const (
	actionCreate changeAction = "create"
	actionUpdate changeAction = "update"
	actionDelete changeAction = "delete"
)

type change struct {
	action  changeAction
	desired desiredRecord   // create / update
	current *porkbun.Record // update / delete
}

// diffRecords computes the changes needed to turn current into desired. Records
// are matched by ID; a desired record with no ID is a create, and any current
// record whose ID is absent from desired is a delete.
func diffRecords(current []porkbun.Record, desired []desiredRecord, domain string) ([]change, error) {
	byID := make(map[string]porkbun.Record, len(current))
	for _, r := range current {
		byID[r.ID] = r
	}

	seen := make(map[string]bool)
	var changes []change

	for i, d := range desired {
		if d.Type == "" || d.Content == "" {
			return nil, fmt.Errorf("record %d (%s): both type and content are required", i+1, displayName(d.Name))
		}
		if d.ID == "" {
			changes = append(changes, change{action: actionCreate, desired: d})
			continue
		}
		if seen[d.ID] {
			return nil, fmt.Errorf("duplicate record id %s in buffer", d.ID)
		}
		cur, ok := byID[d.ID]
		if !ok {
			return nil, fmt.Errorf("unknown record id %s (not in the current zone); remove the id to create a new record", d.ID)
		}
		seen[d.ID] = true
		if recordDiffers(cur, d, domain) {
			c := cur
			changes = append(changes, change{action: actionUpdate, desired: d, current: &c})
		}
	}

	for _, r := range current {
		if !seen[r.ID] {
			rr := r
			changes = append(changes, change{action: actionDelete, current: &rr})
		}
	}
	return changes, nil
}

func recordDiffers(cur porkbun.Record, d desiredRecord, domain string) bool {
	if !strings.EqualFold(cur.Type, d.Type) {
		return true
	}
	if toSubdomain(cur.Name, domain) != d.Name {
		return true
	}
	if cur.Content != d.Content {
		return true
	}
	if d.TTL != 0 && cur.TTL.Int() != d.TTL {
		return true
	}
	if d.Prio != nil && cur.Prio.Int() != *d.Prio {
		return true
	}
	if d.Notes != nil && cur.Notes != *d.Notes {
		return true
	}
	return false
}

// toInput builds the SDK request for a create (cur == nil) or update, preserving
// fields the buffer did not specify.
func (d desiredRecord) toInput(cur *porkbun.Record) porkbun.RecordInput {
	in := porkbun.RecordInput{
		Name:    d.Name,
		Type:    d.Type,
		Content: d.Content,
		TTL:     d.TTL,
		Prio:    d.Prio,
	}
	switch {
	case d.Notes != nil:
		in.Notes = *d.Notes
	case cur != nil:
		in.Notes = cur.Notes
	}
	if d.TTL == 0 && cur != nil {
		in.TTL = cur.TTL.Int()
	}
	if d.Prio == nil && cur != nil && cur.Prio != 0 {
		in.Prio = ptr(cur.Prio.Int())
	}
	return in
}
