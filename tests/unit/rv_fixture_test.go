package unit

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/evidence"
	"github.com/huyle-gradion/turbo-12f/internal/model"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/tdd"
)

func (a *actEnv) rvEdit(edit func(run model.Run)) {
	a.t.Helper()
	run := a.record()
	edit(run)
	a.save(run, "probed", map[string]any{})
}

func (a *actEnv) rvReviewCall(verdict string, findings []any) res {
	return a.call("reviewer-bugs", "review", map[string]any{"verdict": verdict, "findings": findings,
		"verification": "re-ran the unit gate"}, nil)
}

func (a *actEnv) rvRoleReview(role, verdict string) res {
	return a.t12(a.base("review", "--role", role, "--session", "sess-"+role, "--verdict", verdict,
		"--report", a.actFile("reviewed the candidate\n", ".md"))...)
}

func (a *actEnv) rvReviews() []map[string]any {
	var out []map[string]any
	for _, r := range model.List(a.record()["reviews"]) {
		out = append(out, model.Obj(r))
	}
	return out
}

func (a *actEnv) rvRunQC() {
	a.t.Helper()
	a.qcUntilReview()
	if a.phase() != "qc" || a.qcStep() != "review" {
		a.t.Fatalf("QC did not reach review: phase %s, step %s", a.phase(), a.qcStep())
	}
}

var rvUXReviewer = actSetup{profile: map[string]any{
	"roles":            map[string]any{"ux-copy": map[string]any{"kind": "review"}},
	"required_reviews": []any{"reviewer-bugs", "ux-copy"}}}

const (
	rvFinding = "greet('') returns 'Hello, !' instead of falling back to the default name"
	rvApp3    = actApp2 + "# an empty name falls back to the default: name or 'world'\n"
	rvEmpty   = "import unittest\nfrom app import greet\n\n\nclass TestGreetEmpty(unittest.TestCase):\n" +
		"    def test_empty(self):\n        self.assertEqual(greet(\"\"), \"Hello, world!\")\n"
)

var rvFindings = []any{map[string]any{"id": "F1", "class": "Contract", "severity": "Major", "where": "app.py:2",
	"finding": rvFinding, "owner": "green"}}

var rvEmptyLine = regexp.MustCompile(`self\.assertEqual\(greet\(""\), "Hello, world!"\)`)

func rvTests(files map[string]string, tier string, argv []string) tdd.Outcome {
	if out := pyTests(files, tier, argv); out.ExitCode != 0 {
		return out
	}
	if strings.Contains(files["app.py"], "name or 'world'") {
		return passing()
	}
	for path, text := range files {
		for number, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(path, "tests/") && rvEmptyLine.MatchString(line) {
				return failing(fmt.Sprintf("FAIL: test_empty (%s)\nTraceback (most recent call last):\n  File \"%s\", line %d, in test_empty\n"+
					"    %s\nAssertionError: 'Hello, !' != 'Hello, world!'\n\n"+
					"----------------------------------------------------------------------\nFAILED (failures=1)\n",
					path, path, number+1, strings.TrimSpace(line)))
			}
		}
	}
	return passing()
}

func rvReadEvidence(t *testing.T, h record.Home, ref any) string {
	t.Helper()
	data, err := evidence.Read(h, actTaskID, model.Obj(ref))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
