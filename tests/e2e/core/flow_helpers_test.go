package core

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/cli"
	"github.com/huyle-gradion/turbo-12f/internal/gitio"
	"github.com/huyle-gradion/turbo-12f/internal/record/recordtest"
	"github.com/huyle-gradion/turbo-12f/internal/runner"
	"github.com/huyle-gradion/turbo-12f/internal/sandbox"
	"github.com/huyle-gradion/turbo-12f/tests/support/toyrepo"
)

const appV1 = "greet() { echo v1; }\n"

const greetTest = ". ./app.sh\n[ \"$(greet)\" = v2 ] && exit 0\necho \"FAIL t.sh:3: greet is not v2\" >&2\nexit 1\n"

const greetTestFile = "tests/unit/t.sh"

const unitCommand = `for f in tests/unit/*.sh; do [ -e "$f" ] || continue; sh "$f" || exit 1; done`

func flowRepo(t *testing.T, o toyrepo.Options) *toyrepo.Repo {
	t.Helper()
	if o.Home.DB == nil {
		o.Home = recordtest.New(t)
	}
	deps := cli.Deps{DB: o.Home.DB, Git: gitio.Exec, Host: sandbox.OSHost,
		Tiers: runner.Tiers{Lock: runner.TimedLock{Path: filepath.Join(t.TempDir(), "timed.lock")}},
		Run:   runner.Run, Trees: cli.TreeOf}
	run := func(args ...string) (int, string, string) {
		var stdout, stderr bytes.Buffer
		code := cli.Main(args, &stdout, &stderr, deps)
		return code, stdout.String(), stderr.String()
	}
	if o.Files == nil {
		o.Files = map[string]string{"app.sh": appV1}
	}
	if o.Tiers == nil {
		o.Tiers = map[string]any{"unit": toyrepo.Tier([]string{"tests/unit/**"}, "sh", "-c", unitCommand)}
	}
	if o.Profile == nil {
		o.Profile = map[string]any{}
	}
	if _, ok := o.Profile["assertion_pattern"]; !ok {
		o.Profile["assertion_pattern"] = "FAIL"
	}
	return toyrepo.New(t, run, o)
}

func toRed(t *testing.T, r *toyrepo.Repo) {
	t.Helper()
	if res := r.Prepare(); res.Code != 0 {
		t.Fatalf("prepare exited %d:\n%s", res.Code, res.Out())
	}
	if res := r.Analyze(toyrepo.Item("greet says v2", "unit", 0, 1)); res.Code != 0 {
		t.Fatalf("analyzer refused:\n%s", res.Out())
	}
}

func redOK(t *testing.T, r *toyrepo.Repo) {
	t.Helper()
	r.Write(greetTestFile, greetTest)
	if res := r.Call("red", "red_test_ready", toyrepo.RedArgs("T1", greetTestFile, "t.sh", 3)); res.Code != 0 {
		t.Fatalf("red exited %d:\n%s", res.Code, res.Out())
	}
}

func contextOf(t *testing.T, r *toyrepo.Repo, role string) map[string]any {
	t.Helper()
	res := r.T12(append([]string{"context"}, append(r.Flags(), "--role", role, "--phase", "ready")...)...)
	if res.Code != 0 {
		t.Fatalf("context --role %s exited %d:\n%s", role, res.Code, res.Out())
	}
	_, text, ok := strings.Cut(res.Stdout, "--- context (JSON) ---\n")
	if !ok {
		t.Fatalf("no context JSON in:\n%s", res.Stdout)
	}
	var context map[string]any
	if err := json.Unmarshal([]byte(text), &context); err != nil {
		t.Fatal(err)
	}
	return context
}

func jsonOf(t *testing.T, v any) string {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
