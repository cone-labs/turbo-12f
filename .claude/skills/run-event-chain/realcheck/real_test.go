package realcheck

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/cli"
	"github.com/huyle-gradion/turbo-12f/internal/model"
	"github.com/huyle-gradion/turbo-12f/internal/store"
	"github.com/huyle-gradion/turbo-12f/tests/support/lanestate"
)

var rounds = envInt("RUN_EVENT_CHAIN_ROUNDS", 30)

func envInt(key string, fallback int) int {
	var n int
	if _, err := fmt.Sscan(os.Getenv(key), &n); err != nil || n < 1 {
		return fallback
	}
	return n
}

func fixture(t *testing.T, units ...string) (home string, run model.Run) {
	t.Helper()
	home = lanestate.Home(t)
	run = lanestate.Run(t)
	for _, u := range units {
		lane := lanestate.Lane(home, run, u, "active", nil)
		lanestate.Save(t, home, lane)
		model.SyncLaneRow(run, lane)
	}
	if err := model.SaveRun(home, run); err != nil {
		t.Fatal(err)
	}
	if _, err := model.AppendEvent(home, run, "prepared", nil); err != nil {
		t.Fatal(err)
	}
	return home, run
}

func t12(home string, args ...string) (int, string) {
	var out, errOut bytes.Buffer
	full := append(append([]string{}, args[0]), "--home", home, "--task-id", lanestate.Task)
	full = append(full, args[1:]...)
	code := cli.Main(full, &out, &errOut, cli.Deps{})
	return code, errOut.String()
}

func verifyNow(home string) ([]string, error) {
	var problems []string
	err := model.WithRunLock(home, lanestate.Task, func() error {
		run, err := model.LoadRun(home, lanestate.Task)
		if err != nil {
			return err
		}
		problems = model.VerifyChain(home, run)
		return nil
	})
	return problems, err
}

func serialWrite(home string, n int) (bool, error) {
	err := model.WithRunLock(home, lanestate.Task, func() error {
		run, err := model.LoadRun(home, lanestate.Task)
		if err != nil {
			return err
		}
		run["probes"] = []any{map[string]any{"name": fmt.Sprint("p", n), "passed": true}}
		if err := model.SaveRun(home, run); err != nil {
			return err
		}
		_, err = model.AppendEvent(home, run, "probed", map[string]any{"n": n})
		return err
	})
	return err == nil, err
}

func canonical(t *testing.T, v any) string {
	t.Helper()
	b, err := store.Canonical(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestChainSurvivesConcurrentLaneAndRunCommands(t *testing.T) {
	units := []string{"U1", "U2", "U3"}
	for round := range rounds {
		home, _ := fixture(t, units...)
		var wg sync.WaitGroup
		var mu sync.Mutex
		succeeded := 0
		ok := func() { mu.Lock(); succeeded++; mu.Unlock() }
		var verifyProblems []string
		stop := make(chan struct{})
		verifierDone := make(chan struct{})
		go func() {
			defer close(verifierDone)
			for {
				select {
				case <-stop:
					return
				default:
					time.Sleep(time.Millisecond)
				}
				if problems, err := verifyNow(home); err == nil && len(problems) > 0 {
					mu.Lock()
					verifyProblems = append(verifyProblems, problems...)
					mu.Unlock()
				}
			}
		}()
		for _, u := range units {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range 3 {
					if code, _ := t12(home, "escalate", "--unit", u, "--question", fmt.Sprint("q", i)); code == 0 {
						ok()
					}
				}
			}()
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 2 {
				if done, _ := serialWrite(home, i); done {
					ok()
				}
			}
		}()
		if round%3 == 0 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				time.Sleep(time.Duration(round%5) * time.Millisecond)
				if code, _ := t12(home, "pause", "--reason", "stress"); code == 0 {
					ok()
				}
			}()
		}
		wg.Wait()
		close(stop)
		<-verifierDone

		run, err := model.LoadRun(home, lanestate.Task)
		if err != nil {
			t.Fatal(err)
		}
		if problems := model.VerifyChain(home, run); len(problems) > 0 {
			t.Fatalf("round %d: the event log is not one intact chain: %q", round, problems)
		}
		if len(verifyProblems) > 0 {
			t.Fatalf("round %d: `verify` reported a problem while commands were running: %q", round, verifyProblems)
		}
		events, err := model.ReadEvents(model.EventsPath(home, lanestate.Task), lanestate.Task)
		if err != nil {
			t.Fatal(err)
		}
		if want := 1 + succeeded; len(events) != want {
			t.Fatalf("round %d: %d events in the log, want %d (the prepared event and one per command that succeeded)", round, len(events), want)
		}
		rows := map[string]any{}
		for _, entry := range model.List(run["lanes"]) {
			rows[model.Str(model.Obj(entry)["unit"])] = entry
		}
		for _, u := range units {
			lane, err := model.LoadLane(home, lanestate.Task, u)
			if err != nil {
				t.Fatal(err)
			}
			if got, want := canonical(t, rows[u]), canonical(t, model.LaneRow(lane)); got != want {
				t.Fatalf("round %d: lane %s: the run record's row is %s, the lane's own record gives %s (an update was lost)", round, u, got, want)
			}
		}
	}
}

func TestChainLaneEventNotRecordedAfterPause(t *testing.T) {
	home, _ := fixture(t, "U1")
	before, err := model.LoadLane(home, lanestate.Task, "U1")
	if err != nil {
		t.Fatal(err)
	}
	want := canonical(t, before)
	started, proceed, held := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		held <- model.WithRunLock(home, lanestate.Task, func() error {
			close(started)
			<-proceed
			run, err := model.LoadRun(home, lanestate.Task)
			if err != nil {
				return err
			}
			if err := model.Transition(run, "paused"); err != nil {
				return err
			}
			if err := model.SaveRun(home, run); err != nil {
				return err
			}
			_, err = model.AppendEvent(home, run, "paused", map[string]any{"reason": "operator"})
			return err
		})
	}()
	<-started
	type result struct {
		code int
		msg  string
	}
	lane := make(chan result, 1)
	go func() {
		code, msg := t12(home, "escalate", "--unit", "U1", "--question", "late")
		lane <- result{code, msg}
	}()
	time.Sleep(500 * time.Millisecond) // long enough for escalate to pass its phase check and block on the run lock
	close(proceed)
	if err := <-held; err != nil {
		t.Fatal(err)
	}
	res := <-lane
	events, err := model.ReadEvents(model.EventsPath(home, lanestate.Task), lanestate.Task)
	if err != nil {
		t.Fatal(err)
	}
	var types []string
	for _, e := range events {
		types = append(types, model.Str(e["type"]))
	}
	halted := false
	for _, typ := range types {
		if halted && typ == "human-contact" {
			t.Fatalf("F1: a lane's result was recorded after the run was paused: events %s; escalate exited %d %q",
				strings.Join(types, " -> "), res.code, strings.TrimSpace(res.msg))
		}
		halted = halted || typ == "paused"
	}
	if res.code == 0 {
		t.Fatalf("F1: escalate reported success on a run paused under it: events %s", strings.Join(types, " -> "))
	}
	after, err := model.LoadLane(home, lanestate.Task, "U1")
	if err != nil {
		t.Fatal(err)
	}
	if got := canonical(t, after); got != want {
		t.Fatalf("F1: the lane record changed although nothing was recorded: %s, was %s", got, want)
	}
}

func TestFindingConcurrentRejectionsForkTheArchivedLog(t *testing.T) {
	units := []string{"U1", "U2", "U3", "U4", "U5", "U6"}
	for round := range rounds {
		home, run := fixture(t, units...)
		run["run_id"] = "new-run"
		if err := model.SaveRun(home, run); err != nil {
			t.Fatal(err)
		}
		old := model.Clone(run)
		old["run_id"] = "old-run"
		archived := model.EventsPath(home, lanestate.Task+".superseded-1")
		if err := store.SaveJSON(model.RunPath(home, lanestate.Task+".superseded-1"), old); err != nil {
			t.Fatal(err)
		}
		if _, err := model.AppendEventTo(archived, old, "prepared", nil); err != nil {
			t.Fatal(err)
		}
		var wg sync.WaitGroup
		for _, u := range units {
			wg.Add(1)
			go func() {
				defer wg.Done()
				t12(home, "act", "--unit", u, "--role", "red", "--session", "s", "--input", "x.json", "--run-id", "old-run")
			}()
		}
		wg.Wait()

		copyHome := lanestate.Home(t)
		data, err := os.ReadFile(archived)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(model.EventsPath(copyHome, lanestate.Task), data, 0o600); err != nil {
			t.Fatal(err)
		}
		if problems := model.VerifyChain(copyHome, old); len(problems) > 0 {
			t.Fatalf("FINDING F3: round %d: %d concurrent rejections left the superseded run's archived log broken: %q", round, len(units), problems)
		}
	}
}
