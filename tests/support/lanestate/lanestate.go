package lanestate

import (
	"context"
	"maps"
	"testing"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/db"
	"github.com/huyle-gradion/turbo-12f/internal/model"
	"github.com/huyle-gradion/turbo-12f/internal/profile"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/record/recordtest"
	"github.com/huyle-gradion/turbo-12f/internal/store"
)

const Task = "demo-1"

func Spec(unit string) map[string]any {
	return map[string]any{"id": unit, "owns": []any{"src/a.py"}, "tests": []any{"tests/test_a.py"},
		"after": []any{}, "needed": ""}
}

func ItemSpec() map[string]any {
	return map[string]any{"text": "greets", "kind": "behavior", "tier": "unit", "source": "AC 1", "needed": "",
		"criteria": []any{0}}
}

func Home(t *testing.T) record.Home {
	t.Helper()
	return recordtest.New(t)
}

func Run(t *testing.T) model.Run {
	t.Helper()
	p, err := profile.Parse([]byte(`{"version": 3, "tiers": {"unit": {"command": ["go", "test"], "globs": ["tests/unit/**"]}}}`))
	if err != nil {
		t.Fatal(err)
	}
	var task map[string]any
	if err := store.Decode([]byte(`{"id": "demo-1", "refactor_skip_max_lines": 7, "red_stub_max_lines": 11}`), &task); err != nil {
		t.Fatal(err)
	}
	merged, err := profile.Apply(p, task)
	if err != nil {
		t.Fatal(err)
	}
	record, err := model.NewTDD(p, merged, "base", model.DefaultMaxLanes)
	if err != nil {
		t.Fatal(err)
	}
	record["step"], record["last_good_commit"] = "lanes", "abc"
	return model.Run{
		"version": model.Version, "task_id": Task, "phase": "tdd", "prior_phase": nil,
		"budgets": map[string]any{"time_limit_s": 3600, "op_limit": 100, "repair_cap": 3, "cycle_limit": 50,
			"attempt_limit": 3, "started_at": model.NowS(), "ops_used": 0, "repairs_used": 0},
		"static": []any{}, "escalations": []any{}, "lanes": []any{}, "tdd": record,
	}
}

func Lane(home record.Home, run model.Run, unit, status string, fields map[string]any) map[string]any {
	lane := model.NewLane(home.Dir, run, Spec(unit), status)
	maps.Copy(lane, fields)
	return lane
}

func Save(t *testing.T, home record.Home, lane map[string]any) {
	t.Helper()
	if err := model.SaveLane(home, Task, lane); err != nil {
		t.Fatal(err)
	}
}

func Hold(t *testing.T, home record.Home, name string) {
	t.Helper()
	l, err := home.DB.AcquireLease(context.Background(), name, db.NewOwner("other"), time.Minute)
	if err != nil {
		t.Fatalf("lease %s: %v", name, err)
	}
	t.Cleanup(func() { _ = l.Release(context.Background()) })
}
