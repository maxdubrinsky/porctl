package cli

import "testing"

func TestCloudflareCommandSurface(t *testing.T) {
	app := &App{}
	cmd := app.newCloudflareCmd()

	wantCommands := []string{
		"connect",
		"disconnect",
		"get-connection",
		"inventory",
		"preview",
		"retry",
		"rollback",
		"get",
		"get-queue",
		"get-records",
		"get-zone",
		"get-zone-settings",
		"set-zone-settings",
		"set-proxy",
		"create-record",
		"edit-record",
		"delete-record",
	}
	have := map[string]bool{}
	for _, c := range cmd.Commands() {
		have[c.Name()] = true
	}
	for _, name := range wantCommands {
		if !have[name] {
			t.Errorf("missing cloudflare subcommand %q", name)
		}
	}

	wantMutating := []string{
		"cloudflare connect",
		"cloudflare disconnect",
		"cloudflare retry",
		"cloudflare rollback",
		"cloudflare set-zone-settings",
		"cloudflare set-proxy",
		"cloudflare create-record",
		"cloudflare edit-record",
		"cloudflare delete-record",
	}
	for _, key := range wantMutating {
		if !mutatingCommands[key] {
			t.Errorf("mutating command %q not registered", key)
		}
	}
}
