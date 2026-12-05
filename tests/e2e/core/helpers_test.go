package core

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/model"
	"github.com/huyle-gradion/turbo-12f/internal/record/recordtest"
	"github.com/huyle-gradion/turbo-12f/tests/support/toyrepo"
)

func goRoot(t testing.TB) string {
	t.Helper()
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatalf("go env GOROOT: %v", err)
	}
	return strings.TrimSpace(string(out))
}

type scenario struct {
	options  toyrepo.Options
	item     string
	testFile string
	testName string
	testText string
	testLine int
	fixFile  string
	fixText  string
}

const warmTest = "package toy\n\nimport (\n\t\"os\"\n\t\"path/filepath\"\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestWarm(t *testing.T) {\n\t_, _ = os.Stat(filepath.Join(\"a\", \"b\"))\n\t_ = time.Second\n}\n"

var goAdd = scenario{
	options:  toyrepo.Options{Extra: map[string]string{"warm_test.go": warmTest}},
	item:     "Add sums two numbers",
	testFile: "add_test.go",
	testName: "TestAddSumsTwoNumbers",
	testText: "package toy\n\nimport \"testing\"\n\nfunc TestAddSumsTwoNumbers(t *testing.T) {\n\tgot := Add(2, 3)\n\tif got != 5 {\n\t\tt.Errorf(\"Add(2, 3) = %d, want 5\", got)\n\t}\n}\n",
	testLine: 8,
	fixFile:  "add.go",
	fixText:  "package toy\n\n// Add returns the sum of a and b.\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
}

var shGreet = scenario{
	options: toyrepo.Options{
		Files:   map[string]string{"app.sh": "greet() { echo v1; }\n"},
		Tiers:   map[string]any{"unit": toyrepo.Tier([]string{"tests/unit/**"}, "sh", "-c", `for f in tests/unit/*.sh; do [ -e "$f" ] || continue; sh "$f" || exit 1; done`)},
		Profile: map[string]any{"assertion_pattern": "FAIL"},
	},
	item:     "greet says v2",
	testFile: "tests/unit/t.sh",
	testName: "t.sh",
	testText: ". ./app.sh\n[ \"$(greet)\" = v2 ] && exit 0\necho \"FAIL t.sh:3: greet is not v2\" >&2\nexit 1\n",
	testLine: 3,
	fixFile:  "app.sh",
	fixText:  "greet() { echo v2; }\n",
}

func newRepo(t *testing.T, sc scenario, task map[string]any, env ...string) *toyrepo.Repo {
	t.Helper()
	return newRepoWith(t, t12Bin, sc, task, env...)
}

func newRepoWith(t *testing.T, bin string, sc scenario, task map[string]any, env ...string) *toyrepo.Repo {
	t.Helper()
	o := sc.options
	if o.Home.DB == nil {
		o.Home = recordtest.New(t)
	}
	environ := append(append(os.Environ(), recordtest.Env(o.Home)...), "T12_TIMED_LOCK="+filepath.Join(t.TempDir(), "timed.lock"), "T12_TOOLCHAIN_DIRS="+goRoot(t))
	environ = append(environ, env...)
	run := func(args ...string) (int, string, string) {
		cmd := exec.Command(bin, args...)
		cmd.Env = environ
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		code := 0
		if err := cmd.Run(); err != nil {
			exit, ok := err.(*exec.ExitError)
			if !ok {
				t.Fatalf("t12 %v: %v", args, err)
			}
			code = exit.ExitCode()
		}
		return code, stdout.String(), stderr.String()
	}
	o.Task = task
	return toyrepo.New(t, run, o)
}

func toVerified(r *toyrepo.Repo, sc scenario) error {
	step := func(name string, res toyrepo.Result) error {
		if res.Code != 0 {
			return fmt.Errorf("%s: %s exited %d:\n%s", r.ID, name, res.Code, res.Out())
		}
		return nil
	}
	flags := r.Flags()
	if err := step("analyzer", r.Analyze(toyrepo.Item(sc.item, "unit", 0, 1))); err != nil {
		return err
	}
	r.Write(sc.testFile, sc.testText)
	if err := step("red", r.Call("red", "red_test_ready", toyrepo.RedArgs("T1", sc.testFile, sc.testName, sc.testLine))); err != nil {
		return err
	}
	green := r.Diff(map[string]*string{sc.fixFile: &sc.fixText})
	if err := step("green", r.CallPatch("green", "green_ready", map[string]any{"summary": "make the test pass"}, green)); err != nil {
		return err
	}
	if err := step("refactor", r.CallPatch("refactor", "refactor_done", map[string]any{"summary": "nothing to tidy", "changed": false}, "")); err != nil {
		return err
	}
	if err := step("no_cheat_left", r.Call("red", "no_cheat_left", map[string]any{"reason": "the list is covered"})); err != nil {
		return err
	}
	if err := step("tdd-step", r.T12(append([]string{"tdd-step"}, flags...)...)); err != nil {
		return err
	}
	for i := 0; r.Run()["phase"] == "qc" && model.QCStepOf(r.Run()) != "review"; i++ {
		if i == 10 {
			return fmt.Errorf("%s: QC did not reach its review step", r.ID)
		}
		if model.QCStepOf(r.Run()) == "verifier" {
			if err := step("verifier", r.Verify("pass")); err != nil {
				return err
			}
			continue
		}
		if err := step("qc", r.T12(append([]string{"qc"}, flags...)...)); err != nil {
			return err
		}
	}
	report := filepath.Join(filepath.Dir(r.TaskFile), "review-"+r.ID+".md")
	if err := os.WriteFile(report, []byte("reviewed the candidate\n"), 0o600); err != nil {
		return err
	}
	for _, role := range []string{"reviewer-bugs", "reviewer-quality"} {
		if err := step(role, r.T12(append([]string{"review"}, append(flags, "--role", role, "--session", role+"-session", "--verdict", "approve", "--report", report)...)...)); err != nil {
			return err
		}
	}
	for _, name := range []string{"check", "manifest"} {
		if err := step(name, r.T12(append([]string{name}, flags...)...)); err != nil {
			return err
		}
	}
	if phase := model.Str(r.Run()["phase"]); phase != "local-verified" {
		return fmt.Errorf("%s: the run ended in phase %s", r.ID, phase)
	}
	return nil
}

func leftNoRun(t *testing.T, r *toyrepo.Repo, msg string) {
	t.Helper()
	if _, err := model.ReadRun(r.H, r.ID); err == nil {
		t.Error(msg)
	}
}
