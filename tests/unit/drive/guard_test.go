package drive_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/cone-labs/turbo-12f/internal/approvals"
	"github.com/cone-labs/turbo-12f/internal/drive"
	"github.com/cone-labs/turbo-12f/internal/record/recordtest"
	"github.com/cone-labs/turbo-12f/tests/support/cagehost"
)

type guardCase struct {
	name, policy, tool string
	input              obj
	isBlocked          bool
}

func TestTheGuardPolicyTheRunnerWritesHasItsEffectInTheRealGuardExtension(t *testing.T) {
	if _, err := exec.LookPath("bun"); err != nil {
		t.Skip("bun is not on PATH")
	}
	if cagehost.Inside() {
		if err := exec.Command("bun", "--version").Run(); err != nil {
			t.Skip("inside a Landlock cage that cannot run bun: " + err.Error())
		}
	}
	dir := t.TempDir()
	cwd, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(t.TempDir(), "cache")
	mount := filepath.Join(cache, "ponytail@"+"1111111111111111111111111111111111111111")
	for _, d := range []string{"src", "tests", ".t12", "docs", filepath.Join(mount, "ponytail")} {
		path := filepath.Join(cwd, d)
		if filepath.IsAbs(d) {
			path = d
		}
		if err := os.MkdirAll(path, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(mount, "ponytail", "SKILL.md"), []byte("# skill"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx := drive.Context{"test_globs": []any{"tests/**", "**/*_test.go"}, "protected_paths": []any{".t12", "ci.yml"},
		"tiers": obj{"unit": obj{"command": []any{"make", "check"}}}}

	home := recordtest.New(t)
	policyFile := func(kind string, mounts []string, toolNames ...string) string {
		guard, err := approvals.GuardFor(home, "", "gh-1", kind, time.Now().Add(approvals.WaitTimeout))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = approvals.EndSession(home, guard) })
		data, err := drive.RolePolicy[kind].GuardJSON(ctx, mounts, guard, toolNames...)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), kind+".json")
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	write := func(path string) obj { return obj{"path": path, "content": "x"} }
	read := func(path string) obj { return obj{"path": path} }
	bash := obj{"command": "ls"}
	mounted := filepath.Join(mount, "ponytail", "SKILL.md")

	var cases []guardCase
	add := func(kind string, mounts []string, tag string, rows ...guardCase) {
		file := policyFile(kind, mounts)
		for _, c := range rows {
			c.name, c.policy = kind+tag+": "+c.name, file
			cases = append(cases, c)
		}
	}
	withAllowed := policyFile("green", nil, "green_ready", "escalate")
	cases = append(cases,
		guardCase{name: "green allowed host tool", policy: withAllowed, tool: "green_ready", input: obj{}, isBlocked: false},
		guardCase{name: "green unlisted unknown tool", policy: withAllowed, tool: "todo", input: obj{}, isBlocked: true},
	)
	add("red", nil, "",
		guardCase{name: "write .t12/x.json", tool: "write", input: write(".t12/x.json"), isBlocked: true},
		guardCase{name: "write .t12/deep/x.json", tool: "write", input: write(".t12/deep/x.json"), isBlocked: true},
		guardCase{name: "write ci.yml/x", tool: "write", input: write("ci.yml/x"), isBlocked: true},
		guardCase{name: "write ci.yml", tool: "write", input: write("ci.yml"), isBlocked: true},
		guardCase{name: "edit .t12/x", tool: "edit", input: obj{"input": "[.t12/x#1A2B]\nPUT 1.=1:\n+x"}, isBlocked: true},
		guardCase{name: "read .t12/x", tool: "read", input: read(".t12/x"), isBlocked: false},
		guardCase{name: "write tests/x_test.go", tool: "write", input: write("tests/x_test.go"), isBlocked: false},
		guardCase{name: "write src/a.go", tool: "write", input: write("src/a.go"), isBlocked: false},
		guardCase{name: "bash", tool: "bash", input: bash, isBlocked: false},
		guardCase{name: "bash go build", tool: "bash", input: obj{"command": "go -C factory build ./..."}, isBlocked: false},
		guardCase{name: "bash go test", tool: "bash", input: obj{"command": "go -C factory test ./tests/unit/..."}, isBlocked: true},
		guardCase{name: "bash time vitest", tool: "bash", input: obj{"command": "cd web && time vitest run"}, isBlocked: true},
		guardCase{name: "write xd://bash go test", tool: "write",
			input: obj{"path": "xd://bash", "content": `{"command":"npm test"}`}, isBlocked: true})
	for _, kind := range []string{"green", "refactor"} {
		add(kind, nil, "",
			guardCase{name: "write tests/x.go", tool: "write", input: write("tests/x.go"), isBlocked: true},
			guardCase{name: "write src/a_test.go", tool: "write", input: write("src/a_test.go"), isBlocked: true},
			guardCase{name: "edit tests/a.go", tool: "edit", input: obj{"input": "[tests/a.go#1A2B]\nPUT 1.=1:\n+x"}, isBlocked: true},
			guardCase{name: "write .t12/x", tool: "write", input: write(".t12/x"), isBlocked: true},
			guardCase{name: "write .t12/deep/x", tool: "write", input: write(".t12/deep/x"), isBlocked: true},
			guardCase{name: "write src/a.go", tool: "write", input: write("src/a.go"), isBlocked: false},
			guardCase{name: "read src/a.go", tool: "read", input: read("src/a.go"), isBlocked: false},
			guardCase{name: "bash", tool: "bash", input: bash, isBlocked: true},
			guardCase{name: "read /etc/hosts", tool: "read", input: read("/etc/hosts"), isBlocked: true},
			guardCase{name: "read ../outside", tool: "read", input: read("../outside"), isBlocked: true},
			guardCase{name: "write ../outside", tool: "write", input: write("../outside"), isBlocked: true},
			guardCase{name: "write /tmp/outside", tool: "write", input: write("/tmp/outside"), isBlocked: true},
			guardCase{name: "read the skill without a mount", tool: "read", input: read(mounted), isBlocked: true})
		add(kind, []string{mount}, " with a skill",
			guardCase{name: "read the mounted skill", tool: "read", input: read(mounted), isBlocked: false},
			guardCase{name: "write into the mount", tool: "write", input: write(mounted), isBlocked: true},
			guardCase{name: "read /etc/hosts", tool: "read", input: read("/etc/hosts"), isBlocked: true},
			guardCase{name: "bash", tool: "bash", input: bash, isBlocked: true})
	}
	add("analyzer", nil, "",
		guardCase{name: "write src/a.go", tool: "write", input: write("src/a.go"), isBlocked: true},
		guardCase{name: "write docs/x.md", tool: "write", input: write("docs/x.md"), isBlocked: true},
		guardCase{name: "bash", tool: "bash", input: bash, isBlocked: true},
		guardCase{name: "read src/a.go", tool: "read", input: read("src/a.go"), isBlocked: false})
	add("review", nil, "",
		guardCase{name: "write src/a.go", tool: "write", input: write("src/a.go"), isBlocked: true},
		guardCase{name: "edit src/a.go", tool: "edit", input: obj{"input": "[src/a.go#1A2B]\nPUT 1.=1:\n+x"}, isBlocked: true},
		guardCase{name: "bash", tool: "bash", input: bash, isBlocked: false},
		guardCase{name: "bash go build", tool: "bash", input: obj{"command": "go -C factory build ./..."}, isBlocked: false},
		guardCase{name: "bash go vet", tool: "bash", input: obj{"command": "go -C factory vet ./..."}, isBlocked: false},
		guardCase{name: "bash go test", tool: "bash", input: obj{"command": "go -C factory test ./tests/unit/..."}, isBlocked: true},
		guardCase{name: "bash time vitest", tool: "bash", input: obj{"command": "cd web && time vitest run"}, isBlocked: true},
		guardCase{name: "bash tier command", tool: "bash", input: obj{"command": "make check -j4"}, isBlocked: true},
		guardCase{name: "write xd://bash go test", tool: "write",
			input: obj{"path": "xd://bash", "content": `{"command":"npm test"}`}, isBlocked: true},
		guardCase{name: "read src/a.go", tool: "read", input: read("src/a.go"), isBlocked: false})

	type wire struct {
		Name   string `json:"name"`
		Policy string `json:"policy"`
		Tool   string `json:"tool"`
		Input  obj    `json:"input"`
	}
	request := struct {
		Cwd   string `json:"cwd"`
		Cases []wire `json:"cases"`
	}{Cwd: cwd}
	for _, c := range cases {
		request.Cases = append(request.Cases, wire{c.name, c.policy, c.tool, c.input})
	}
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	timeout, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(timeout, "bun", "testdata/decide.ts")
	cmd.Stdin = bytes.NewReader(body)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("bun: %v\n%s", err, stderr.String())
	}
	var decisions []struct {
		Name   string `json:"name"`
		Block  bool   `json:"block"`
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &decisions); err != nil {
		t.Fatalf("bun printed %q: %v", stdout.String(), err)
	}
	if len(decisions) != len(cases) {
		t.Fatalf("%d decisions for %d cases", len(decisions), len(cases))
	}
	for i, d := range decisions {
		if d.Name != cases[i].name {
			t.Fatalf("decision %d is for %q, want %q", i, d.Name, cases[i].name)
		}
		if d.Block != cases[i].isBlocked {
			t.Errorf("%s: blocked = %v (%s), want %v", d.Name, d.Block, d.Reason, cases[i].isBlocked)
		}
	}
}
