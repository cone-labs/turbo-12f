package omprpc_test

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/omprpc"
)

func traced(t *testing.T, mode string, env map[string]string) omprpc.Outcome {
	t.Helper()
	o := defaults()
	o.mode, o.tick, o.timeout, o.env = mode, time.Second, time.Hour, env
	o.steps = []map[string]any{step(map[string]any{"x": 1})}
	return newRig(t).run(o)
}

func TestTheTraceKeepsThoughtsAndToolCallsInTheOrderTheyHappened(t *testing.T) {
	t.Parallel()
	out := traced(t, "", map[string]string{
		"FAKE_OMP_THINKING": `[{"text":"A cake order needs a daily limit."},{"text":"Seen only in the finished message.","stream":false}]`,
		"FAKE_OMP_TOOLS": `[{"start":"a","tool":"bash","args":{"command":"rg basket src"}},{"end":"a","output":"src/cart.tsx:3"},` +
			`{"start":"b","tool":"read","args":{"path":"menu.md"}},{"end":"b","error":true,"output":"no such file"}]`,
	})
	if out.Status != omprpc.StatusAccepted {
		t.Fatalf("outcome %s: %s", out.Status, out.Detail)
	}
	steps := out.Trace
	if len(steps) != 5 {
		t.Fatalf("%d steps, want 2 thoughts, 2 tool calls and the answer: %+v", len(steps), steps)
	}
	if s := steps[0]; s.Kind != omprpc.TraceThought || s.Text != "A cake order needs a daily limit." || s.Seconds <= 0 {
		t.Errorf("a streamed thought is timed from its start to its end: %+v", s)
	}
	if s := steps[1]; s.Kind != omprpc.TraceThought || s.Text != "Seen only in the finished message." || s.Seconds != 0 {
		t.Errorf("a thought only in the finished message is kept, untimed: %+v", s)
	}
	if s := steps[2]; s.Kind != omprpc.TraceTool || s.Command != "rg basket src" || s.Output != "src/cart.tsx:3" || s.Failed {
		t.Errorf("a shell call shows its command line and answer: %+v", s)
	}
	if s := steps[3]; s.Command != `read {"path":"menu.md"}` || s.Output != "no such file" || !s.Failed {
		t.Errorf("another tool shows its arguments, and a failure is marked: %+v", s)
	}
	if s := steps[4]; s.Title != "done" || s.Command != "" || s.Output != "accepted" || s.Failed {
		t.Errorf("the answer tool shows what the factory said, not the draft it was given: %+v", s)
	}
}

func TestARefusedAnswerShowsTheReasonThenTheAcceptedOne(t *testing.T) {
	t.Parallel()
	out := traced(t, "bad-then-good", nil)
	if len(out.Trace) != 2 {
		t.Fatalf("%d steps, want the refused and the accepted answer: %+v", len(out.Trace), out.Trace)
	}
	if s := out.Trace[0]; !s.Failed || s.Output != "unexpected argument: wrong" {
		t.Errorf("refused answer: %+v", s)
	}
	if s := out.Trace[1]; s.Failed || s.Output != "accepted" {
		t.Errorf("accepted answer: %+v", s)
	}
}

func TestALongToolOutputIsCutNotKeptWhole(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("é", 6000)
	out := traced(t, "", map[string]string{
		"FAKE_OMP_TOOLS": `[{"start":"a","tool":"bash","args":{"command":"cat big"}},{"end":"a","output":"` + long + `"}]`,
	})
	got := out.Trace[0].Output
	if !strings.HasSuffix(got, "…") || len(got) > 4100 || strings.ContainsRune(strings.TrimSuffix(got, "…"), '\uFFFD') {
		t.Errorf("output is %d bytes and ends %q, want it cut cleanly near 4000", len(got), got[max(0, len(got)-6):])
	}
}

func TestASessionThatDidNothingBesideAnsweringTracesOnlyTheAnswer(t *testing.T) {
	t.Parallel()
	out := traced(t, "", nil)
	if len(out.Trace) != 1 || out.Trace[0].Title != "done" {
		t.Errorf("trace %+v, want only the answer", out.Trace)
	}
}

func TestARecorderShowsWhatIsRunningAndKeepsOnlyWhatFinished(t *testing.T) {
	t.Parallel()
	var seen [][]omprpc.TraceStep
	r := omprpc.Recorder{Notify: func(steps []omprpc.TraceStep) { seen = append(seen, steps) }}

	r.ThoughtStart("a")
	if got := seen[len(seen)-1]; len(got) != 1 || !got[0].Running || got[0].Kind != omprpc.TraceThought {
		t.Fatalf("a thought being thought shows as running: %+v", got)
	}
	r.ToolStart("t", "Search", "rg x")
	r.ThoughtEnd("a", 3, "Plan it")
	r.ToolEnd("t", "Search", "found", false)
	r.ThoughtStart("b")

	if got := seen[len(seen)-1]; len(got) != 3 || !got[2].Running || got[0].Running || got[1].Running {
		t.Errorf("only the thought still being thought is running: %+v", got)
	}
	final := r.Steps()
	if len(final) != 2 || final[0].Text != "Plan it" || final[1].Output != "found" {
		t.Fatalf("the finished record is the two finished steps: %+v", final)
	}
	for _, s := range final {
		if s.Running {
			t.Errorf("a finished record has nothing running: %+v", s)
		}
	}
}

func TestEachStepIsSentWhileTheSessionRunsAndTheLastSendIsTheFinishedRecord(t *testing.T) {
	t.Parallel()
	var seen [][]omprpc.TraceStep
	o := defaults()
	o.tick, o.timeout = time.Second, time.Hour
	o.steps = []map[string]any{step(map[string]any{"x": 1})}
	o.env = map[string]string{
		"FAKE_OMP_THINKING": `[{"text":"A cake order needs a daily limit."}]`,
		"FAKE_OMP_TOOLS":    `[{"start":"a","tool":"bash","args":{"command":"rg basket src"}},{"end":"a","output":"src/cart.tsx:3"}]`,
	}
	o.trace = func(steps []omprpc.TraceStep) { seen = append(seen, steps) }
	out := newRig(t).run(o)

	sawThinking, sawRunningTool := false, false
	for _, steps := range seen {
		for _, s := range steps {
			sawThinking = sawThinking || (s.Kind == omprpc.TraceThought && s.Running)
			sawRunningTool = sawRunningTool || (s.Kind == omprpc.TraceTool && s.Running && s.Command == "rg basket src" && s.Output == "")
		}
	}
	if !sawThinking || !sawRunningTool {
		t.Errorf("a reader following live sees the thought and the command while they run (thinking %t, command %t) in %+v", sawThinking, sawRunningTool, seen)
	}
	if len(seen) == 0 || !reflect.DeepEqual(seen[len(seen)-1], out.Trace) {
		t.Errorf("the last send %+v is not the finished record %+v", seen[len(seen)-1], out.Trace)
	}
}
