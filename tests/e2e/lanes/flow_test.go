package lanes

import (
	"strings"
	"testing"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/model"
)

func TestThreeUnitsFanOutRunIntegrateAndReachFinal(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	started := time.Now()
	must(t, f.analyzeUnits(units(), unitItem("U1", 0), unitItem("U2", 1), unitItem("U3", 2)))
	status := f.Status()
	if got := model.Str(model.Obj(status["tdd"])["step"]); got != "lanes" {
		t.Fatalf("tdd step %q, want lanes", got)
	}
	f.finish("U1", "A")
	f.finish("U2", "B")
	for _, unit := range []string{"U1", "U2"} {
		must(t, f.integrate(unit))
	}
	if got := model.Str(f.lane("U3")["status"]); got != "active" {
		t.Fatalf("U3 is %q after U1 and U2 merged, want active", got)
	}
	f.finish("U3", "C")
	must(t, f.integrate("U3"))
	if got := f.TDD()["step"]; got != "final" {
		t.Fatalf("tdd step %v after every lane merged, want final", got)
	}
	res := must(t, f.T12(append([]string{"tdd-step"}, f.Flags()...)...))
	run := f.Run()
	if run["phase"] != "qc" {
		t.Fatalf("phase %v after final, want qc:\n%s", run["phase"], res.Out())
	}
	suite := model.Float(f.TDD()["unit_suite_s"])
	if suite >= 10 {
		t.Errorf("the unit tier took %.1fs at the final; it must stay under 10s", suite)
	}
	verified := must(t, f.T12(append([]string{"verify"}, f.Flags()...)...))
	if got := verified.Stdout; got == "" || strings.Contains(got, "FAIL") {
		t.Errorf("verify:\n%s", got)
	}
	t.Logf("three lanes, fan-out to final: %.1fs wall, unit tier %.2fs", time.Since(started).Seconds(), suite)
}
