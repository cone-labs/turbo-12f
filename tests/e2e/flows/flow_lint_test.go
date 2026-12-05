package flows

import (
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/model"
	"github.com/huyle-gradion/turbo-12f/tests/support/toyrepo"
)

func TestLintRunsAfterEachStep(t *testing.T) {
	t.Parallel()
	lint := []any{"sh", "-c", "test -f app.sh"}
	r := flowRepo(t, toyrepo.Options{Profile: map[string]any{"lint_command": lint}})
	toRed(t, r)
	redOK(t, r)
	green := r.Diff(map[string]*string{"app.sh": new("greet() { echo v2; }\n")})
	if res := r.CallPatch("green", "green_ready", map[string]any{"summary": "v2"}, green); res.Code != 0 {
		t.Fatalf("green exited %d:\n%s", res.Code, res.Out())
	}
	refactor := r.Diff(map[string]*string{"app.sh": new("# says v2\ngreet() { echo v2; }\n")})
	if res := r.CallPatch("refactor", "refactor_done", map[string]any{"summary": "comment", "changed": true}, refactor); res.Code != 0 {
		t.Fatalf("refactor exited %d:\n%s", res.Code, res.Out())
	}
	finish(t, r)

	loop := r.TDD()
	entry := model.Obj(model.List(loop["history"])[0])
	if entry["green_lint"] == nil || entry["refactor_lint"] == nil || model.Obj(loop["final"])["lint"] == nil {
		t.Errorf("lint refs: green %v, refactor %v, final %v", entry["green_lint"], entry["refactor_lint"], model.Obj(loop["final"])["lint"])
	}
	for name, step := range map[string]string{"tdd-003-green-lint.txt": "green", "tdd-005-refactor-lint.txt": "refactor", "tdd-007-final-lint.txt": "final"} {
		if text := r.Evidence(name); !strings.Contains(text, "$ sh -c test -f app.sh") || !strings.Contains(text, "exit=0") {
			t.Errorf("%s (%s lint evidence):\n%s", name, step, text)
		}
	}
	r.Must(append([]string{"verify"}, r.Flags()...)...)
}

func TestAFailingLintRefusesTheGreenWithTheLintsOwnOutput(t *testing.T) {
	t.Parallel()
	lint := []any{"sh", "-c", `if grep -q BAD app.sh; then echo "app.sh: BAD word" >&2; exit 1; fi`}
	r := flowRepo(t, toyrepo.Options{Profile: map[string]any{"lint_command": lint}})
	toRed(t, r)
	redOK(t, r)
	patch := r.Diff(map[string]*string{"app.sh": new("greet() { echo v2; } # BAD\n")})
	res := r.CallPatch("green", "green_ready", map[string]any{"summary": "v2"}, patch)
	if res.Code != 1 || !strings.Contains(res.Stderr, "lint failed on the green commit") {
		t.Fatalf("exit %d:\n%s", res.Code, res.Out())
	}
	last := model.Obj(r.TDD()["last_error"])
	if last["check"] != "lint" || !strings.Contains(strings.Join(model.StringList(last["tail"]), "\n"), "app.sh: BAD word") {
		t.Errorf("last_error = %v", last)
	}
	if head := r.WT("rev-parse", "HEAD"); head != r.TDD()["red_commit"] {
		t.Errorf("the refused green moved the branch: %s", head)
	}
}
