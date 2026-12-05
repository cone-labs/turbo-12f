package reports_test

import (
	"bytes"
	"context"
	"encoding/json"
	"maps"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/cli"
	"github.com/huyle-gradion/turbo-12f/internal/limits"
	"github.com/huyle-gradion/turbo-12f/internal/model"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/record/recordtest"
)

func newHome(t *testing.T) record.Home {
	t.Helper()
	home := recordtest.New(t)
	if err := home.SaveConfig(map[string]any{"repo": "/work/project", "trunk": "main"}); err != nil {
		t.Fatal(err)
	}
	return home
}

func writeRun(t *testing.T, home record.Home, file string, run map[string]any) {
	t.Helper()
	name := strings.TrimSuffix(file, ".json")
	data, err := json.Marshal(run)
	if err != nil {
		t.Fatal(err)
	}
	phase, _ := run["phase"].(string)
	if _, err := home.DB.Exec(context.Background(), `INSERT INTO runs (id, version, phase, doc) VALUES ($1, $2, $3, $4::jsonb)`,
		name, model.Int(run["version"]), phase, json.RawMessage(data)); err != nil {
		t.Fatal(err)
	}
}

func writeRaw(t *testing.T, home record.Home, name, doc string) {
	t.Helper()
	if _, err := home.DB.Exec(context.Background(), `INSERT INTO runs (id, doc) VALUES ($1, $2::jsonb)`, name, doc); err != nil {
		t.Fatal(err)
	}
}

type event struct {
	Type   string
	Detail map[string]any
}

func eventLine(task string, e event) []byte {
	line, err := json.Marshal(map[string]any{"type": e.Type, "task_id": task, "detail": e.Detail})
	if err != nil {
		panic(err)
	}
	return line
}

func writeEvents(t *testing.T, home record.Home, task string, events ...event) {
	t.Helper()
	for i, e := range events {
		line := eventLine(task, e)
		if _, err := home.DB.Exec(context.Background(),
			`INSERT INTO events (stream, seq, prev_hash, hash, line, doc) VALUES ($1, $2, '', '', $3::bytea, convert_from($3::bytea, 'UTF8')::jsonb)`,
			model.RunStream(task), i+1, line); err != nil {
			t.Fatal(err)
		}
	}
}

var defaultBudgets = map[string]any{"time_limit_s": 3600, "op_limit": 300, "repair_cap": 3,
	"cycle_limit": 50, "attempt_limit": 3, "ops_used": 0, "repairs_used": 0}

func budgetRun(task, phase string, measurements map[string]any) map[string]any {
	budgets := map[string]any{}
	maps.Copy(budgets, defaultBudgets)
	return map[string]any{"task_id": task, "phase": phase, "stop_reason": nil, "measurements": measurements,
		"budgets": budgets, "budget_source": "builtin", "escalations": []any{}}
}

func measurements(wall float64, ops, repairs, cycles, attempts int) map[string]any {
	return map[string]any{"wall_used_s": wall, "ops_used": ops, "repairs_used": repairs, "cycles": cycles,
		"tdd_attempts": attempts, "lint_runs": 0, "static": 1, "finished_at": 0.0}
}

func t12(home record.Home, args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = cli.Main(args, &out, &errOut, cli.Deps{DB: home.DB})
	return code, out.String(), errOut.String()
}

func runRecordV4(task, phase string) model.Run {
	return model.Run{"version": model.Version, "task_id": task, "phase": phase, "candidate": nil, "static": []any{},
		"budgets": map[string]any{"time_limit_s": 600, "op_limit": 50, "repair_cap": 2, "ops_used": 2, "repairs_used": 0,
			"started_at": model.NowS(), "paused_s": 0}}
}

func saveRun(t *testing.T, home record.Home, run model.Run) {
	t.Helper()
	if err := model.SaveRun(home, run); err != nil {
		t.Fatal(err)
	}
}

func collect(t *testing.T, home record.Home) limits.Data {
	t.Helper()
	data, err := limits.Collect(home)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
