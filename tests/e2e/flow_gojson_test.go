package e2e

import (
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/model"
	"github.com/huyle-gradion/turbo-12f/tests/support/toyrepo"
)

const tableTest = `package toy

import "testing"

func TestAddTable(t *testing.T) {
	cases := []struct {
		name       string
		a, b, want int
	}{
		{"add zero", 5, 0, 5},
		{"zero", 0, 0, 0},
		{"positive", 2, 3, 5},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Add(c.a, c.b); got != c.want {
				t.Errorf("Add(%d, %d) = %d, want %d", c.a, c.b, got, c.want)
			}
		})
	}
}
`

func redArgsFor(t *testing.T, source, name string) map[string]any {
	t.Helper()
	return toyrepo.RedArgs("T1", "add_test.go", name, lineOf(t, source, "t.Errorf"))
}

func TestAGoTableTestWithOneFailingCaseIsAcceptedAsRed(t *testing.T) {
	t.Parallel()
	r := flowRepo(t, toyrepo.Options{})
	toRed(t, r)
	r.Write("add_test.go", tableTest)
	res := mustAct(t, r.Call("red", "red_test_ready", redArgsFor(t, tableTest, "TestAddTable")))
	if !strings.Contains(res.Stdout, "red verified for T1") {
		t.Errorf("red said %q", res.Stdout)
	}
	evidence := r.Evidence("tdd-001-red.txt")
	if !strings.Contains(evidence, `"Test":"TestAddTable/positive"`) || strings.Contains(evidence, `"Action":"fail","Package":"toy","Test":"TestAddTable/zero"`) {
		t.Errorf("the run did not fail exactly the positive case:\n%s", evidence)
	}
	if status := model.Obj(r.Status()["tdd"]); status["step"] != "green" {
		t.Errorf("tdd = %v", status)
	}
}

func TestAGoTableTestWithTwoFailingCasesIsRefusedRedCount(t *testing.T) {
	t.Parallel()
	r := flowRepo(t, toyrepo.Options{})
	toRed(t, r)
	two := strings.Replace(tableTest, "\t\t{\"positive\", 2, 3, 5},\n", "\t\t{\"positive\", 2, 3, 5},\n\t\t{\"negative\", -2, -3, -5},\n", 1)
	r.Write("add_test.go", two)
	res := r.Call("red", "red_test_ready", redArgsFor(t, two, "TestAddTable"))
	if res.Code != 1 || !strings.Contains(res.Stderr, "exactly one test must fail; the run reports 2 failing tests (TestAddTable/negative, TestAddTable/positive)") {
		t.Fatalf("exit %d:\n%s", res.Code, res.Out())
	}
	if r.LastError() != "red-count" || r.Attempts("red") != 1 {
		t.Errorf("last_error %q, red attempts %d", r.LastError(), r.Attempts("red"))
	}
}

func TestAPanicInTheCodeUnderTestIsRefusedRedNotRed(t *testing.T) {
	t.Parallel()
	panicking := "package toy\n\n// Add is not written yet.\nfunc Add(a, b int) int {\n\tpanic(\"not implemented\")\n}\n"
	r := flowRepo(t, toyrepo.Options{Extra: map[string]string{"add.go": panicking, "warm_test.go": warmTest}})
	toRed(t, r)
	r.Write("add_test.go", addTest)
	res := r.Call("red", "red_test_ready", toyrepo.RedArgs("T1", "add_test.go", "TestAddSumsTwoNumbers", addTestLine))
	if res.Code != 1 || !strings.Contains(res.Stderr, "refusing red: the output matches not_red_pattern") {
		t.Fatalf("exit %d:\n%s", res.Code, res.Out())
	}
	if r.LastError() != "red-not-red" {
		t.Errorf("last_error %q", r.LastError())
	}
	if text := r.Evidence("tdd-001-red.txt"); !strings.Contains(text, "panic: not implemented") {
		t.Errorf("the observation does not show the panic:\n%s", text)
	}
}

const brokenTest = `package toy

import "testing"

func TestAddSumsTwoNumbers(t *testing.T) {
	if got := Sum(2, 3); got != 5 {
		t.Errorf("Sum(2, 3) = %d, want 5", got)
	}
}
`

func TestATestThatDoesNotCompileIsRefusedRedBuildWhenTheBuildStepCatchesIt(t *testing.T) {
	t.Parallel()
	r := flowRepo(t, toyrepo.Options{})
	toRed(t, r)
	r.Write("add_test.go", brokenTest)
	res := r.Call("red", "red_test_ready", toyrepo.RedArgs("T1", "add_test.go", "TestAddSumsTwoNumbers", 7))
	if res.Code != 1 || !strings.Contains(res.Stderr, "refusing red: test_build_command failed (exit 1), so the tests did not run") {
		t.Fatalf("exit %d:\n%s", res.Code, res.Out())
	}
	if r.LastError() != "red-build" || r.Attempts("red") != 1 {
		t.Errorf("last_error %q, red attempts %d", r.LastError(), r.Attempts("red"))
	}
	if text := r.Evidence("tdd-001-red-build.txt"); !strings.Contains(text, "undefined: Sum") {
		t.Errorf("the build observation lacks the compile error:\n%s", text)
	}
}

func TestATestThatDoesNotCompileIsRefusedRedBuildWhenOnlyTheTestBinaryBuildSeesIt(t *testing.T) {
	t.Parallel()
	build := []any{"sh", "-c", "go test -count=1 -run NONE ./... >/dev/null 2>&1; go build ./..."}
	r := flowRepo(t, toyrepo.Options{Profile: map[string]any{"test_build_command": build}})
	toRed(t, r)
	r.Write("add_test.go", brokenTest)
	res := r.Call("red", "red_test_ready", toyrepo.RedArgs("T1", "add_test.go", "TestAddSumsTwoNumbers", 7))
	if res.Code != 1 || !strings.Contains(res.Stderr, "refusing red: test_build_command failed (exit 1), so the tests did not run") {
		t.Fatalf("exit %d:\n%s", res.Code, res.Out())
	}
	if r.LastError() != "red-build" {
		t.Errorf("last_error %q", r.LastError())
	}
	if text := r.Evidence("tdd-001-red-build.txt"); !strings.Contains(text, "$ go test -c -o") || !strings.Contains(text, "undefined: Sum") {
		t.Errorf("the build observation lacks the test binary build and its compile error:\n%s", text)
	}
}
