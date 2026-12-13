package omprpc

import (
	"os"
	"strconv"
	"strings"

	"github.com/cone-labs/turbo-12f/internal/approvals"
	"github.com/cone-labs/turbo-12f/internal/store"
)

// DisabledProviders are the omp discovery providers a worker session switches off: every one that reads
// instructions, rules, MCP servers, plugins, hooks, tools or commands from the repo or the user's files.
var DisabledProviders = []string{
	"native", "omp-plugins", "claude", "agent-plugins", "codex", "agents", "claude-plugins", "gemini",
	"opencode", "cursor", "windsurf", "cline", "github", "vscode", "agents-md", "claude-md",
	"custom-context", "mcp-json",
}

var skillProviders = []string{"enableAgentsUser", "enableAgentsProject", "enableClaudeUser",
	"enableClaudeProject", "enablePiUser", "enablePiProject"}

type Skills struct {
	Dirs, Names []string
}

// Overlay is the one omp `--config` overlay of a session: omp replaces an array a higher layer sets, so there is exactly one file.
func Overlay(skills *Skills) ([]byte, error) {
	providers, err := store.Canonical(DisabledProviders)
	if err != nil {
		return nil, err
	}
	lines := []string{"disabledProviders: " + string(providers), "extensionHandlers:",
		"  toolCallTimeoutMs: " + strconv.FormatInt(approvals.HookTimeout.Milliseconds(), 10)}
	if skills != nil {
		dirs, err := store.Canonical(skills.Dirs)
		if err != nil {
			return nil, err
		}
		names, err := store.Canonical(skills.Names)
		if err != nil {
			return nil, err
		}
		lines = append(lines, "skills:", "  customDirectories: "+string(dirs), "  includeSkills: "+string(names))
		for _, key := range skillProviders {
			lines = append(lines, "  "+key+": false")
		}
	}
	return []byte(strings.Join(lines, "\n") + "\n"), nil
}

func WriteOverlay(path string, skills *Skills) error {
	text, err := Overlay(skills)
	if err != nil {
		return err
	}
	return os.WriteFile(path, text, 0o600)
}
