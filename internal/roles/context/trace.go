package rolecontext

import (
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/omprpc"
	"github.com/huyle-gradion/turbo-12f/internal/spec"
)

type Trace struct {
	Worked int         `json:"worked,omitempty"`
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
	Status string `json:"status"`
}

const answerStepTitle = "Draft check"

func traceOf(outcome omprpc.Outcome, mustHaves spec.MustHaves, worked time.Duration) *Trace {
	return &Trace{Worked: omprpc.Seconds(worked), Todo: planTodo(mustHaves), Steps: namedSteps(outcome.Trace)}
}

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
