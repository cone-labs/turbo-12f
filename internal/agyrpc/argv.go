package agyrpc

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"

	"github.com/cone-labs/turbo-12f/internal/docs"
)

type Options struct {
	Model      string
	Thinking   string
	SchemaPath string
	Settings   string
	LogFile    string
}

// Settings is a session's `--settings` JSON. agy runs a shell command only through an allow rule `command` for the
// cage's program, and `--settings` replaces only the lists it names, so allow, denyWrite and toolPermission are all set.
func Settings(exec []string, denyWrite []string) string {
	allow := []string{}
	if len(exec) > 0 {
		allow = append(allow, "command(regex:^"+regexp.QuoteMeta(shellSingleQuote(exec[0]))+` [\s\S]*)`)
	}
	deny := []string{}
	for _, p := range denyWrite {
		deny = append(deny, "write_file("+p+")")
	}
	b, _ := json.Marshal(map[string]any{
		"toolPermission": "request-review",
		"permissions":    map[string]any{"allow": allow, "deny": deny, "ask": []string{}},
	})
	return string(b)
}

const DocsTimeoutSeconds = 20

const DocsEnv = "T12_DOCS"

func WithDocs(socket, settings string, env map[string]string) (string, error) {
	if socket == "" {
		return settings, nil
	}
	var s map[string]any
	if err := json.Unmarshal([]byte(settings), &s); err != nil {
		return "", fmt.Errorf("agy settings: %w", err)
	}
	perms, _ := s["permissions"].(map[string]any)
	if perms == nil {
		return "", fmt.Errorf("agy settings have no permissions")
	}
	allow, _ := perms["allow"].([]any)
	perms["allow"] = append(allow, "mcp("+docs.Server+"/*)")
	b, err := json.Marshal(s)
	if err != nil {
		return "", err
	}
	env[DocsEnv] = docs.Server
	return string(b), nil
}

func Effort(thinking string) string {
	switch thinking {
	case "off", "minimal", "low":
		return "low"
	case "medium", "high", "xhigh", "max":
		return thinking
	default:
		return ""
	}
}

// `-p=` is passed with explicit `=` so Go's flag parser does not consume a following `--flag`.
func Argv(cmd []string, opts Options) []string {
	settings := opts.Settings
	if settings == "" {
		settings = Settings(nil, nil)
	}
	argv := append(slices.Clone(cmd),
		"--input-format", "stream-json",
		"--output-format", "stream-json",
		"--json-schema", opts.SchemaPath,
		"--mode", "accept-edits",
		"--settings", settings,
		"--disable-slash-commands",
		"-p=",
	)
	if opts.Model != "" {
		argv = append(argv, "--model", opts.Model)
	}
	if effort := Effort(opts.Thinking); effort != "" {
		argv = append(argv, "--effort", effort)
	}
	if opts.LogFile != "" {
		argv = append(argv, "--log-file", opts.LogFile)
	}
	return argv
}
