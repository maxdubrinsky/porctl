package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

// Format is an output rendering mode.
type Format string

const (
	formatTable Format = "table"
	formatJSON  Format = "json"
)

func parseFormat(s string) (Format, error) {
	switch Format(strings.ToLower(s)) {
	case formatTable, "":
		return formatTable, nil
	case formatJSON:
		return formatJSON, nil
	default:
		return "", fmt.Errorf("invalid output format %q (want: table, json)", s)
	}
}

// Table is a simple columnar table for human-readable output. Columns are
// tab-aligned via text/tabwriter.
type Table struct {
	Columns []string
	Rows    [][]string
}

// AddRow appends a row of cells.
func (t *Table) AddRow(cells ...string) { t.Rows = append(t.Rows, cells) }

func renderTable(w io.Writer, t *Table, emptyMsg string) {
	if t == nil || (len(t.Rows) == 0 && emptyMsg != "") {
		fmt.Fprintln(w, emptyMsg)
		return
	}
	// Render through tabwriter into a buffer first, then apply color to the
	// already-aligned text — styling cells directly would feed ANSI bytes into
	// tabwriter's width math and break column alignment.
	var buf bytes.Buffer
	tw := tabwriter.NewWriter(&buf, 0, 4, 2, ' ', 0)
	if len(t.Columns) > 0 {
		fmt.Fprintln(tw, strings.Join(t.Columns, "\t"))
	}
	for _, row := range t.Rows {
		fmt.Fprintln(tw, strings.Join(row, "\t"))
	}
	tw.Flush()

	out := buf.String()
	if colorOn && len(t.Columns) > 0 {
		if nl := strings.IndexByte(out, '\n'); nl >= 0 {
			out = styleHeader.Render(out[:nl]) + out[nl:]
		}
	}
	io.WriteString(w, out)
}

func renderJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}
