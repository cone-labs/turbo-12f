// Package closure runs the retro after a run: it digests what happened, asks one model call
// for lessons, stores the report and saves the proposed project rules.
package closure

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/agyrpc"
	"github.com/huyle-gradion/turbo-12f/internal/db"
	"github.com/huyle-gradion/turbo-12f/internal/omprpc"
	"github.com/huyle-gradion/turbo-12f/internal/project"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/rules"
	"github.com/huyle-gradion/turbo-12f/internal/schema"
	"github.com/huyle-gradion/turbo-12f/internal/workersession"
)

const (
	DocKind   = "closure"
	EvClosure = "closure"
	Role      = "closure"
	ToolName  = "closure_report"
	By        = "factory:closure"

	maxList    = 10
	maxRules   = 5
	timeout    = 5 * time.Minute
	modelTurns = 4
)

type Failure struct {
	What        string `json:"what"`
	HowOvercome string `json:"how_overcome"`
}

type Item struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// Answer is what the model returns through the closure_report tool.
type Answer struct {
	Summary        string    `json:"summary"`
	WentWell       []string  `json:"went_well"`
	Failures       []Failure `json:"failures"`
	Improvements   []string  `json:"improvements"`
	ProjectRules   []Item    `json:"project_rules"`
	FactoryLessons []Item    `json:"factory_lessons"`
}

// Report is the stored closure doc (kind closure, key = request id).
type Report struct {
	Answer
	Request   string `json:"request"`
	Project   string `json:"project,omitempty"`
	Harness   string `json:"harness"`
	Model     string `json:"model,omitempty"`
	CreatedAt string `json:"created_at"`
}

type Options struct {
	// Project names the request's project; empty reads it from the conversation.
	Project                  string
	Harness, Model, Thinking string
	// Session replaces the model harness (tests).
	Session func(omprpc.Spec) omprpc.Outcome
	Now     func() time.Time
}

func (o Options) now() time.Time {
	if o.Now != nil {
		return o.Now()
	}
	return time.Now()
}

func (o Options) role() project.RoleModel {
	if o.Harness == "" {
		return project.NormalizeRoleModel(project.HostRoleModel())
	}
	return project.NormalizeRoleModel(project.RoleModel{Harness: o.Harness, Model: o.Model, Thinking: o.Thinking})
}

// Result is what one closure run produced.
type Result struct {
	Report     Report
	RulesAdded []rules.Rule
}

// Run digests the request, asks the model for the retro, stores the report, saves new
// project rules and appends the closure event. Rerunning replaces the report; rules dedupe.
func Run(h record.Home, req string, o Options) (Result, error) {
	ctx := context.Background()
	facts, err := Digest(h, req)
	if err != nil {
		return Result{}, fmt.Errorf("closure digest: %w", err)
	}
	proj := o.Project
	if proj == "" {
		proj = h.ConversationProject(req)
	}
	var known []rules.Rule
	if proj != "" {
		if known, err = allRules(ctx, h.DB, proj); err != nil {
			return Result{}, err
		}
	}
	rm := o.role()
	started := o.now()
	var got *Answer
	spec := omprpc.Spec{
		SystemPrompt: systemPrompt, Prompt: prompt(facts, known), MaxTurns: modelTurns, Timeout: timeout, MaxRejections: omprpc.DefaultMaxRejections,
		HostTools: []map[string]any{{"name": ToolName, "label": ToolName, "description": "Send the closure report. Call it once.", "parameters": argsSchema()}},
		OnCall: func(tool string, args map[string]any) (bool, string, bool) {
			a, problem := checkAnswer(tool, args, facts)
			if problem != "" {
				return false, problem, false
			}
			got = a
			return true, "stored", true
		},
	}
	out, err := session(&spec, o, rm, req)
	if err != nil {
		return Result{}, err
	}
	if err := h.SessionDone(req, "", Role, Role, omprpc.SessionOf(Role+"-"+req, rm.Harness, rm.Model, started, o.now(), out)); err != nil {
		return Result{}, err
	}
	if got == nil {
		return Result{}, fmt.Errorf("closure: the session ended %s without a report: %s", out.Status, out.Detail)
	}
	rep := Report{Answer: *got, Request: req, Project: proj, Harness: rm.Harness, Model: rm.Model, CreatedAt: o.now().UTC().Format(time.RFC3339)}
	if _, err := h.DB.PutDoc(ctx, DocKind, req, rep, db.Any); err != nil {
		return Result{}, err
	}
	added, err := saveRules(ctx, h.DB, proj, req, rep.ProjectRules, known, o.now())
	if err != nil {
		return Result{}, err
	}
	if _, err := h.Append(req, record.Event{Role: Role, Step: Role, Type: EvClosure, Detail: map[string]any{
		"summary": rep.Summary, "failures": len(rep.Failures), "project_rules": len(rep.ProjectRules),
		"rules_added": len(added), "factory_lessons": len(rep.FactoryLessons),
	}}); err != nil {
		return Result{}, err
	}
	return Result{Report: rep, RulesAdded: added}, nil
}

// Load returns the stored report of req; ok is false when closure never ran.
func Load(ctx context.Context, c *db.Client, req string) (Report, bool, error) {
	doc, err := c.GetDoc(ctx, DocKind, req)
	if errors.Is(err, db.ErrNotFound) {
		return Report{}, false, nil
	}
	if err != nil {
		return Report{}, false, err
	}
	var r Report
	if err := doc.Decode(&r); err != nil {
		return Report{}, false, err
	}
	return r, true, nil
}

// NormalTitle is the dedupe key of a rule title.
func NormalTitle(t string) string {
	return strings.TrimRight(strings.Join(strings.Fields(strings.ToLower(t)), " "), ".!")
}

func allRules(ctx context.Context, c *db.Client, proj string) ([]rules.Rule, error) {
	out, err := rules.List(ctx, c, rules.ScopeProject, proj)
	if err != nil {
		return nil, err
	}
	team, err := rules.TeamOf(c, proj)
	if err != nil || team == "" {
		return out, err
	}
	teamRules, err := rules.List(ctx, c, rules.ScopeTeam, team)
	return append(out, teamRules...), err
}

func saveRules(ctx context.Context, c *db.Client, proj, req string, items []Item, known []rules.Rule, now time.Time) ([]rules.Rule, error) {
	if proj == "" {
		return nil, nil
	}
	seen := map[string]bool{}
	for _, r := range known {
		seen[NormalTitle(r.Title)] = true
	}
	ts := now.UTC().Format(time.RFC3339)
	var added []rules.Rule
	for _, it := range items {
		key := NormalTitle(it.Title)
		if seen[key] {
			continue
		}
		seen[key] = true
		id, err := rules.NewID()
		if err != nil {
			return nil, err
		}
		r := rules.Rule{ID: id, Scope: rules.ScopeProject, ScopeID: proj, Title: it.Title, Description: it.Description,
			Severity: rules.SeverityAdvisory, Enabled: true, SourceProposal: "closure:" + req,
			CreatedBy: By, UpdatedBy: By, CreatedAt: ts, UpdatedAt: ts}
		if _, err := rules.Put(ctx, c, r, db.Absent); err != nil {
			return nil, err
		}
		added = append(added, r)
	}
	return added, nil
}

func session(spec *omprpc.Spec, o Options, rm project.RoleModel, req string) (omprpc.Outcome, error) {
	scratch, err := os.MkdirTemp("", "t12-closure-")
	if err != nil {
		return omprpc.Outcome{}, err
	}
	defer os.RemoveAll(scratch)
	spec.Dir = filepath.Join(scratch, "ws")
	spec.Transcript = filepath.Join(scratch, "transcript.jsonl")
	if err := os.MkdirAll(spec.Dir, 0o700); err != nil {
		return omprpc.Outcome{}, err
	}
	if o.Session != nil {
		return o.Session(*spec), nil
	}
	policy, err := json.Marshal(map[string]any{"writable": []string{}, "no_tests": true, "test_commands": [][]string{}, "confine": true, "bash": "deny", "allowed_tools": []string{ToolName}})
	if err != nil {
		return omprpc.Outcome{}, err
	}
	guard := filepath.Join(scratch, "guard.json")
	if err := os.WriteFile(guard, policy, 0o600); err != nil {
		return omprpc.Outcome{}, err
	}
	args := argsSchema()
	prep, err := workersession.Prepare(spec, workersession.Config{
		Role: Role, Harness: rm.Harness, Model: rm.Model, Thinking: rm.Thinking, ScratchDir: scratch,
		ReadOnlyPrompt: true, WorkerPrompt: systemPrompt,
		AgyFinishNote: fmt.Sprintf("\n\nCall `finish` with `{\"tool\": %q, \"args\": {...}}`.\n", ToolName),
		AgySchema:     schema.Object(map[string]any{"tool": schema.Enum(ToolName), "args": args}, "tool", "args"),
		AgySettings:   agyrpc.Settings(nil, nil),
		HostTools:     spec.HostTools,
		Env: map[string]string{"T12_TASK_ID": req, "T12_ROLE": Role, "T12_ROLE_KIND": Role, "T12_SESSION": Role + "-" + filepath.Base(scratch),
			"T12_WORKTREE": spec.Dir, "T12_GUARD_POLICY": guard},
		OmpProfile: omprpc.HostProfile(), Timeout: spec.Timeout,
	})
	if err != nil {
		return omprpc.Outcome{}, err
	}
	defer prep.Finish()
	return prep.Run(*spec), nil
}
