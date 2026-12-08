package omprpc

import (
	"encoding/json"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	TraceThought = "thought"
	TraceTool    = "tool"
)

type TraceStep struct {
	Kind    string `json:"kind"`
	Seconds int    `json:"seconds,omitempty"`
	Text    string `json:"text,omitempty"`
	Title   string `json:"title,omitempty"`
	Command string `json:"command,omitempty"`
	Output  string `json:"output,omitempty"`
	Failed  bool   `json:"failed,omitempty"`
	Running bool   `json:"running,omitempty"`
}

const (
	maxTraceSteps  = 60
	maxThoughtText = 4000
	maxCommandText = 1000
	maxOutputText  = 4000
)

type Recorder struct {
	Notify func([]TraceStep)

	steps    []TraceStep
	open     map[string]int
	closed   map[string]bool
	thinking map[string]int
}

func (r *Recorder) full() bool { return len(r.steps) >= maxTraceSteps }

func (r *Recorder) changed() {
	if r.Notify != nil {
		r.Notify(r.snapshot(true))
	}
}

func (r *Recorder) ThoughtStart(key string) {
	if r.full() {
		return
	}
	if r.thinking == nil {
		r.thinking = map[string]int{}
	}
	if _, seen := r.thinking[key]; seen {
		return
	}
	r.thinking[key] = len(r.steps)
	r.steps = append(r.steps, TraceStep{Kind: TraceThought, Running: true})
	r.changed()
}

func (r *Recorder) ThoughtEnd(key string, seconds int, text string) {
	i, ok := r.thinking[key]
	if !ok {
		r.Thought(seconds, text)
		return
	}
	r.steps[i].Running = false
	r.steps[i].Seconds = max(seconds, 0)
	r.steps[i].Text = clip(strings.TrimSpace(text), maxThoughtText)
	r.changed()
}

func (r *Recorder) Thought(seconds int, text string) {
	text = strings.TrimSpace(text)
	if text == "" || r.full() {
		return
	}
	r.steps = append(r.steps, TraceStep{Kind: TraceThought, Seconds: max(seconds, 0), Text: clip(text, maxThoughtText)})
	r.changed()
}

func (r *Recorder) ToolStart(id, title, command string) {
	_, opened := r.open[id]
	if id != "" && (opened || r.closed[id]) || r.full() {
		return
	}
	if r.open == nil {
		r.open = map[string]int{}
	}
	if id != "" {
		r.open[id] = len(r.steps)
	}
	r.steps = append(r.steps, TraceStep{Kind: TraceTool, Title: clip(title, 200), Command: clip(strings.TrimSpace(command), maxCommandText), Running: true})
	r.changed()
}

func (r *Recorder) ToolEnd(id, title, output string, failed bool) {
	if id != "" {
		if r.closed[id] {
			return
		}
		if r.closed == nil {
			r.closed = map[string]bool{}
		}
		r.closed[id] = true
	}
	i, ok := r.open[id]
	if !ok {
		if r.full() {
			return
		}
		r.steps = append(r.steps, TraceStep{Kind: TraceTool, Title: clip(title, 200)})
		i = len(r.steps) - 1
	}
	delete(r.open, id)
	r.steps[i].Running = false
	r.steps[i].Output = clip(strings.TrimSpace(output), maxOutputText)
	r.steps[i].Failed = failed
	r.changed()
}

func (r *Recorder) Steps() []TraceStep { return r.snapshot(false) }

func (r *Recorder) snapshot(live bool) []TraceStep {
	if r.steps == nil {
		return nil
	}
	out := make([]TraceStep, 0, len(r.steps))
	for _, s := range r.steps {
		if s.Kind == TraceThought && s.Text == "" && (!live || !s.Running) {
			continue
		}
		if !live {
			s.Running = false
		}
		out = append(out, s)
	}
	return slices.Clip(out)
}

func clip(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	cut := limit
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "…"
}

func CommandOf(tool string, args map[string]any) string {
	if len(args) == 0 {
		return ""
	}
	for _, key := range []string{"command", "cmd", "CommandLine"} {
		if line, ok := args[key].(string); ok && strings.TrimSpace(line) != "" {
			return line
		}
	}
	raw, err := json.Marshal(args)
	if err != nil {
		return tool
	}
	return tool + " " + string(raw)
}

func Seconds(d time.Duration) int { return int(d.Round(time.Second) / time.Second) }
