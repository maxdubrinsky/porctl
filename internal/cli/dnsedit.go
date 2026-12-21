package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"go.rpc.cafe/porctl/porkbun"
)

func (a *App) newDNSEditCmd() *cobra.Command {
	var (
		formatFlag string
		file       string
		yes        bool
		dryRun     bool
	)
	c := &cobra.Command{
		Use:   "edit <domain>",
		Short: "Edit a domain's DNS records as a zone file in $EDITOR",
		Long: "Open a domain's DNS records in $EDITOR (a BIND-style zone file by default,\n" +
			"or YAML with --format yaml), then diff your changes against the live zone,\n" +
			"show a plan, and apply it.\n\n" +
			"Existing records carry their id (a `; #id` comment in zone format, an `id:`\n" +
			"field in YAML). Add a record to create it, remove one to delete it, change a\n" +
			"line to update it — ids are never churned.\n\n" +
			"Use --file to apply a buffer non-interactively, --dry-run to preview, and\n" +
			"-o json to print the plan as JSON.",
		Args: cobra.ExactArgs(1),
		Example: "  porctl dns edit example.com\n" +
			"  porctl dns edit example.com --format yaml\n" +
			"  porctl dns edit example.com --file zone.txt --yes\n" +
			"  porctl dns edit example.com --file zone.txt --dry-run",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := a.requireCreds(); err != nil {
				return err
			}
			domain := args[0]

			format, err := parseEditFormat(formatFlag)
			if err != nil {
				return err
			}
			// Infer YAML from the file extension if --format wasn't given.
			if file != "" && !cmd.Flags().Changed("format") {
				if strings.HasSuffix(file, ".yaml") || strings.HasSuffix(file, ".yml") {
					format = formatYAML
				}
			}

			client := a.client()
			current, err := client.DNS.List(cmd.Context(), domain)
			if err != nil {
				return err
			}
			initial := format.marshal(current, domain)

			var edited string
			if file != "" {
				b, err := os.ReadFile(file)
				if err != nil {
					return err
				}
				edited = string(b)
			} else {
				if !isInteractive() {
					return errors.New("no interactive terminal for $EDITOR; pass --file to apply a buffer non-interactively")
				}
				edited, err = openInEditor(initial, format.ext())
				if err != nil {
					return err
				}
				if strings.TrimSpace(edited) == strings.TrimSpace(initial) {
					fmt.Fprintln(cmd.ErrOrStderr(), "No changes.")
					return nil
				}
			}

			desired, err := format.parse(edited, domain)
			if err != nil {
				return err
			}
			plan, err := diffRecords(current, desired, domain)
			if err != nil {
				return err
			}
			if len(plan) == 0 {
				fmt.Fprintln(cmd.ErrOrStderr(), "No changes.")
				return nil
			}

			// JSON output prints the plan and does not apply (use table mode to apply).
			if f, _ := parseFormat(a.output); f == formatJSON {
				return renderJSON(cmd.OutOrStdout(), planJSON(plan, domain))
			}

			renderPlan(cmd.OutOrStdout(), domain, plan)
			if dryRun {
				return nil
			}
			if !yes {
				ok, err := confirm(cmd, fmt.Sprintf("Apply %d change(s) to %s?", len(plan), domain))
				if err != nil {
					return err
				}
				if !ok {
					fmt.Fprintln(cmd.ErrOrStderr(), "Aborted.")
					return nil
				}
			}
			return a.applyDNSPlan(cmd, client, domain, plan)
		},
	}
	f := c.Flags()
	f.StringVar(&formatFlag, "format", "zone", "buffer format: zone|yaml")
	f.StringVarP(&file, "file", "f", "", "apply records from a file instead of opening $EDITOR")
	f.BoolVar(&dryRun, "dry-run", false, "show the plan without applying")
	f.BoolVarP(&yes, "yes", "y", false, "skip the confirmation prompt")
	return c
}

// openInEditor writes initial to a temp file, opens it in the user's editor,
// and returns the edited contents.
func openInEditor(initial, ext string) (string, error) {
	tmp, err := os.CreateTemp("", "porctl-*."+ext)
	if err != nil {
		return "", err
	}
	name := tmp.Name()
	defer os.Remove(name)

	if _, err := tmp.WriteString(initial); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}

	editor := firstNonEmpty(os.Getenv("VISUAL"), os.Getenv("EDITOR"), "vi")
	parts := strings.Fields(editor)
	if len(parts) == 0 {
		return "", errors.New("no editor configured (set $EDITOR)")
	}
	ed := exec.Command(parts[0], append(parts[1:], name)...)
	ed.Stdin, ed.Stdout, ed.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := ed.Run(); err != nil {
		return "", fmt.Errorf("editor %q: %w", editor, err)
	}

	out, err := os.ReadFile(name)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// changeView returns the display fields for a planned change.
func changeView(c change, domain string) (name, typ, content, id string) {
	if c.action == actionDelete {
		r := c.current
		return displayName(toSubdomain(r.Name, domain)), strings.ToUpper(r.Type), r.Content, r.ID
	}
	d := c.desired
	content = d.Content
	if d.Prio != nil && (strings.EqualFold(d.Type, "MX") || strings.EqualFold(d.Type, "SRV")) {
		content = fmt.Sprintf("%d %s", *d.Prio, content)
	}
	return displayName(d.Name), strings.ToUpper(d.Type), content, d.ID
}

func renderPlan(w io.Writer, domain string, changes []change) {
	var buf bytes.Buffer
	tw := tabwriter.NewWriter(&buf, 0, 4, 2, ' ', 0)
	var nc, nu, nd int
	for _, c := range changes {
		name, typ, content, id := changeView(c, domain)
		var sym, verb string
		switch c.action {
		case actionCreate:
			sym, verb, nc = "+", "create", nc+1
		case actionUpdate:
			sym, verb, nu = "~", "update", nu+1
		case actionDelete:
			sym, verb, nd = "-", "delete", nd+1
		}
		idtxt := ""
		if id != "" {
			idtxt = "#" + id
		}
		fmt.Fprintf(tw, "%s %s\t%s\t%s\t%s\t%s\n", sym, verb, name, typ, content, idtxt)
	}
	tw.Flush()
	for _, line := range strings.SplitAfter(buf.String(), "\n") {
		io.WriteString(w, colorizeActionLine(line))
	}
	fmt.Fprintf(w, "\nPlan: %d to add, %d to change, %d to destroy.\n", nc, nu, nd)
}

// colorizeActionLine tints the leading +/~/- of a plan or apply line. Color is
// applied after alignment, so it never disturbs column widths.
func colorizeActionLine(line string) string {
	if !colorOn || line == "" {
		return line
	}
	switch line[0] {
	case '+':
		return styleCreate.Render("+") + line[1:]
	case '~':
		return styleUpdate.Render("~") + line[1:]
	case '-':
		return styleDelete.Render("-") + line[1:]
	}
	return line
}

type planEntry struct {
	Action  string `json:"action"`
	ID      string `json:"id,omitempty"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Content string `json:"content"`
}

func planJSON(changes []change, domain string) []planEntry {
	out := make([]planEntry, 0, len(changes))
	for _, c := range changes {
		name, typ, content, id := changeView(c, domain)
		out = append(out, planEntry{
			Action:  string(c.action),
			ID:      id,
			Name:    name,
			Type:    typ,
			Content: content,
		})
	}
	return out
}

// applyDNSPlan executes the plan: creates, then updates, then deletes.
func (a *App) applyDNSPlan(cmd *cobra.Command, client *porkbun.Client, domain string, changes []change) error {
	out := cmd.OutOrStdout()
	ctx := cmd.Context()

	for _, c := range changes {
		if c.action != actionCreate {
			continue
		}
		id, warnings, err := client.DNS.Create(ctx, domain, c.desired.toInput(nil))
		if err != nil {
			return fmt.Errorf("creating %s %s: %w", c.desired.Type, displayName(c.desired.Name), err)
		}
		warnWarnings(cmd, warnings)
		name, typ, content, _ := changeView(c, domain)
		io.WriteString(out, colorizeActionLine(fmt.Sprintf("+ created %s %s %s (#%s)\n", name, typ, content, id)))
	}
	for _, c := range changes {
		if c.action != actionUpdate {
			continue
		}
		warnings, err := client.DNS.Edit(ctx, domain, c.current.ID, c.desired.toInput(c.current))
		if err != nil {
			return fmt.Errorf("updating #%s: %w", c.current.ID, err)
		}
		warnWarnings(cmd, warnings)
		name, typ, content, _ := changeView(c, domain)
		io.WriteString(out, colorizeActionLine(fmt.Sprintf("~ updated %s %s %s (#%s)\n", name, typ, content, c.current.ID)))
	}
	for _, c := range changes {
		if c.action != actionDelete {
			continue
		}
		warnings, err := client.DNS.Delete(ctx, domain, c.current.ID)
		if err != nil {
			return fmt.Errorf("deleting #%s: %w", c.current.ID, err)
		}
		warnWarnings(cmd, warnings)
		name, typ, content, _ := changeView(c, domain)
		io.WriteString(out, colorizeActionLine(fmt.Sprintf("- deleted %s %s %s (#%s)\n", name, typ, content, c.current.ID)))
	}

	fmt.Fprintf(out, "\nApplied %d change(s) to %s.\n", len(changes), domain)
	return nil
}
