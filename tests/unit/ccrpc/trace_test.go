package ccrpc_test

import (
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/omprpc"
)

func (p *fake) toolUse(id string) {
	p.emit(obj{"type": "assistant", "message": obj{"id": "m" + id, "role": "assistant", "content": []any{
		obj{"type": "tool_use", "id": id, "name": "mcp__t12__done", "input": obj{}}}}})
}

func (p *fake) toolResult(id, text string, isError bool) {
	p.emit(obj{"type": "user", "message": obj{"role": "user", "content": []any{
		obj{"type": "tool_result", "tool_use_id": id, "content": text, "is_error": isError}}}})
}

func TestARefusedAnswerShowsTheReasonThenTheAcceptedOne(t *testing.T) {
	t.Parallel()
	var live [][]omprpc.TraceStep
	out, _ := run(t, func(p *fake) {
		p.start()
		p.toolUse("a")
		p.call(obj{"wrong": 1})
		p.toolResult("a", "unexpected argument: wrong", true)
		p.toolUse("b")
		p.call(obj{"x": 1})
		p.rest()
	}, func(s *omprpc.Spec) { s.Trace = func(steps []omprpc.TraceStep) { live = append(live, steps) } })
	if out.Status != omprpc.StatusAccepted {
		t.Fatalf("outcome %s %q", out.Status, out.Detail)
	}
	if len(out.Trace) != 2 {
		t.Fatalf("%d steps, want the refused and the accepted answer: %+v", len(out.Trace), out.Trace)
	}
	if s := out.Trace[0]; !s.Failed || s.Running || s.Output != "unexpected argument: wrong" {
		t.Errorf("refused answer: %+v", s)
	}
	if s := out.Trace[1]; s.Failed || s.Running || s.Output != "accepted" {
		t.Errorf("accepted answer: %+v", s)
	}
	if last := live[len(live)-1]; len(last) != 2 || last[0].Running || last[1].Running {
		t.Errorf("the live view still shows a step running after the answer: %+v", last)
	}
}
