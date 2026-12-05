package omprpc_test

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/approvals"
	"github.com/huyle-gradion/turbo-12f/internal/omprpc"
)

func providersLine(t *testing.T, overlay string) []string {
	t.Helper()
	for line := range strings.SplitSeq(overlay, "\n") {
		if list, ok := strings.CutPrefix(line, "disabledProviders: "); ok {
			list = strings.Trim(list, "[]")
			var out []string
			for id := range strings.SplitSeq(list, ",") {
				out = append(out, strings.Trim(id, `" `))
			}
			return out
		}
	}
	t.Fatalf("no disabledProviders line in:\n%s", overlay)
	return nil
}

func TestTheOverlayAlwaysSwitchesOffEveryProviderThatCanInjectInstructionsRulesMcpOrPlugins(t *testing.T) {
	t.Parallel()
	text, err := omprpc.Overlay(nil)
	if err != nil {
		t.Fatal(err)
	}
	got := providersLine(t, string(text))
	for _, id := range []string{
		"native",
		"agents-md",
		"claude-md",
		"claude",
		"gemini",
		"codex",
		"opencode",
		"github",
		"agents",
		"custom-context",
		"cursor", "windsurf", "cline",
		"mcp-json", "vscode",
		"omp-plugins", "claude-plugins", "agent-plugins",
	} {
		if !slices.Contains(got, id) {
			t.Errorf("the overlay does not disable %q: %q", id, got)
		}
	}
	if len(got) != len(omprpc.DisabledProviders) || !slices.Equal(got, omprpc.DisabledProviders) {
		t.Errorf("disabledProviders = %q, want %q", got, omprpc.DisabledProviders)
	}
	if strings.Contains(string(text), "skills:") {
		t.Errorf("an overlay without skills mentions skills:\n%s", text)
	}
}

func TestTheOverlayLetsTheGuardWaitForACommandApproval(t *testing.T) {
	t.Parallel()
	text, err := omprpc.Overlay(nil)
	if err != nil {
		t.Fatal(err)
	}
	want := "extensionHandlers:\n  toolCallTimeoutMs: " + strconv.FormatInt(approvals.HookTimeout.Milliseconds(), 10) + "\n"
	if !strings.Contains(string(text), want) {
		t.Errorf("overlay:\n%s\nwant it to hold:\n%s(omp blocks a call whose tool_call handler runs past the timeout)", text, want)
	}
}

func TestTheSkillsOverlayIsTheSameFileWithTheProviderListAndTheSkillsBlock(t *testing.T) {
	t.Parallel()
	text, err := omprpc.Overlay(&omprpc.Skills{Dirs: []string{"/c/ponytail@1", "/c/tdd@2"}, Names: []string{"ponytail", "tdd"}})
	if err != nil {
		t.Fatal(err)
	}
	plain, err := omprpc.Overlay(nil)
	if err != nil {
		t.Fatal(err)
	}
	want := string(plain) + "skills:\n" +
		"  customDirectories: [\"/c/ponytail@1\",\"/c/tdd@2\"]\n  includeSkills: [\"ponytail\",\"tdd\"]\n" +
		"  enableAgentsUser: false\n  enableAgentsProject: false\n  enableClaudeUser: false\n" +
		"  enableClaudeProject: false\n  enablePiUser: false\n  enablePiProject: false\n"
	if string(text) != want {
		t.Errorf("overlay:\n%s\nwant:\n%s", text, want)
	}
	if n := strings.Count(string(text), "disabledProviders:"); n != 1 {
		t.Errorf("%d disabledProviders keys in one overlay, want 1 (omp replaces an array a second layer sets)", n)
	}
}

func TestWriteOverlayPutsTheFileWhereTheCallerSays(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "x.omp.yml")
	if err := omprpc.WriteOverlay(path, nil); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := omprpc.Overlay(nil)
	if string(data) != string(want) {
		t.Errorf("file = %q, want %q", data, want)
	}
}
