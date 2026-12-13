package ccrpc

import (
	"strings"
	"testing"
)

func TestTheGuardHookRunsFromItsOwnDirectoryWithoutLoadingEnvFiles(t *testing.T) {
	got := guardHookCommand("/usr/bin/bun", "/scratch/it's/claude/guard-hook.ts")
	for _, want := range []string{"cd '/scratch/it'\\''s/claude' && ", "'/usr/bin/bun' --no-env-file ./guard-hook.ts", "exit 2"} {
		if !strings.Contains(got, want) {
			t.Errorf("guard hook command %q lacks %q", got, want)
		}
	}
}
