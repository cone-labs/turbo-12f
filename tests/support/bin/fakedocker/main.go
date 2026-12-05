package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/huyle-gradion/turbo-12f/internal/runner"
)

func main() { os.Exit(run(os.Args[1:])) }

func run(argv []string) int {
	if path := os.Getenv("FAKE_DOCKER_LOG"); path != "" {
		line, _ := json.Marshal(argv)
		if f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
			fmt.Fprintf(f, "%s\n", line)
			f.Close()
		}
	}
	switch {
	case len(argv) >= 1 && argv[0] == "info":
		if os.Getenv("FAKE_DOCKER_INFO_OK") == "0" {
			return 1
		}
		return 0
	case len(argv) >= 2 && argv[0] == "image" && argv[1] == "inspect":
		if len(argv) > 2 && argv[2] == os.Getenv("FAKE_DOCKER_IMAGE_MISSING") {
			return 1
		}
		return 0
	case len(argv) >= 1 && argv[0] == "run":
		return runCommand(argv[1:])
	case len(argv) >= 1 && argv[0] == "rm":
		return 0
	}
	fmt.Fprintf(os.Stderr, "fake-docker: unsupported invocation: %s\n", strings.Join(argv, " "))
	return 1
}

func runCommand(tokens []string) int {
	var worktree string
	var writable, readOnly []string
	env := map[string]string{}
	stdin := false
	for i := 0; i < len(tokens); i++ {
		switch token := tokens[i]; {
		case token == "--rm":
		case token == "-i":
			stdin = true
		case token == "--network" || token == "--user" || token == "--name" || token == "--cap-drop" || token == "--security-opt" || token == "--pids-limit":
			i++
		case token == "-w" && i+1 < len(tokens):
			i++
			worktree = tokens[i]
		case token == "-v" && i+1 < len(tokens):
			i++
			parts := strings.Split(tokens[i], ":")
			if len(parts) == 3 && parts[2] == "ro" {
				readOnly = append(readOnly, parts[0])
			} else {
				writable = append(writable, parts[0])
			}
		case token == "-e" && i+1 < len(tokens):
			i++
			key, value, _ := strings.Cut(tokens[i], "=")
			env[key] = value
		default:
			command := tokens[i+1:]
			if worktree == "" || len(command) == 0 {
				fmt.Fprintln(os.Stderr, "fake-docker: could not parse docker run argv")
				return 125
			}
			return confined(worktree, writable, readOnly, env, command, stdin)
		}
	}
	fmt.Fprintln(os.Stderr, "fake-docker: could not parse docker run argv")
	return 125
}

func confined(worktree string, writable, readOnly []string, env map[string]string, command []string, stdin bool) int {
	spec := runner.Spec{Argv: command, Dir: worktree, Env: env, OnlyEnv: []string{"PATH"},
		Sandbox: &runner.Sandbox{Adapter: "landlock", Worktree: worktree, VerifyHome: worktree, ReadOnly: readOnly}}
	if len(writable) > 1 {
		spec.Sandbox.VerifyHome = writable[1]
	}
	if len(writable) > 2 {
		spec.Sandbox.TempDir = writable[2]
	}
	if stdin {
		data, _ := io.ReadAll(os.Stdin)
		spec.Stdin = string(data)
	}
	obs, err := runner.Run(spec)
	if err != nil {
		fmt.Fprintf(os.Stderr, "fake-docker: cannot launch %s: %v\n", strings.Join(command, " "), err)
		return 125
	}
	fmt.Fprint(os.Stdout, obs.Stdout)
	fmt.Fprint(os.Stderr, obs.Stderr)
	if obs.ExitCode < 0 {
		return 128 - obs.ExitCode
	}
	return obs.ExitCode
}
