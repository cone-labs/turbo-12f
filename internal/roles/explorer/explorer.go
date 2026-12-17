package explorer

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	factory "github.com/cone-labs/turbo-12f/assets"
	"github.com/cone-labs/turbo-12f/internal/gitio"
	"github.com/cone-labs/turbo-12f/internal/readonlysession"
	"github.com/cone-labs/turbo-12f/internal/record"
	"github.com/cone-labs/turbo-12f/internal/runner"
	"github.com/cone-labs/turbo-12f/internal/schema"
	"github.com/cone-labs/turbo-12f/internal/served"
	"github.com/cone-labs/turbo-12f/internal/spec"
	"github.com/cone-labs/turbo-12f/internal/store"
)

const (
	PromptFile = "prompts/qc-explorer.md"
	Tool       = "explore_report"
	Timeout    = 15 * time.Minute
	MaxCostUSD = 4 * readonlysession.DefaultMaxCostUSD
)

type Input struct {
	Home          record.Home
	Request, Lane string
	Worktree      string
	Serve         []string
	ServeURL      string
	Image         string
	Scenarios     []spec.Scenario
	Brief         string
	Screens       []spec.Term
	ScreenRefs    []spec.ScreenRef
	Agent         *readonlysession.Options
	TestCommands  [][]string
	Exec          func(runner.Spec) (runner.Observation, error)
	CageExec      func(script string) (string, error)
}

type Result struct {
	Verdict  record.Verdict
	Findings []record.Finding
	Report   record.Ref
}

type finding struct {
	Title      string   `json:"title"`
	Scenario   string   `json:"scenario"`
	Steps      []string `json:"steps"`
	Recipe     string   `json:"recipe"`
	Expect     string   `json:"expect"`
	Shot       string   `json:"shot"`
	Severity   string   `json:"severity"`
	Rubric     string   `json:"rubric,omitempty"`
	BriefQuote string   `json:"brief_quote,omitempty"`
	factory    bool
	probe      string
}

type answer struct {
	Findings []finding `json:"findings"`
	Explored []string  `json:"explored"`
}

var rubrics = []string{"identity", "hierarchy", "completeness", "responsive", "consistency"}

const minQuoteWords = 4

func BriefOf(design string, glossary []spec.Term) (string, []spec.Term) {
	if !spec.ParseVisualBrief(design).Complete() {
		return "", nil
	}
	var screens []spec.Term
	for _, t := range glossary {
		if t.Screen != "" {
			screens = append(screens, t)
		}
	}
	return strings.TrimSpace(design), screens
}

func JoinBriefs(briefs []string, screens []spec.Term) (string, []spec.Term) {
	var parts []string
	for _, b := range briefs {
		if b != "" && !slices.Contains(parts, b) {
			parts = append(parts, b)
		}
	}
	var out []spec.Term
	for _, t := range screens {
		if !slices.Contains(out, t) {
			out = append(out, t)
		}
	}
	return strings.Join(parts, "\n\n---\n\n"), out
}

var shotRe = regexp.MustCompile(`^[a-z0-9-]+\.png$`)

func args() schema.S {
	return schema.Object(map[string]any{
		"findings": schema.Array(schema.Object(map[string]any{
			"title":       schema.Text(),
			"scenario":    schema.Described(schema.Text(), "the SRS scenario id the app breaks, or none"),
			"steps":       schema.Described(schema.NonEmptyArray(schema.Text()), "what a person does to see it, one step each"),
			"recipe":      schema.Described(schema.Text(), `a sh script against "$APP" that shows the problem from a fresh start and saves a screen shot as "$SHOTS/<shot>"`),
			"expect":      schema.Described(schema.Text(), "text the recipe prints only when the problem is there"),
			"shot":        schema.Described(schema.Text(), "the screen shot's file name, like broken-form.png"),
			"severity":    schema.Enum("blocking", "should-fix"),
			"rubric":      schema.Described(schema.Enum(append([]string{"none"}, rubrics...)...), "the visual rubric item the screen fails against the visual brief, or none for a problem that is not about the look"),
			"brief_quote": schema.Described(schema.String(), fmt.Sprintf("for a visual rubric item: the sentence of visual_brief the screen contradicts or leaves unmet, copied word for word, at least %d words", minQuoteWords)),
		}, "title", "scenario", "steps", "recipe", "expect", "shot", "severity"), 0),
		"explored": schema.Described(schema.Array(schema.Text(), 0), "the journeys walked that worked, one line each"),
	}, "findings", "explored")
}

func normalizeSpace(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

func isVisual(f finding) bool { return f.Rubric != "" && f.Rubric != "none" }

func check(a answer, brief string) string {
	for _, f := range a.Findings {
		switch {
		case isVisual(f) && !slices.Contains(rubrics, f.Rubric):
			return "rubric is none or one of " + strings.Join(rubrics, ", ") + ": " + f.Title
		case isVisual(f) && brief == "":
			return "the context has no visual_brief, so there is nothing to judge the look against; report only what a user cannot do: " + f.Title
		case isVisual(f) && len(strings.Fields(f.BriefQuote)) < minQuoteWords:
			return fmt.Sprintf("a visual finding quotes the whole visual_brief sentence it breaks in brief_quote, at least %d words, not a label or a fragment: %s", minQuoteWords, f.Title)
		case isVisual(f) && !strings.Contains(normalizeSpace(brief), normalizeSpace(f.BriefQuote)):
			return "brief_quote is copied word for word from visual_brief: " + f.Title
		case isVisual(f) && f.Severity != "blocking":
			return "a proven visual rubric failure is blocking; drop a look problem you cannot prove with the recipe: " + f.Title
		case !isVisual(f) && strings.TrimSpace(f.BriefQuote) != "":
			return "brief_quote belongs to a visual finding; set rubric or leave brief_quote empty: " + f.Title
		}
		switch {
		case !strings.Contains(f.Recipe, "$APP") && !strings.Contains(f.Recipe, "${APP}"):
			return "every recipe reaches the build through \"$APP\", never a fixed host: " + f.Title
		case !shotRe.MatchString(f.Shot):
			return "shot is a file name of lowercase letters, digits and hyphens ending in .png: " + f.Title
		case !strings.Contains(f.Recipe, "$SHOTS") && !strings.Contains(f.Recipe, "${SHOTS}"):
			return "every recipe saves its screen shot under \"$SHOTS\": " + f.Title
		case strings.TrimSpace(f.Expect) == "":
			return "every finding needs an expect string: " + f.Title
		case len(f.Steps) == 0:
			return "every finding needs the steps a person takes: " + f.Title
		}
	}
	return ""
}

func Run(in Input) (Result, error) {
	started := time.Now()
	if in.Agent == nil {
		return Result{}, errors.New("explorer: no agent: the explorer is an agent role")
	}
	commit, err := gitio.Run(in.Worktree, "rev-parse", "HEAD")
	if err != nil {
		return Result{}, err
	}
	rep := record.RoleReport{Role: "qc-explorer", Request: in.Request, Lane: in.Lane, Step: "explore", Started: started, Next: "The release gate"}
	if len(in.Serve) == 0 {
		rep.Did = []string{"Did not explore: the project has no serve command."}
		rep.Verdict, rep.Ended = record.Blocked, time.Now()
		f := record.Finding{ID: "explorer-no-serve", Severity: record.Blocking, Rule: "explorer", Message: "the explorer is on, but the project has no serve command to explore"}
		rep.Findings = []record.Finding{f}
		ref, err := in.Home.WriteReport(rep)
		return Result{Verdict: record.Blocked, Findings: rep.Findings, Report: ref}, err
	}
	role, err := fs.ReadFile(factory.Files, PromptFile)
	if err != nil {
		return Result{}, err
	}
	inputs := map[string]any{"app": in.ServeURL, "scenarios": in.Scenarios}
	if brief := strings.TrimSpace(in.Brief); brief != "" {
		inputs["visual_brief"] = brief
		inputs["screens"] = in.Screens
	}
	ctx, err := store.Canonical(inputs)
	if err != nil {
		return Result{}, err
	}
	app := served.App{Home: in.Home, Worktree: in.Worktree, Serve: in.Serve, URL: in.ServeURL, Image: in.Image, Exec: in.Exec}
	cageRun := in.CageExec
	if cageRun == nil {
		if in.Agent.Cage == nil {
			return Result{}, errors.New("explorer: the agent needs its cage")
		}
		cageRun = func(script string) (string, error) {
			argv := slices.Clone(in.Agent.Cage.Exec())
			for i, a := range argv {
				argv[i] = strings.ReplaceAll(a, "{cwd}", in.Worktree)
			}
			out, err := exec.Command(argv[0], append(argv[1:], script)...).CombinedOutput()
			return string(out), err
		}
	}
	if out, err := cageRun(app.StartScript()); err != nil {
		return Result{}, fmt.Errorf("explorer: the build did not start in the cage: %w: %s", err, out)
	}
	defer cageRun(served.StopScript)

	o := *in.Agent
	if o.Timeout == 0 || o.Timeout > Timeout {
		o.Timeout = Timeout
	}
	if o.MaxCostUSD == 0 {
		o.MaxCostUSD = MaxCostUSD
	}
	o = o.WithDefaults()
	var got answer
	outcome, accepted, info, err := readonlysession.Run(readonlysession.Spec{
		Home: in.Home, Request: in.Request, Lane: in.Lane, Worktree: in.Worktree, Role: "qc-explorer", Step: "explore", ID: commit[:12],
		Prompt: string(role) + "\n--- context (JSON) ---\n" + string(ctx) + "\n\nIn your shell: export APP=" + in.ServeURL + " SHOTS=/tmp/shots; mkdir -p /tmp/shots\n",
		Tool:   Tool, Args: args(), TestCommands: in.TestCommands,
		Description: "Hand back the problems you proved, each with its steps, recipe, expect string and screen shot, and the journeys that worked. Call it once.",
		Check: func(raw map[string]any) string {
			data, _ := json.Marshal(raw)
			var a answer
			if err := json.Unmarshal(data, &a); err != nil {
				return "wrong field type: " + err.Error()
			}
			if msg := check(a, strings.TrimSpace(in.Brief)); msg != "" {
				return msg
			}
			got = a
			return ""
		},
	}, o)
	if err != nil {
		return Result{}, err
	}
	rep.Cost, rep.Context = readonlysession.Cost(o, outcome, started), info.Context
	res := Result{Verdict: record.Pass}
	if !accepted {
		rep.Did = append(rep.Did, fmt.Sprintf("Started exploring %.12s; the session ended %s without an answer.", commit, outcome.Status))
		res.Verdict = record.Blocked
		res.Findings = []record.Finding{{ID: "explorer-no-answer", Severity: record.Blocking, Rule: "explorer",
			Message: "the explorer's session ended " + outcome.Status + " without an answer (no report is never \"no findings\")"}}
	} else {
		proofs := got.Findings
		if f, ok, err := fullBleedProbe(in.Brief, in.Screens); err != nil {
			return Result{}, err
		} else if ok {
			proofs = append(slices.Clone(proofs), f)
			rep.Did = append(rep.Did, "Measured whether the first screen fills the page, as its line of the brief says it does.")
		}
		probes, err := interactionFindings(in)
		if err != nil {
			return Result{}, err
		}
		proofs = append(slices.Clone(proofs), probes...)
		rep.Did = append(rep.Did, "Pressed every control on both window sizes, let a started round run with nobody playing, and looked for the screens the spec names.")
		res.Findings, err = replay(in, app, commit, proofs, &rep)
		if err != nil {
			return Result{}, err
		}
		rep.Did = append(rep.Did, fmt.Sprintf("Explored %.12s for at most %s from %d scenario(s): %d finding(s), %d proved on a fresh app; %d journey(s) worked.",
			commit, Timeout, len(in.Scenarios), len(got.Findings), countProved(res.Findings), len(got.Explored)))
		rep.Done = append(rep.Done, got.Explored...)
		if slices.ContainsFunc(res.Findings, func(f record.Finding) bool { return f.Severity == record.Blocking }) {
			res.Verdict = record.Fail
			rep.Next = "A lane fixes what the proved findings show, while the release gate stays red."
		}
	}
	rep.Findings, rep.Verdict, rep.Ended = res.Findings, res.Verdict, time.Now()
	res.Report, err = in.Home.WriteReport(rep)
	return res, err
}

func countProved(fs []record.Finding) int {
	n := 0
	for _, f := range fs {
		if f.Severity != record.Note {
			n++
		}
	}
	return n
}

func replay(in Input, app served.App, commit string, fs []finding, rep *record.RoleReport) ([]record.Finding, error) {
	if len(fs) == 0 {
		return nil, nil
	}
	task := "explorer-" + in.Request
	proofs := make([]served.Proof, len(fs))
	for i, f := range fs {
		proofs[i] = served.Proof{ID: "explorer-" + store.SHA256([]byte(f.Scenario + "\n" + f.Title))[:8], Title: f.Title, Recipe: f.Recipe, Expect: f.Expect}
	}
	shown, output, err := app.Replay(task, proofs)
	ev, everr := in.Home.Evidence(in.Request, in.Lane, "qc-explorer", fmt.Sprintf("explorer-%.12s.txt", commit), []byte(output))
	if everr != nil {
		return nil, everr
	}
	rep.Evidence = append(rep.Evidence, ev)
	if err != nil {
		return nil, fmt.Errorf("explorer: replaying the recipes: %w", err)
	}
	var out []record.Finding
	var kept []served.Proof
	for i, f := range fs {
		id := proofs[i].ID
		steps := "Steps: " + strings.Join(f.Steps, " → ")
		if !shown[i] && f.factory {
			continue
		}
		if !shown[i] {
			out = append(out, record.Finding{ID: id, Severity: record.Note, Rule: "explorer",
				Message: fmt.Sprintf("%s: the explorer reported it, but its recipe did not print %q on a fresh app, so it does not count. %s", f.Title, f.Expect, steps)})
			continue
		}
		shot := ""
		if data, err := os.ReadFile(filepath.Join(app.ShotsDir(task), fmt.Sprint(i), f.Shot)); err == nil {
			ref, err := in.Home.Evidence(in.Request, in.Lane, "qc-explorer", "explorer-"+id[len("explorer-"):]+"-"+f.Shot, data)
			if err != nil {
				return nil, err
			}
			rep.Evidence = append(rep.Evidence, ref)
			shot = " Screen shot: " + ref.Path + "."
		}
		sev := record.Blocking
		if f.Severity == "should-fix" {
			sev = record.ShouldFix
		} else {
			kept = append(kept, proofs[i])
		}
		scenario := ""
		if f.Scenario != "" && f.Scenario != "none" {
			scenario = " (breaks " + f.Scenario + ")"
		}
		if isVisual(f) {
			scenario += fmt.Sprintf(" (visual rubric %s, brief says %q)", f.Rubric, strings.TrimSpace(f.BriefQuote))
		}
		if f.probe != "" {
			out = append(out, record.Finding{ID: id, Severity: sev, Rule: "explorer",
				Message: fmt.Sprintf("%s, replayed on a fresh app. %s.%s The probe printed:\n%s\nProbe: assets/%s joined to assets/%s, run with APP=%s.",
					f.Title, steps, shot, probeLines(output, i, probeFindingTag), f.probe, probeLibFile, in.ServeURL)})
			continue
		}
		out = append(out, record.Finding{ID: id, Severity: sev, Rule: "explorer",
			Message: fmt.Sprintf("%s%s, replayed on a fresh app. %s.%s Recipe (APP=%s):\n%s", f.Title, scenario, steps, shot, in.ServeURL, f.Recipe)})
	}
	if len(kept) > 0 {
		ref, err := served.KeepProofs(in.Home, in.Request, in.Lane, "qc-explorer", commit, kept)
		if err != nil {
			return nil, err
		}
		rep.Evidence = append(rep.Evidence, ref)
	}
	return out, nil
}
