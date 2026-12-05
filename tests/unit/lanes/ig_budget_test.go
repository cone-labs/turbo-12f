package lanes

import (
	"math"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/model"
	"github.com/huyle-gradion/turbo-12f/tests/support/lanesim"
)

func igBudgetSim(t *testing.T) *lanesim.Sim {
	t.Helper()
	sim := newSim(t, igBudgets(map[string]any{"op_limit": 24, "ops_used": 1}))
	mustAnalyze(t, sim)
	for _, unit := range []string{"U1", "U2", "U3"} {
		igEq(t, unit+" share", model.Obj(sim.Lane(unit)["budget"])["op_limit"], 5)
	}
	return sim
}

func igSpendOps(t *testing.T, sim *lanesim.Sim) {
	t.Helper()
	sim.Lane("U1")["ops_used"] = 5
	msg, err := sim.Engine("U1").LaneBudgetPause()
	igMust(t, msg, err)
	if !strings.HasPrefix(msg, "paused: lane U1") {
		t.Fatalf("U1 did not pause on its operations: %q", msg)
	}
}

func igNear(t *testing.T, what string, got any, want float64) {
	t.Helper()
	if math.Abs(model.Float(got)-want) > 0.002 {
		t.Fatalf("%s = %v, want %v", what, got, want)
	}
}

func TestASiblingsUnspentShareIsGrantedToThePausedLaneOnMerge(t *testing.T) {
	t.Parallel()
	sim := igBudgetSim(t)
	igSpendOps(t, sim)
	igEq(t, "paused lane", sim.Lane("U1")["status"], "paused")
	igFinish(t, sim, "U2", "b", "", "")
	igIntegrate(t, sim, "U2")
	igEq(t, "U2's operations", sim.Lane("U2")["ops_used"], 3)

	lane := sim.Lane("U1")
	igEq(t, "pool", model.Obj(sim.TDD()["pool"])["op_limit"], 0)
	grants := model.List(sim.Detail("tdd-integrated")["grants"])
	igEq(t, "grants", len(grants), 1)
	grant := model.Obj(grants[0])
	igEq(t, "grant unit", grant["unit"], "U1")
	igEq(t, "grant dimension", grant["dimension"], "ops")
	igEq(t, "grant amount", grant["amount"], 2)
	igEq(t, "event pool", model.Obj(sim.Detail("tdd-integrated")["pool"])["op_limit"], 0)
	igEq(t, "U1 status", lane["status"], "active")
	igEq(t, "U1 operation share", model.Obj(lane["budget"])["op_limit"], 7)
	escalations := model.List(lane["escalations"])
	if answer := str(model.Obj(escalations[len(escalations)-1])["answer"]); !strings.Contains(answer, "granted 2 ops") {
		t.Fatalf("answer %q", answer)
	}
	igEq(t, "U1's next", igNext(sim, "U1"), "red: red")
	igEq(t, "U1 saved with the merge", sim.Lane("U1")["status"], "active")
	if msg, err := red(sim, "U1", "a"); err != nil {
		t.Fatal(err, msg)
	}
	igEq(t, "U1 step", sim.Lane("U1")["step"], "green")
}

func TestAGrantIsOnlyWhatThePoolHolds(t *testing.T) {
	t.Parallel()
	sim := igBudgetSim(t)
	igSpendOps(t, sim)
	igFinish(t, sim, "U2", "b", "", "")
	sim.Lane("U2")["budget"].(map[string]any)["op_limit"] = 4
	igIntegrate(t, sim, "U2")

	igEq(t, "U2's operations", sim.Lane("U2")["ops_used"], 3)
	igEq(t, "pool", model.Obj(sim.TDD()["pool"])["op_limit"], 0)
	grants := model.List(sim.Detail("tdd-integrated")["grants"])
	igEq(t, "grant count", len(grants), 1)
	igEq(t, "grant amount", model.Obj(grants[0])["amount"], 1)
	igEq(t, "U1 operation share", model.Obj(sim.Lane("U1")["budget"])["op_limit"], 6)
}

func TestTheRunTotalNeverExceedsTheSerialCaps(t *testing.T) {
	t.Parallel()
	sim := igBudgetSim(t)
	igSpendOps(t, sim)
	igFinish(t, sim, "U2", "b", "", "")
	igIntegrate(t, sim, "U2")

	record, budgets := sim.TDD(), model.Obj(sim.Run["budgets"])
	accounted := model.Int(model.Obj(record["pool"])["op_limit"]) + model.Int(model.Obj(record["reserve"])["op_limit"]) +
		model.Int(model.Obj(sim.Lane("U1")["budget"])["op_limit"]) + model.Int(model.Obj(sim.Lane("U3")["budget"])["op_limit"]) +
		model.Int(sim.Lane("U2")["ops_used"])
	if limit := model.Int(budgets["op_limit"]) - 1; accounted > limit {
		t.Fatalf("pool, reserve, shares and the merged lane's operations add up to %d, over the %d left", accounted, limit)
	}
	spent := model.Int(budgets["ops_used"])
	for _, unit := range sim.Units() {
		if sim.Lane(unit)["status"] != "merged" {
			spent += model.Int(sim.Lane(unit)["ops_used"])
		}
	}
	if spent > model.Int(budgets["op_limit"]) {
		t.Fatalf("the run and its lanes spent %d operations, over the limit of %d", spent, model.Int(budgets["op_limit"]))
	}
	if model.Int(budgets["ops_used"]) < model.Int(sim.Lane("U2")["ops_used"]) {
		t.Fatalf("the merged lane's operations are not in the run's: %v", budgets["ops_used"])
	}
}

func TestALaneThatSpendsItsCyclesPausesAndIsGrantedCyclesOnMerge(t *testing.T) {
	t.Parallel()
	sim := igBudgetSim(t)
	budget := model.Obj(sim.Lane("U1")["budget"])
	budget["cycle_limit"] = 0
	model.Obj(budget["share"])["cycle_limit"] = 0
	if msg, err := red(sim, "U1", "a"); err != nil {
		t.Fatal(err, msg)
	}
	paused, err := green(sim, "U1", greenPatch("a"))
	igMust(t, paused, err)
	if !strings.Contains(paused, "paused") {
		t.Fatalf("message %q", paused)
	}
	escalations := model.List(sim.Lane("U1")["escalations"])
	pause := model.Obj(escalations[len(escalations)-1])
	igEq(t, "pause", sim.Lane("U1")["status"], "paused")
	igEq(t, "pause kind", pause["kind"], "lane-budget")
	igEq(t, "pause dimension", pause["dimension"], "cycles")

	igFinish(t, sim, "U2", "b", "", "")
	igIntegrate(t, sim, "U2")
	lane := sim.Lane("U1")
	igEq(t, "U1 status", lane["status"], "active")
	igEq(t, "U1 cycle share", model.Obj(lane["budget"])["cycle_limit"], 1)
	grants := model.List(sim.Detail("tdd-integrated")["grants"])
	igEq(t, "grant dimension", model.Obj(grants[0])["dimension"], "cycles")
	igEq(t, "grant amount", model.Obj(grants[0])["amount"], 1)

	if msg, err := noCheat(sim, "U1"); err != nil {
		t.Fatal(err, msg)
	}
	igIntegrate(t, sim, "U1")
	igEq(t, "U1", sim.Lane("U1")["status"], "merged")
}

func TestAPoolThatIsEmptyGrantsNothing(t *testing.T) {
	t.Parallel()
	sim := igBudgetSim(t)
	igSpendOps(t, sim)
	igFinish(t, sim, "U2", "b", "", "")
	sim.Lane("U2")["budget"].(map[string]any)["op_limit"] = 3
	igIntegrate(t, sim, "U2")

	igEq(t, "grants", len(model.List(sim.Detail("tdd-integrated")["grants"])), 0)
	igEq(t, "U1 status", sim.Lane("U1")["status"], "paused")
	igEq(t, "U1 operation share", model.Obj(sim.Lane("U1")["budget"])["op_limit"], 5)
	escalations := model.List(sim.Lane("U1")["escalations"])
	igEq(t, "pause answer", model.Obj(escalations[len(escalations)-1])["answer"], nil)
}

func igTimeSim(t *testing.T) *lanesim.Sim {
	t.Helper()
	sim := newSim(t, igTestsOf(igTimed(pyTests, 4, 0.5)), func(o *lanesim.Options) { o.SuiteS = 4 })
	units, items := threeUnits()
	items = append(items, item("U3", 2))
	items[3].(map[string]any)["text"] = "fc returns 1 again"
	if _, err := analyze(sim, units, items); err != nil {
		t.Fatal(err)
	}
	for unit, share := range map[string]float64{"U1": 1.5, "U2": 1.5, "U3": 3} {
		igNear(t, unit+" time share", model.Obj(sim.Lane(unit)["budget"])["time_s"], share)
	}
	return sim
}

func TestAMergedLanesUnusedTimeShareReturnsToTheLanesStillToMerge(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		setup    func(*lanesim.Sim)
		merges   []string
		shares   map[string]float64
		returned float64
		grants   map[string]float64
	}{
		{"by item count", nil, []string{"U1"},
			map[string]float64{"U1": 1.5, "U2": 1.5 + 1.0/3, "U3": 3 + 2.0/3}, 1.0,
			map[string]float64{"U2": 1.0 / 3, "U3": 2.0 / 3}},
		{"a lane that used more than its share returns nothing",
			func(s *lanesim.Sim) { model.Obj(s.Lane("U1")["budget"])["time_s"] = 0.3 }, []string{"U1"},
			map[string]float64{"U1": 0.3, "U2": 1.5, "U3": 3}, 0, nil},
		{"a merged lane is not given time", nil, []string{"U1", "U2"},
			map[string]float64{"U1": 1.5, "U2": 1.5 + 1.0/3, "U3": 3 + 2.0/3 + (1.5 + 1.0/3 - 0.5)}, 1.5 + 1.0/3 - 0.5,
			map[string]float64{"U3": 1.5 + 1.0/3 - 0.5}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			sim := igTimeSim(t)
			finish(t, sim, "U1", "a")
			finish(t, sim, "U2", "b")
			if tc.setup != nil {
				tc.setup(sim)
			}
			for _, unit := range tc.merges {
				igIntegrate(t, sim, unit)
			}
			for unit, share := range tc.shares {
				igNear(t, unit+" time share", model.Obj(sim.Lane(unit)["budget"])["time_s"], share)
			}
			detail := sim.Detail("tdd-integrated")
			igNear(t, "time returned", detail["time_returned_s"], tc.returned)
			grants := model.List(detail["time_grants"])
			igEq(t, "grant count", len(grants), len(tc.grants))
			for _, g := range grants {
				grant := model.Obj(g)
				want, ok := tc.grants[str(grant["unit"])]
				if !ok {
					t.Fatalf("grant to %v", grant["unit"])
				}
				igNear(t, "grant to "+str(grant["unit"]), grant["added_s"], want)
			}
		})
	}
}

func TestNoRunningLaneMeansNoTimeIsGranted(t *testing.T) {
	t.Parallel()
	sim := newSim(t, igTestsOf(igTimed(pyTests, 4, 0.5)), func(o *lanesim.Options) { o.SuiteS = 4 })
	igStart(t, sim, nil, nil)
	finish(t, sim, "U1", "a")
	finish(t, sim, "U2", "b")
	igIntegrate(t, sim, "U1")
	igNear(t, "U2's share after the first merge", model.Obj(sim.Lane("U2")["budget"])["time_s"], 3+2.5)
	igIntegrate(t, sim, "U2")

	detail := sim.Detail("tdd-integrated")
	igNear(t, "time returned by the last lane", detail["time_returned_s"], 5)
	igEq(t, "grants", len(model.List(detail["time_grants"])), 0)
	igNear(t, "U2's share", model.Obj(sim.Lane("U2")["budget"])["time_s"], 5.5)
}

func TestATimeShareIsReturnedOnlyOnceAMergeIsRecorded(t *testing.T) {
	t.Parallel()
	sim := igTimeSim(t)
	finish(t, sim, "U1", "a")
	finish(t, sim, "U2", "b")
	sim.Main.Write("a.py", moduleSource("a", 2))
	injected, _ := sim.Main.CommitAll("drift")
	_ = sim.Main.MoveBranchTo(injected)
	sim.TDD()["last_good_commit"] = injected
	msg, err := integrate(sim, "U1")
	igMust(t, msg, err)
	igEq(t, "events", len(sim.Details("tdd-integrated")), 0)
	igNear(t, "U2's share", model.Obj(sim.Lane("U2")["budget"])["time_s"], 1.5)
}
