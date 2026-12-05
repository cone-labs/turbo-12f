package lanes

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/model"
	"github.com/huyle-gradion/turbo-12f/internal/profile"
	"github.com/huyle-gradion/turbo-12f/internal/store"
	"github.com/huyle-gradion/turbo-12f/internal/tdd"
	"github.com/huyle-gradion/turbo-12f/tests/support/lanesim"
)

type lnOption func(*lanesim.Options)

func lnTouches(o *lanesim.Options) {
	if o.Run == nil {
		o.Run = map[string]any{}
	}
	o.Run["touches"] = []any{"a.py", "b.py", "c.py", "pkg", "tests"}
}

func lnBudget(key string, value any) lnOption {
	return func(o *lanesim.Options) {
		if o.Budgets == nil {
			o.Budgets = map[string]any{}
		}
		o.Budgets[key] = value
	}
}

func lnTask(key string, value any) lnOption {
	return func(o *lanesim.Options) {
		if n, ok := value.(int); ok {
			value = json.Number(fmt.Sprint(n))
		}
		o.Task[key] = value
	}
}

func lnNoSkip(o *lanesim.Options) { o.Task["refactor_skip_max_lines"] = 0 }

func lnSuite(seconds float64) lnOption { return func(o *lanesim.Options) { o.SuiteS = seconds } }

func lnTwoTiers(o *lanesim.Options) {
	o.Tiers = `{"unit": {"command": ["test"], "globs": ["tests/**"]}, "e2e": {"command": ["itest"], "globs": ["tests/**"]}}`
}

func lnSim(t *testing.T, options ...lnOption) *lanesim.Sim {
	t.Helper()
	mutators := []func(*lanesim.Options){lnTouches}
	for _, option := range options {
		mutators = append(mutators, option)
	}
	return newSim(t, mutators...)
}

func lnTimed(unit, e2e *float64) lanesim.TestsFn {
	return func(files map[string]string, tier string, argv []string) tdd.Outcome {
		out := pyTests(files, tier, argv)
		out.DurationS = *unit
		if tier == "e2e" {
			out.DurationS = *e2e
		}
		return out
	}
}

func lnUnit(id, name string, more map[string]any, after ...string) map[string]any {
	u := unitSpec(id, name, after...)
	maps.Copy(u, more)
	return u
}

func lnTwo(second map[string]any) []any {
	return []any{unitSpec("U1", "a"), lnUnit("U2", "b", second)}
}

func lnTwoItems() []any { return []any{item("U1", 0), item("U2", 1), item("U1", 2)} }

func lnTier(unit string, criterion int, tier string) map[string]any {
	i := item(unit, criterion)
	i["tier"] = tier
	return i
}

func lnWithoutUnit(i map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range i {
		if k != "unit" {
			out[k] = v
		}
	}
	return out
}

func lnRefused(t *testing.T, sim *lanesim.Sim, units []any, items []any, check string) {
	t.Helper()
	if _, err := analyze(sim, units, items); err == nil {
		t.Fatalf("the list was accepted, want a refusal under %s", check)
	}
	last := model.Obj(sim.TDD()["last_error"])
	if got := str(last["check"]); got != check {
		t.Fatalf("refused under %q (%v), want %q", got, last["message"], check)
	}
	if len(sim.Lanes) != 0 || len(sim.Worlds) != 0 || len(model.List(sim.Run["lanes"])) != 0 {
		t.Fatalf("a refused list left lanes: %s", sim)
	}
	if got := str(sim.TDD()["step"]); got != "analyzer" {
		t.Fatalf("step is %q after the refusal, want analyzer", got)
	}
}

func lnRows(sim *lanesim.Sim) []string {
	var out []string
	for _, row := range model.List(sim.Run["lanes"]) {
		out = append(out, str(model.Obj(row)["unit"])+":"+str(model.Obj(row)["status"]))
	}
	return out
}

func lnJSON(t *testing.T, v any) string {
	t.Helper()
	data, err := store.Canonical(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func lnAbout(a, b float64) bool { return math.Abs(a-b) < 0.0005 }

func lnSecs(v any) float64 { return model.Float(v) }

func lnBudgetOf(sim *lanesim.Sim, unit string) map[string]any {
	return model.Obj(sim.Lane(unit)["budget"])
}

func lnLast(record map[string]any) string {
	return str(model.Obj(record["last_error"])["check"])
}

func lnPause(lane map[string]any) map[string]any {
	list := model.List(lane["escalations"])
	if len(list) == 0 {
		return nil
	}
	return model.Obj(list[len(list)-1])
}

func lnSaved(sim *lanesim.Sim, unit string) []string {
	var out []string
	for _, save := range sim.Saves {
		if save.Unit == unit {
			out = append(out, save.Event)
		}
	}
	return out
}

func lnStrings(v any) string { return strings.Join(model.StringList(v), ",") }

func lnCalibrated(t *testing.T, calibrated int, taskMax any) *lanesim.Sim {
	t.Helper()
	sim := lnSim(t)
	old := sim.TDD()
	task := map[string]any{"tiers": old["tiers"], "lint_command": nil, "assertion_pattern": old["assertion_pattern"],
		"failure_count_pattern": nil, "red_stub_max_lines": old["red_stub_max_lines"],
		"refactor_skip_max_lines": old["refactor_skip_max_lines"]}
	if taskMax != nil {
		task["max_lanes"] = json.Number(fmt.Sprint(taskMax))
	}
	record, err := model.NewTDD(profile.Profile{BuildTimeoutS: 300, QCTimeoutS: 1800, TestReport: "text"}, task, sim.Base, calibrated)
	if err != nil {
		t.Fatal(err)
	}
	sim.Run["tdd"] = record
	return sim
}

func lnPkgTests(o *lanesim.Options) {
	o.Tiers = `{"unit": {"command": ["test"], "globs": ["tests/**", "pkg/**"]}}`
}
