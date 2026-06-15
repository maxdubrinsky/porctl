package cli

import "os"

// colorOn reports whether to emit ANSI styling. It is computed once at startup
// and honors NO_COLOR (https://no-color.org) and PORCTL_NO_COLOR as well as a
// non-terminal stdout. Styling is only applied to human (table) output, never
// to JSON. Color is implemented with bare ANSI codes to keep the dependency
// tree minimal.
var colorOn = detectColor()

func detectColor() bool {
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return false
	}
	if _, ok := os.LookupEnv("PORCTL_NO_COLOR"); ok {
		return false
	}
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

const ansiReset = "\x1b[0m"

// style is an ANSI SGR prefix. Its zero value renders without styling.
type style string

const (
	styleHeader style = "\x1b[1m"    // bold
	styleOK     style = "\x1b[32m"   // green
	styleCreate style = "\x1b[32m"   // green
	styleUpdate style = "\x1b[33m"   // yellow
	styleDelete style = "\x1b[31m"   // red
	styleWarn   style = "\x1b[1;31m" // bold red
)

// Render wraps s in the style's ANSI codes when color is enabled.
func (st style) Render(s string) string {
	if !colorOn || st == "" {
		return s
	}
	return string(st) + s + ansiReset
}

// paint renders s with style only when color is enabled.
func paint(st style, s string) string { return st.Render(s) }
