package unit

import (
	"github.com/huyle-gradion/turbo-12f/internal/model"
	"github.com/huyle-gradion/turbo-12f/internal/runner"
)

type runnerObs = runner.Observation

type gtRun struct {
	N      int
	Commit string
	Files  map[string]string
	Spec   runner.Spec
}

type gtBehave map[string]func(gtRun) runner.Observation

func (a *actEnv) gtRuns(b gtBehave) {
	counts := map[string]int{}
	a.runFn = func(spec runner.Spec) runner.Observation {
		name := spec.Argv[0]
		counts[name]++
		commit := a.ag.lastCommit()
		if behave, ok := b[name]; ok {
			return behave(gtRun{N: counts[name], Commit: commit, Files: a.w.commits[commit], Spec: spec})
		}
		return runner.Observation{}
	}
}

func gtPass() runner.Observation { return runner.Observation{} }

func gtFail(code int, output string) runner.Observation {
	return runner.Observation{ExitCode: code, Stdout: output}
}

func gtAlways(code int) func(gtRun) runner.Observation {
	return func(gtRun) runner.Observation { return runner.Observation{ExitCode: code} }
}

func gtStatic(name string) map[string]any { return cmdStatic(name, name) }

func (a *actEnv) gtCalls(command string) int {
	n := 0
	for _, argv := range a.ranArgv() {
		if argv == command {
			n++
		}
	}
	return n
}

func gtDetail(e model.Event) map[string]any { return model.Obj(e["detail"]) }

func (a *actEnv) gtStatuses() []string {
	var out []string
	for _, g := range model.List(model.Obj(a.record()["qc"])["static"]) {
		out = append(out, model.Str(model.Obj(g)["status"]))
	}
	return out
}

func (a *actEnv) gtRepairs() int { return a.budget("repairs_used") }

func (a *actEnv) gtLastEscalation() map[string]any {
	a.t.Helper()
	list := model.List(a.record()["escalations"])
	if len(list) == 0 {
		a.t.Fatal("the run has no escalation")
	}
	return model.Obj(list[len(list)-1])
}

func (a *actEnv) gtEvidence(name string) string {
	a.t.Helper()
	data, ok := evidenceFile(a.t, a.h, actTaskID, name)
	if !ok {
		a.t.Fatalf("no evidence %s", name)
	}
	return string(data)
}

func (a *actEnv) gtHasEvidence(name string) bool {
	return hasEvidence(a.t, a.h, actTaskID, name)
}

func (a *actEnv) gtEdit(run model.Run) {
	a.t.Helper()
	if err := model.SaveRun(a.h, run); err != nil {
		a.t.Fatal(err)
	}
	if _, err := model.AppendEvent(a.h, run, "probe", map[string]any{"edited": true}); err != nil {
		a.t.Fatal(err)
	}
}
