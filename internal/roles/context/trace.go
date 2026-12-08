package rolecontext

import (
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/omprpc"
	"github.com/huyle-gradion/turbo-12f/internal/spec"
)

// Trace is the work behind one factory reply: what it thought, which tools it
// ran and the checklist it kept. It is optional and only shown to the reader.
type Trace struct {
	Worked int         `json:"worked,omitempty"` // seconds spent before the reply
	Todo   []TodoItem  `json:"todo,omitempty"`
	Steps  []TraceStep `json:"steps,omitempty"`
}

type TraceStep = omprpc.TraceStep

const (
	TraceThought = omprpc.TraceThought
	TraceTool    = omprpc.TraceTool

	TodoDone    = "done"
	TodoActive  = "active"
	TodoPending = "pending"
)

type TodoItem struct {
	Text   string `json:"text"`
	Status string `json:"status"` // done, active or pending
}

const answerStepTitle = "Draft check"

// traceOf is the work behind a reply: what the agent's session did, how long it took, and where the plan stands.
func traceOf(outcome omprpc.Outcome, mustHaves spec.MustHaves, worked time.Duration) *Trace {
	return &Trace{Worked: omprpc.Seconds(worked), Todo: planTodo(mustHaves), Steps: namedSteps(outcome.Trace)}
}

// namedSteps gives the answer tool the name the reader sees; the live view and the saved reply share it.
func namedSteps(steps []TraceStep) []TraceStep {
	out := make([]TraceStep, len(steps))
	for i, step := range steps {
		if step.Kind == TraceTool && step.Title == ToolName {
			step.Title = answerStepTitle
		}
		out[i] = step
	}
	return out
}

// planTodo is the checklist of what a plan needs, as far as the person has settled it: the settled points are done
// and the first open one is the one in hand.
func planTodo(mustHaves spec.MustHaves) []TodoItem {
	items := make([]TodoItem, 0, len(spec.MustHaveKeys))
	active := false
	for _, key := range spec.MustHaveKeys {
		item := TodoItem{Text: spec.MustHaveLabels[key], Status: TodoDone}
		if !mustHaves.Get(key).Given() {
			item.Status = TodoPending
			if !active {
				item.Status, active = TodoActive, true
			}
		}
		items = append(items, item)
	}
	return items
}
