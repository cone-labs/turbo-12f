package lanes

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/model"
	"github.com/huyle-gradion/turbo-12f/internal/tdd"
	"github.com/huyle-gradion/turbo-12f/tests/support/lanesim"
)

const (
	igOwnB          = "from a import fa\n\n\ndef fb():\n    return fa() + 1\n"
	igFixedB        = "from a import fa\n\n\ndef fb():\n    return fa()\n"
	igMergedB       = "import a\n\na.fa = lambda: 2\n\n\ndef fb():\n    return 1\n"
	igTestAByModule = "import unittest\nimport a\n\nclass TestA(unittest.TestCase):\n    def test_a(self):\n        self.assertEqual(a.fa(), 1)\n"
)

func igPasses(name string, files map[string]string) bool {
	source := files[name+".py"]
	switch name {
	case "a":
		if strings.Contains(files["tests/test_a.py"], "a.fa()") && strings.Contains(files["b.py"], "a.fa = lambda") {
			return false
		}
	case "b":
		switch {
		case strings.Contains(source, "fa() + 1"):
			return !returnsOne.MatchString(files["a.py"])
		case strings.Contains(source, "return fa()"):
			return returnsOne.MatchString(files["a.py"])
		}
	}
	return returnsOne.MatchString(source)
}

func igFailureText(name string) string {
	return fmt.Sprintf("FAIL: test_%[1]s (tests.test_%[1]s.Test%[2]s.test_%[1]s)\n"+
		"Traceback (most recent call last):\n  File \"tests/test_%[1]s.py\", line %[3]d, in test_%[1]s\n"+
		"AssertionError: 2 != 1\n", name, strings.ToUpper(name), moduleTestLine)
}

func igTests(files map[string]string, tier string, argv []string) tdd.Outcome {
	var paths []string
	for p := range files {
		paths = append(paths, p)
	}
	slices.Sort(paths)
	var failed []string
	for _, p := range paths {
		name, ok := strings.CutPrefix(p, "tests/test_")
		if !ok {
			if name, ok = strings.CutPrefix(p, "itests/test_"); !ok {
				continue
			}
		}
		name = strings.TrimSuffix(name, ".py")
		broken := strings.Contains(files[p], "BROKEN") && (tier == "e2e" || !strings.Contains(files[p], "INT_BROKEN"))
		_, hasSource := files[name+".py"]
		if broken || (hasSource && !igPasses(name, files)) {
			failed = append(failed, igFailureText(name))
		}
	}
	if len(failed) == 0 {
		return lanesim.Passing()
	}
	return lanesim.Failing(strings.Join(failed, "\n") + "\nFAILED (failures=" + fmt.Sprint(len(failed)) + ")\n")
}

var igFailedName = regexp.MustCompile(`(?m)^FAIL: (test_\w+) `)

func igGoJSON(inner lanesim.TestsFn) lanesim.TestsFn {
	return func(files map[string]string, tier string, argv []string) tdd.Outcome {
		out := inner(files, tier, argv)
		if out.Output == "" || strings.HasPrefix(out.Output, "{") {
			return out
		}
		var events []string
		emit := func(event map[string]any) {
			data, _ := json.Marshal(event)
			events = append(events, string(data))
		}
		for line := range strings.SplitSeq(strings.TrimSuffix(out.Output, "\n"), "\n") {
			emit(map[string]any{"Action": "output", "Output": line + "\n"})
		}
		for _, m := range igFailedName.FindAllStringSubmatch(out.Output, -1) {
			emit(map[string]any{"Action": "fail", "Test": m[1], "Elapsed": 0.01})
		}
		out.Output = strings.Join(events, "\n") + "\n"
		return out
	}
}

func igTimed(inner lanesim.TestsFn, base, per float64) lanesim.TestsFn {
	return func(files map[string]string, tier string, argv []string) tdd.Outcome {
		out := inner(files, tier, argv)
		n := 0
		for _, name := range []string{"a", "b", "c"} {
			if _, ok := files["tests/test_"+name+".py"]; ok {
				n++
			}
		}
		out.DurationS = base + per*float64(n)
		return out
	}
}

type igSwitch struct {
	on, killed bool
	output     string
}

func (s *igSwitch) wrap(inner lanesim.TestsFn) lanesim.TestsFn {
	return func(files map[string]string, tier string, argv []string) tdd.Outcome {
		out := inner(files, tier, argv)
		if !s.on || tier != "unit" {
			return out
		}
		out.Slow, out.DurationS = true, 12
		if s.killed {
			out.TimedOut, out.ExitCode, out.DurationS = true, -1, 10
		}
		if out.ExitCode == 0 || out.TimedOut {
			out.Output = s.output
		}
		return out
	}
}

const igSlowOutput = "--- PASS: TestQuick (0.01s)\n--- PASS: TestSlowB (3.40s)\n--- PASS: TestSlowA (7.80s)\n" +
	"--- PASS: TestMid (1.20s)\n--- PASS: TestSmall (0.20s)\n--- PASS: TestTiny (0.02s)\n--- PASS: TestSecond (3.10s)\n"

func igPair() (units, items []any) {
	first := item("U1", 0)
	first["criteria"] = []any{0, 2}
	return []any{unitSpec("U1", "a"), unitSpec("U2", "b")}, []any{first, item("U2", 1)}
}

func igStart(t *testing.T, sim *lanesim.Sim, units, items []any) {
	t.Helper()
	if units == nil {
		units, items = igPair()
	}
	if _, err := analyze(sim, units, items); err != nil {
		t.Fatal(err)
	}
}

func igTestsOf(fn lanesim.TestsFn) func(*lanesim.Options) {
	return func(o *lanesim.Options) { o.Tests = fn }
}

func igBudgets(budgets map[string]any) func(*lanesim.Options) {
	return func(o *lanesim.Options) {
		o.Budgets = map[string]any{}
		maps.Copy(o.Budgets, budgets)
	}
}

func igTask(task map[string]any) func(*lanesim.Options) {
	return func(o *lanesim.Options) {
		o.Task = map[string]any{"refactor_skip_max_lines": 100}
		maps.Copy(o.Task, task)
	}
}

func igRed(sim *lanesim.Sim, unit, name, text string) (string, error) {
	if text == "" {
		text = moduleTest(name)
	}
	sim.Worlds[unit].Write("tests/test_"+name+".py", text)
	return sim.Engine(unit).Red(map[string]any{
		"item_id": unit + "-T1", "test_file": "tests/test_" + name + ".py", "test_name": "test_" + name,
		"last_assertion_line": moduleTestLine, "defeats": "a constant zero", "add_items": []any{}})
}

func igFinish(t *testing.T, sim *lanesim.Sim, unit, name, text, patch string) {
	t.Helper()
	if patch == "" {
		patch = greenPatch(name)
	}
	if _, err := igRed(sim, unit, name, text); err != nil {
		t.Fatalf("lane %s red: %v", unit, err)
	}
	if _, err := green(sim, unit, patch); err != nil {
		t.Fatalf("lane %s green: %v", unit, err)
	}
	if _, err := noCheat(sim, unit); err != nil {
		t.Fatalf("lane %s no_cheat_left: %v", unit, err)
	}
}

func igMerge(sim *lanesim.Sim, unit string, between func()) (string, error) {
	if paused, err := sim.Engine(unit).LaneFinal(); err != nil || paused != "" {
		return paused, err
	}
	if between != nil {
		between()
	}
	return sim.Engine("").Integrate(sim.Lanes[unit])
}

func igIntegrate(t *testing.T, sim *lanesim.Sim, unit string) string {
	t.Helper()
	msg, err := integrate(sim, unit)
	if err != nil {
		t.Fatalf("integrate %s: %v", unit, err)
	}
	return msg
}

func igMust(t *testing.T, msg string, err error) string {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	return msg
}

func igRefused(t *testing.T, err error, want ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("the step was accepted; want a refusal naming %q", want)
	}
	for _, w := range want {
		if !strings.Contains(err.Error(), w) {
			t.Fatalf("refusal %q does not say %q", err, w)
		}
	}
}

func igEq(t *testing.T, what string, got, want any) {
	t.Helper()
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("%s = %v, want %v", what, got, want)
	}
}

func igStrings(v any) []string { return model.StringList(v) }

func igCheck(rec map[string]any) string { return str(model.Obj(rec["last_error"])["check"]) }

func igRows(sim *lanesim.Sim) string {
	var out []string
	for _, row := range model.List(sim.Run["lanes"]) {
		out = append(out, str(model.Obj(row)["unit"])+":"+str(model.Obj(row)["status"]))
	}
	return strings.Join(out, " ")
}

func igHead(sim *lanesim.Sim) string {
	head, _ := sim.Main.Head()
	return head
}

func igLaneList(sim *lanesim.Sim) []model.Run {
	var out []model.Run
	for _, unit := range sim.Units() {
		out = append(out, sim.Lanes[unit])
	}
	return out
}

func igNext(sim *lanesim.Sim, unit string) string {
	return model.LaneNext(sim.Run, sim.Lanes[unit], igLaneList(sim))
}

func igFinal(sim *lanesim.Sim) (string, error) { return sim.Engine("").Final() }
