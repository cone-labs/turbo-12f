package rolecontext_test

import (
	"testing"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/omprpc"
	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

func steppingClock() func() time.Time {
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	return func() time.Time {
		now = now.Add(7 * time.Second)
		return now
	}
}

func lastReplyTrace(t *testing.T, msgs []rolecontext.Message) *rolecontext.Trace {
	t.Helper()
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].From == "factory" {
			return msgs[i].Trace
		}
	}
	t.Fatal("no factory reply")
	return nil
}

func TestAReplyKeepsTheWorkBehindItAndWhereThePlanStands(t *testing.T) {
	h := newHome(t)
	f := &fakeHarness{t: t, turns: [][]map[string]any{{args(t, turn1)}, {args(t, turn1, withMustHaves(t, turn2Musts))}}}
	f.trace = []omprpc.TraceStep{
		{Kind: omprpc.TraceThought, Seconds: 4, Text: "The bakery wants a blog."},
		{Kind: omprpc.TraceTool, Title: rolecontext.ToolName, Output: "accepted"},
	}
	opts := f.opts("omp")
	opts.Now = steppingClock()
	if _, err := rolecontext.Start(h, "r-1", request, opts); err != nil {
		t.Fatal(err)
	}
	conv, err := rolecontext.View(h, "r-1")
	if err != nil {
		t.Fatal(err)
	}
	trace := lastReplyTrace(t, conv.Messages)
	if trace == nil || trace.Worked <= 0 {
		t.Fatalf("trace %+v, want the time the agent took", trace)
	}
	if len(trace.Steps) != 2 || trace.Steps[0].Text != "The bakery wants a blog." || trace.Steps[1].Title != "Draft check" || trace.Steps[1].Output != "accepted" {
		t.Errorf("steps %+v, want the thought, then the answer under a name the reader understands", trace.Steps)
	}
	got := map[string]string{}
	for _, item := range trace.Todo {
		got[item.Text] = item.Status
	}
	want := map[string]string{
		"Goal": rolecontext.TodoDone, "Users": rolecontext.TodoActive, "Pages and what each shows": rolecontext.TodoPending,
		"Core journey": rolecontext.TodoPending, "How it looks": rolecontext.TodoPending, "What is explicitly out": rolecontext.TodoPending,
	}
	if len(trace.Todo) != len(want) {
		t.Fatalf("todo %+v, want one line for each point the plan needs", trace.Todo)
	}
	for text, status := range want {
		if got[text] != status {
			t.Errorf("%q is %q, want %q (todo %+v)", text, got[text], status, trace.Todo)
		}
	}
	if first := conv.Messages[0]; first.From != "person" || first.Trace != nil {
		t.Errorf("a person's own message carries no trace: %+v", first)
	}

	if _, err := rolecontext.Answer(h, "r-1", answerText, opts); err != nil {
		t.Fatal(err)
	}
	conv, err = rolecontext.View(h, "r-1")
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range lastReplyTrace(t, conv.Messages).Todo {
		if item.Status != rolecontext.TodoDone {
			t.Errorf("once every point is settled %q should be done, is %q", item.Text, item.Status)
		}
	}
}

func TestWhileATurnRunsItsStepsCanBeReadAndAfterwardsOnlyTheReplyHasThem(t *testing.T) {
	h := newHome(t)
	f := &fakeHarness{t: t, turns: [][]map[string]any{{args(t, turn1)}}}
	f.trace = []omprpc.TraceStep{{Kind: omprpc.TraceThought, Seconds: 2, Text: "The bakery wants a blog."}}
	var during []omprpc.TraceStep
	f.whileRunning = func(spec omprpc.Spec) {
		if spec.Trace == nil {
			t.Error("the drafting turn is not set up to report its steps")
			return
		}
		spec.Trace([]omprpc.TraceStep{{Kind: omprpc.TraceThought, Running: true}, {Kind: omprpc.TraceTool, Title: "Search", Command: "rg blog", Running: true}})
		during = rolecontext.LiveSteps(h, "r-1")
	}
	if _, err := rolecontext.Start(h, "r-1", request, f.opts("omp")); err != nil {
		t.Fatal(err)
	}
	if len(during) != 2 || !during[0].Running || during[1].Command != "rg blog" {
		t.Errorf("steps read while the turn ran: %+v", during)
	}
	if after := rolecontext.LiveSteps(h, "r-1"); len(after) != 0 {
		t.Errorf("steps left behind once the reply was saved: %+v", after)
	}
	conv, err := rolecontext.View(h, "r-1")
	if err != nil {
		t.Fatal(err)
	}
	if trace := lastReplyTrace(t, conv.Messages); len(trace.Steps) != 1 || trace.Steps[0].Running {
		t.Errorf("the reply keeps the finished steps: %+v", trace)
	}
}

func TestAFailedTurnLeavesNoLiveStepsBehind(t *testing.T) {
	h := newHome(t)
	f := &fakeHarness{t: t, failWith: "stopped"}
	f.whileRunning = func(spec omprpc.Spec) {
		spec.Trace([]omprpc.TraceStep{{Kind: omprpc.TraceThought, Running: true}})
	}
	if _, err := rolecontext.Start(h, "r-1", request, f.opts("omp")); err == nil {
		t.Fatal("the stopped turn did not fail")
	}
	if left := rolecontext.LiveSteps(h, "r-1"); len(left) != 0 {
		t.Errorf("steps left behind by a failed turn: %+v", left)
	}
}

func TestOnlyTheLatestReplyKeepsItsSteps(t *testing.T) {
	h := newHome(t)
	f := &fakeHarness{t: t, turns: [][]map[string]any{{args(t, turn1)}, {args(t, turn1, withMustHaves(t, turn2Musts))}}}
	f.trace = []omprpc.TraceStep{{Kind: omprpc.TraceThought, Seconds: 4, Text: "The bakery wants a blog."}}
	opts := f.opts("omp")
	if _, err := rolecontext.Start(h, "r-1", request, opts); err != nil {
		t.Fatal(err)
	}
	if _, err := rolecontext.Answer(h, "r-1", answerText, opts); err != nil {
		t.Fatal(err)
	}
	conv, err := rolecontext.View(h, "r-1")
	if err != nil {
		t.Fatal(err)
	}
	var replies []rolecontext.Message
	for _, m := range conv.Messages {
		if m.From == "factory" {
			replies = append(replies, m)
		}
	}
	if len(replies) != 2 {
		t.Fatalf("%d replies, want 2", len(replies))
	}
	if first := replies[0].Trace; first == nil || len(first.Steps) != 0 || len(first.Todo) == 0 {
		t.Errorf("the older reply keeps its plan but not its steps: %+v", first)
	}
	if last := replies[1].Trace; last == nil || len(last.Steps) != 1 {
		t.Errorf("the latest reply keeps its steps: %+v", last)
	}
}
