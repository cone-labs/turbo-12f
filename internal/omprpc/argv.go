package omprpc

import (
	"slices"
	"strings"
)

func Argv(cmd []string, o Options) []string {
	argv := append(slices.Clone(cmd), "--mode", "rpc", "--no-ui")
	if !o.SkillsEnabled {
		argv = append(argv, "--no-skills")
	}
	argv = append(argv, "--no-rules", "--no-extensions")
	if len(o.Tools) > 0 {
		argv = append(argv, "--tools", strings.Join(o.Tools, ","))
	} else {
		argv = append(argv, "--no-tools")
	}
	for _, flag := range []struct{ name, value string }{
		{"--profile", o.Profile}, {"--model", o.Model}, {"--thinking", o.Thinking},
		{"--system-prompt", o.SystemPrompt}, {"--session-dir", o.SessionDir},
		{"--max-time", o.MaxTime}, {"--config", o.Overlay},
	} {
		if flag.value != "" {
			argv = append(argv, flag.name, flag.value)
		}
	}
	for _, path := range o.Extensions {
		argv = append(argv, "-e", path)
	}
	return argv
}
