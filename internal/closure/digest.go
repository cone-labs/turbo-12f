package closure

import (
	"cmp"
	"context"
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/huyle-gradion/turbo-12f/internal/metrics"
	"github.com/huyle-gradion/turbo-12f/internal/orchestrator"
	"github.com/huyle-gradion/turbo-12f/internal/record"
)

const (
	maxText  = 400
	maxItems = 40
)

// Facts is the deterministic digest of one request's runs that the closure model reads.
type Facts struct {
	Request    string       `json:"request"`
	Parts      []Part       `json:"parts"`
	SendBacks  []SendBack   `json:"send_backs"`
	Findings   []Findings   `json:"findings"`
	Blocks     []Block      `json:"blocks"`
	Questions  []Question   `json:"questions"`
	Retries    []Retry      `json:"retries"`
	ToolErrors []ToolErrors `json:"tool_errors"`
	Roles      []RoleSpend  `json:"roles"`
}

type Part struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

type SendBack struct {
	Lane string `json:"lane"`
	From string `json:"from"`
	To   string `json:"to"`
	Kind string `json:"kind"`
	Why  string `json:"why"`
}

type Findings struct {
	Lane     string   `json:"lane,omitempty"`
	Role     string   `json:"role"`
	Step     string   `json:"step"`
	Verdict  string   `json:"verdict"`
	Messages []string `json:"messages"`
}

type Block struct {
	Lane       string `json:"lane,omitempty"`
	Step       string `json:"step,omitempty"`
	Reason     string `json:"reason"`
	Resolution string `json:"resolution"`
}

type Question struct {
	Lane       string `json:"lane,omitempty"`
	Role       string `json:"role,omitempty"`
	Question   string `json:"question"`
	Answer     string `json:"answer,omitempty"`
	AnsweredBy string `json:"answered_by,omitempty"`
}

type Retry struct {
	Lane   string `json:"lane"`
	Step   string `json:"step"`
	Reason string `json:"reason"`
}

type ToolErrors struct {
	Role  string `json:"role"`
	Tool  string `json:"tool"`
	Count int    `json:"count"`
}

type RoleSpend struct {
	Role    string  `json:"role"`
	Spans   int     `json:"spans"`
	Seconds float64 `json:"seconds"`
	CostUSD float64 `json:"cost_usd"`
}

// Hard reports whether the run had trouble the report must account for.
func (f Facts) Hard() bool {
	return len(f.SendBacks)+len(f.Blocks)+len(f.Retries) > 0
}

// Digest reads the request's events, role reports and agent spans into Facts.
func Digest(h record.Home, req string) (Facts, error) {
	events, err := h.Events(req)
	if err != nil {
		return Facts{}, err
	}
	tasks, err := orchestrator.Tasks(h, req)
	if err != nil {
		return Facts{}, err
	}
	f := Facts{Request: req}
	status := map[string]string{}
	toolErrs := map[[2]string]int{}
	confirmed := false
	for i, e := range events {
		str := func(k string) string { s, _ := e.Detail[k].(string); return clip(s) }
		switch e.Type {
		case record.EvConfirmed:
			confirmed = true
		case record.EvMerged:
			status[e.Lane] = "merged"
		case record.EvLaneDone:
			status[e.Lane] = cmp.Or(status[e.Lane], "done")
		case orchestrator.EvLaneSuperseded:
			status[e.Lane] = "superseded"
		case orchestrator.EvLaneSplit:
			status[e.Lane] = "split"
		case orchestrator.EvSendBack:
			f.SendBacks = append(f.SendBacks, SendBack{Lane: e.Lane, From: str("from"), To: str("to"), Kind: str("kind"), Why: str("resume")})
		case orchestrator.EvRetried:
			f.Retries = append(f.Retries, Retry{Lane: e.Lane, Step: e.Step, Reason: str("reason")})
		case record.EvProblem, record.EvRequestBlocked:
			if _, wait := orchestrator.DependencyWait(e); wait {
				continue
			}
			f.Blocks = append(f.Blocks, Block{Lane: e.Lane, Step: e.Step, Reason: str("reason"), Resolution: resolution(events[i+1:], e.Lane)})
		case record.EvQuestion:
			if !confirmed {
				continue
			}
			q := Question{Lane: e.Lane, Role: e.Role, Question: str("question")}
			if a, ok := next(events[i+1:], e.Lane, record.EvAnswer); ok {
				text, _ := a.Detail["text"].(string)
				by, _ := a.Detail["by"].(string)
				q.Answer, q.AnsweredBy = clip(text), cmp.Or(by, "person")
			}
			f.Questions = append(f.Questions, q)
		case record.EvSession:
			var s record.Session
			if raw, err := json.Marshal(e.Detail); err == nil && json.Unmarshal(raw, &s) == nil {
				for _, t := range s.Tools {
					if t.Failed {
						toolErrs[[2]string{e.Role, t.Name}]++
					}
				}
			}
		}
	}
	for _, t := range tasks {
		f.Parts = append(f.Parts, Part{ID: t.ID, Title: clip(t.Title), Status: cmp.Or(status[t.ID], "open")})
	}
	for _, k := range slices.SortedFunc(maps.Keys(toolErrs), func(a, b [2]string) int {
		return cmp.Or(toolErrs[b]-toolErrs[a], cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1]))
	}) {
		f.ToolErrors = append(f.ToolErrors, ToolErrors{Role: k[0], Tool: k[1], Count: toolErrs[k]})
	}
	reports, err := h.Reports(req)
	if err != nil {
		return Facts{}, err
	}
	for _, r := range reports {
		if r.Verdict == record.Pass || len(r.Findings) == 0 {
			continue
		}
		msgs := make([]string, 0, len(r.Findings))
		for _, fd := range r.Findings {
			msgs = append(msgs, clip(fd.Severity+": "+fd.Message))
		}
		f.Findings = append(f.Findings, Findings{Lane: r.Lane, Role: r.Role, Step: r.Step, Verdict: string(r.Verdict), Messages: msgs})
	}
	spend, err := metrics.NewStore(h.DB).SpendRows(context.Background(), []string{req})
	if err != nil {
		return Facts{}, err
	}
	byRole := map[string]*RoleSpend{}
	for _, row := range spend[req] {
		rs := byRole[row.Role]
		if rs == nil {
			rs = &RoleSpend{Role: row.Role}
			byRole[row.Role] = rs
		}
		rs.Spans += row.Spans
		rs.Seconds += row.Seconds
		rs.CostUSD += row.CostUSD
	}
	for _, role := range slices.Sorted(maps.Keys(byRole)) {
		f.Roles = append(f.Roles, *byRole[role])
	}
	f.SendBacks, f.Findings, f.Blocks = tail(f.SendBacks), tail(f.Findings), tail(f.Blocks)
	f.Questions, f.Retries, f.ToolErrors = tail(f.Questions), tail(f.Retries), tail(f.ToolErrors)
	return f, nil
}

// resolution says how the lane got past a block, from the first lane event that moved it on.
func resolution(after []record.Event, lane string) string {
	for _, e := range after {
		if lane != "" && e.Lane != lane {
			continue
		}
		switch e.Type {
		case record.EvAnswer:
			text, _ := e.Detail["text"].(string)
			return clip("answered: " + text)
		case orchestrator.EvRetried:
			return "retried the step"
		case orchestrator.EvSendBack:
			to, _ := e.Detail["to"].(string)
			return "sent back to " + to + " to fix"
		case record.EvStepStarted:
			return "resumed: " + e.Step + " ran again"
		case orchestrator.EvLaneSuperseded:
			return "superseded by a re-plan"
		case record.EvMerged, record.EvLaneDone:
			return "the lane finished"
		}
	}
	return "not resolved"
}

func next(after []record.Event, lane, typ string) (record.Event, bool) {
	for _, e := range after {
		if e.Type == typ && (lane == "" || e.Lane == lane) {
			return e, true
		}
	}
	return record.Event{}, false
}

func clip(s string) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > maxText {
		return string(r[:maxText]) + "…"
	}
	return s
}

// tail keeps the latest maxItems entries so the prompt stays bounded.
func tail[T any](xs []T) []T {
	if len(xs) > maxItems {
		return xs[len(xs)-maxItems:]
	}
	return xs
}
