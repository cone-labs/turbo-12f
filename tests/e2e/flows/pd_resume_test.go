package flows

import (
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/model"
	"github.com/huyle-gradion/turbo-12f/tests/support/toyrepo"
)

func TestPdResumeRefusesWhatARealGitCommitChangedWhilePaused(t *testing.T) {
	t.Parallel()
	r := flowRepo(t, toyrepo.Options{})
	toRed(t, r)
	redOK(t, r)
	red := r.WT("rev-parse", "HEAD")
	flags := r.Flags()
	r.Must(append([]string{"pause", "--reason", "lunch"}, flags...)...)

	r.Write("app.sh", appV1+"# drift\n")
	r.WT("add", ".")
	r.WT("commit", "-qm", "feat: drift while paused")
	res := r.T12(append([]string{"resume"}, flags...)...)
	if res.Code != 1 || !strings.Contains(res.Stderr, "HEAD moved while paused") {
		t.Fatalf("resume after a drift: exit %d\n%s", res.Code, res.Out())
	}

	r.WT("rm", "-q", greetTestFile)
	r.WT("commit", "-qm", "test: drop the red test")
	if res := r.T12(append([]string{"resume"}, flags...)...); res.Code != 1 || !strings.Contains(res.Stderr, "HEAD moved while paused") {
		t.Fatalf("resume after the test was dropped: exit %d\n%s", res.Code, res.Out())
	}
	if phase := r.Status()["phase"]; phase != "paused" {
		t.Fatalf("a refused resume left the phase %v", phase)
	}

	r.WT("reset", "-q", "--hard", red)
	res = r.Must(append([]string{"resume"}, flags...)...)
	if !strings.Contains(res.Stdout, "resumed: task="+toyrepo.TaskID+" phase=tdd") || r.Status()["phase"] != "tdd" {
		t.Errorf("resume said %q, phase %v", res.Stdout, r.Status()["phase"])
	}
}

func TestPdResumeRefusesEvidenceThatChangedInTheStoreWhilePaused(t *testing.T) {
	t.Parallel()
	r := flowRepo(t, toyrepo.Options{})
	toRed(t, r)
	redOK(t, r)
	r.Must(append([]string{"pause", "--reason", "lunch"}, r.Flags()...)...)
	name := model.Str(model.Obj(model.Obj(r.TDD()["red"])["output"])["name"])
	scope := model.RunScope(r.ID)
	data, err := r.H.ReadFile(scope, name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.H.WriteFile(scope, name, append(data, "tampered while paused\n"...)); err != nil {
		t.Fatal(err)
	}
	res := r.T12(append([]string{"resume"}, r.Flags()...)...)
	if res.Code != 1 || !strings.Contains(res.Stderr, "evidence changed") {
		t.Fatalf("resume: exit %d\n%s", res.Code, res.Out())
	}
	if phase := r.Status()["phase"]; phase != "paused" {
		t.Errorf("phase %v", phase)
	}
}
