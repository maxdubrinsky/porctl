package cli

import (
	"strings"
	"testing"
)

func TestDomainAndAftermarketCommandsWired(t *testing.T) {
	root := NewRootCommand("test")
	for _, name := range []string{
		"check-bulk",
		"contacts",
		"update-contacts",
		"requirements",
		"transfer-setup",
		"prepare-transfer",
		"start-transfer",
		"cancel-transfer",
		"update-transfer-auth-code",
	} {
		cmd, _, err := root.Find([]string{"domain", name})
		if err != nil || cmd == nil || cmd.Name() != name {
			t.Errorf("domain %s not wired: cmd=%v err=%v", name, cmd, err)
		}
	}
	cmd, _, err := root.Find([]string{"aftermarket", "search"})
	if err != nil || cmd == nil || cmd.Name() != "search" {
		t.Errorf("aftermarket search not wired: cmd=%v err=%v", cmd, err)
	}
	for _, key := range []string{
		"domain prepare-transfer",
		"domain start-transfer",
		"domain cancel-transfer",
		"domain update-transfer-auth-code",
		"domain update-contacts",
	} {
		if !mutatingCommands[key] {
			t.Errorf("%q not registered as mutating", key)
		}
	}
	for _, key := range []string{
		"domain check-bulk",
		"domain contacts",
		"domain requirements",
		"domain transfer-setup",
		"aftermarket search",
	} {
		if mutatingCommands[key] {
			t.Errorf("%q should not be registered as mutating", key)
		}
	}
}

func TestDomainMutatingCommandsBlockedInReadOnlyMode(t *testing.T) {
	for _, args := range [][]string{
		{"--read-only", "domain", "prepare-transfer", "example.com"},
		{"--read-only", "domain", "start-transfer", "example.com"},
		{"--read-only", "domain", "cancel-transfer", "example.com"},
		{"--read-only", "domain", "update-contacts", "example.com"},
		{"--read-only", "domain", "update-transfer-auth-code", "example.com"},
	} {
		root := NewRootCommand("test")
		root.SetArgs(args)
		err := root.Execute()
		if err == nil || !strings.Contains(err.Error(), "read-only mode is active") {
			t.Errorf("args %v: err = %v, want read-only refusal", args, err)
		}
	}
}
