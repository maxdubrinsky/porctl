package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func boolStr(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// dateOnly trims a "2026-05-30 12:00:00" timestamp down to the date.
func dateOnly(s string) string {
	if i := strings.IndexByte(s, ' '); i > 0 {
		return s[:i]
	}
	return s
}

// normalizeName maps the apex aliases ("@", ".") to the empty subdomain the API
// expects.
func normalizeName(s string) string {
	switch s {
	case "@", ".":
		return ""
	default:
		return s
	}
}

// subdomainOf reduces a fully-qualified record name to the subdomain portion
// relative to domain ("" for the apex).
func subdomainOf(fqdn, domain string) string {
	if strings.EqualFold(fqdn, domain) {
		return ""
	}
	return strings.TrimSuffix(fqdn, "."+domain)
}

// matchesName reports whether a record's fully-qualified name corresponds to
// the requested subdomain of domain.
func matchesName(fqdn, sub, domain string) bool {
	switch normalizeName(strings.TrimSuffix(sub, ".")) {
	case "":
		return strings.EqualFold(fqdn, domain)
	default:
		return strings.EqualFold(fqdn, strings.TrimSuffix(sub, ".")+"."+domain)
	}
}

// isInteractive reports whether stdin is a terminal.
func isInteractive() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

// confirm prompts on stderr for a yes/no answer.
func confirm(cmd *cobra.Command, prompt string) (bool, error) {
	fmt.Fprintf(cmd.ErrOrStderr(), "%s [y/N]: ", prompt)
	line, err := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
	if err != nil && err != io.EOF {
		return false, err
	}
	switch strings.TrimSpace(strings.ToLower(line)) {
	case "y", "yes":
		return true, nil
	default:
		return false, nil
	}
}

// writeSecretFile writes data to path with the given permissions, creating the
// parent directory if needed.
func writeSecretFile(path, data string, perm os.FileMode) error {
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, []byte(data), perm)
}
