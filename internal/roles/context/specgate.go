package rolecontext

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/omprpc"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/schema"
	"github.com/huyle-gradion/turbo-12f/internal/spec"
)

const (
	JudgePromptFile = "prompts/spec-judge.md"
	JudgeToolName   = "spec_judgement"
)

var Characteristics = []string{"necessary", "appropriate", "unambiguous", "complete", "singular", "feasible", "verifiable", "correct", "conforming"}

type SpecJudgeResult struct {
	Draft    string
	Passed   bool
	Findings []string
	Items    []judgedReq
	Whole    string
	Report   record.Ref
	Cost     record.Cost
	Outcome  omprpc.Outcome
}

func draftHash(c spec.Change) string {
	raw, _ := json.Marshal(c)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

type judgedReq struct {
	ID             string `json:"id"`
	Verdict        string `json:"verdict"`
	Characteristic string `json:"characteristic"`
	Reason         string `json:"reason"`
}

type judgement struct {
	Requirements []judgedReq `json:"requirements"`
	Set          struct {
		Verdict string `json:"verdict"`
		Reason  string `json:"reason"`
	} `json:"set"`
}

const (
	verdictPass = "pass"
	verdictFail = "fail"
)

func judgeSession() sessionKind {
	item := schema.Object(map[string]any{
		"id":             schema.Described(schema.Text(), "the requirement id"),
		"verdict":        schema.Enum(verdictPass, verdictFail),
		"characteristic": schema.Described(schema.Enum(Characteristics...), "for fail: the characteristic it breaks most"),
		"reason":         schema.Described(schema.String(), "for fail: what to change, in one plain sentence"),
	}, "id", "verdict")
	return sessionKind{prompt: JudgePromptFile, tool: JudgeToolName,
		description: "Return pass or fail for every requirement and for the set as a whole. Call it exactly once.",
		args: schema.Object(map[string]any{
			"requirements": schema.Array(item, 0),
			"set": schema.Object(map[string]any{
				"verdict": schema.Enum(verdictPass, verdictFail),
				"reason":  schema.Described(schema.String(), "for fail: what to change, in one plain sentence"),
			}, "verdict"),
		}, "requirements", "set")}
}

func exactlyOnce[T any](what string, items []T, id func(T) string, want []string) error {
	seen := map[string]int{}
	var bad []string
	for _, item := range items {
		g := id(item)
		seen[g]++
		if !slices.Contains(want, g) {
			bad = append(bad, fmt.Sprintf("unknown id %q", g))
		}
	}
	for _, w := range want {
		switch seen[w] {
		case 0:
			bad = append(bad, fmt.Sprintf("%s is missing", w))
		case 1:
		default:
			bad = append(bad, fmt.Sprintf("%s appears %d times", w, seen[w]))
		}
	}
	if len(bad) > 0 {
		return fmt.Errorf("%s: %s", what, strings.Join(bad, ", "))
	}
	return nil
}

func checkJudgement(j judgement, ids []string) error {
	if err := exactlyOnce("requirements", j.Requirements, func(r judgedReq) string { return r.ID }, ids); err != nil {
		return err
	}
	for _, r := range j.Requirements {
		if r.Verdict == verdictFail && (r.Characteristic == "" || strings.TrimSpace(r.Reason) == "") {
			return fmt.Errorf("requirement %s fails: name the characteristic and give the reason", r.ID)
		}
	}
	if j.Set.Verdict == verdictFail && strings.TrimSpace(j.Set.Reason) == "" {
		return errors.New("the set fails: give the reason")
	}
	return nil
}

func changeText(c spec.Change) string {
	var b strings.Builder
	for _, f := range spec.Files(c) {
		if spec.IsView(filepath.Base(f.Path)) {
			continue
		}
		fmt.Fprintf(&b, "=== %s ===\n%s\n", f.Path, f.Content)
	}
	return b.String()
}

func runChecked[T any](o Options, at logAt, k sessionKind, dir, prompt string, check func(T) error) (T, omprpc.Outcome, error) {
	var got T
	accepted := false
	var refusal string
	outcome, err := runSession(o, at, k, dir, prompt, nil, func(tool string, args map[string]any) (bool, string, bool) {
		if tool != k.tool {
			refusal = fmt.Sprintf("the only tool is %s, not %q", k.tool, tool)
			return false, refusal, false
		}
		v, err := schema.Decode[T](k.tool, k.args, args)
		if err == nil {
			err = check(v)
		}
		if err != nil {
			refusal = err.Error()
			return false, refusal, false
		}
		got, accepted = v, true
		return true, "accepted", true
	})
	if err == nil && (outcome.Status != omprpc.StatusAccepted || !accepted) {
		detail := outcome.Detail
		if detail == "" {
			detail = refusal
		}
		err = fmt.Errorf("the %s session (%s) ended %s: %s", o.harness(), k.tool, outcome.Status, detail)
	}
	return got, outcome, err
}

func changeJudgeInputs(c spec.Change) (ids []string, text, requirements string) {
	var reqLines []string
	for _, l := range c.Requirements() {
		ids = append(ids, l.Requirement.ID)
		reqLines = append(reqLines, fmt.Sprintf("%s: %s", l.Requirement.ID, l.Requirement.Title))
	}
	return ids, changeText(c), strings.Join(reqLines, "\n")
}

func judgePrompt(text, requirements, living string) string {
	if l := strings.TrimSpace(living); l != "" && l != "none" {
		return fmt.Sprintf("<change>\n%s</change>\n\n<requirements>\n%s\n</requirements>\n\n<living_specs>\n%s\n</living_specs>\n\nCall the `%s` tool once: a verdict for every requirement id above and one for the set.",
			text, requirements, l, JudgeToolName)
	}
	return fmt.Sprintf("<change>\n%s</change>\n\n<requirements>\n%s\n</requirements>\n\nCall the `%s` tool once: a verdict for every requirement id above and one for the set.",
		text, requirements, JudgeToolName)
}

func judgeFindings(judged judgement) []string {
	var findings []string
	for _, r := range judged.Requirements {
		if r.Verdict == "fail" {
			findings = append(findings, fmt.Sprintf("%s is not %s: %s", r.ID, r.Characteristic, oneLineText(r.Reason)))
		}
	}
	if judged.Set.Verdict == "fail" {
		findings = append(findings, "the requirements as a whole: "+oneLineText(judged.Set.Reason))
	}
	return findings
}

func nextSessionID(home record.Home, req, base string) (string, error) {
	id := base
	for n := 2; ; n++ {
		used, err := home.ListFiles(record.RequestScope(req), sessionFilesPrefix+"/"+id)
		if err != nil {
			return "", err
		}
		if len(used) == 0 {
			return id, nil
		}
		id = fmt.Sprintf("%s-%d", base, n)
	}
}

func gateCost(o Options, started, ended time.Time, outcomes ...omprpc.Outcome) record.Cost {
	rm := o.resolvedRole()
	cost := record.Cost{Harness: rm.Harness, Model: rm.Model, Thinking: rm.Thinking, Seconds: ended.Sub(started).Seconds()}
	for _, out := range outcomes {
		for _, u := range out.Usage {
			cost.Tokens += u.Input + u.Output + u.CacheRead + u.CacheWrite
			cost.USD += omprpc.EffectiveCostUSD(u)
		}
	}
	return cost
}

func JudgeChange(home record.Home, req string, c spec.Change, living string, o Options) (SpecJudgeResult, error) {
	return judgeChange(home, req, c, living, o, judgeRun{step: "spec-judge", blocking: true, failClosed: true})
}

// judgeRun says how one judge run is recorded. A blocking run files its findings as blocking and fails the report; a
// fail-closed run files a judge that could not finish as a blocked report. The live review is neither fail-closed nor,
// past its round cap, blocking.
type judgeRun struct {
	step                 string
	blocking, failClosed bool
	// skipSingular leaves out the `singular` characteristic: a flag on it asks for a split, and a split grows the plan
	// (docs/evidence/spec-judge-ab-2026-12-13).
	skipSingular bool
}

const skipSingularNote = "\n\nDo not judge `singular`: a requirement that states more than one thing passes on that count, and the verdict for the set must not ask to split requirements."

func judgeChange(home record.Home, req string, c spec.Change, living string, o Options, run judgeRun) (SpecJudgeResult, error) {
	step, blocking := run.step, run.blocking
	if home.DB == nil || req == "" {
		return SpecJudgeResult{}, errors.New("rolecontext: state home and request id are required")
	}
	if err := o.validate(); err != nil {
		return SpecJudgeResult{}, err
	}
	ids, text, requirements := changeJudgeInputs(c)
	id, err := nextSessionID(home, req, step)
	if err != nil {
		return SpecJudgeResult{}, err
	}
	at := logAt{home, req, step}
	started := o.now()
	prompt := judgePrompt(text, requirements, living)
	if run.skipSingular {
		prompt += skipSingularNote
	}
	judged, outcome, err := runChecked(o, at, judgeSession(), id+"/judge", prompt,
		func(j judgement) error { return checkJudgement(j, ids) })
	ended := o.now()
	res := SpecJudgeResult{
		Draft:   draftHash(c),
		Cost:    gateCost(o, started, ended, outcome),
		Outcome: outcome,
	}
	report := record.RoleReport{
		Role: Role, Request: req, Step: step, Verdict: record.Pass,
		Did:     []string{fmt.Sprintf("Ran the rubric judge on change %s", c.ID)},
		Done:    []string{"The change passes the rubric judge"},
		Next:    "The Context creator proceeds with the change",
		Started: started, Ended: ended, Cost: res.Cost,
	}
	if err != nil {
		report.Done, report.Next = nil, "Run the spec judge again"
		if run.failClosed {
			report.Verdict = record.Blocked
		}
		report.NotDone = []string{"The spec judge could not finish: " + err.Error()}
		ref, werr := home.WriteReport(report)
		res.Report = ref
		return res, errors.Join(err, werr)
	}
	if run.skipSingular {
		for i, r := range judged.Requirements {
			if r.Verdict == verdictFail && r.Characteristic == "singular" {
				judged.Requirements[i].Verdict = verdictPass
			}
		}
	}
	res.Findings = judgeFindings(judged)
	res.Passed = len(res.Findings) == 0
	for _, r := range judged.Requirements {
		if r.Verdict == verdictFail {
			res.Items = append(res.Items, r)
		}
	}
	if judged.Set.Verdict == verdictFail {
		res.Whole = oneLineText(judged.Set.Reason)
	}
	if !res.Passed {
		severity := record.Note
		if blocking {
			severity = record.Blocking
			report.Verdict, report.Done, report.Next = record.Fail, nil, "Fix the open rubric findings in the change"
		} else {
			report.Done, report.Next = []string{"The rubric judge found gaps; the person was told and may confirm anyway"}, "The person reads the gaps and answers or confirms"
		}
		for i, f := range res.Findings {
			report.Findings = append(report.Findings, record.Finding{
				ID: fmt.Sprintf("spec-judge-%d", i+1), Severity: severity, Rule: "spec-gate", Message: f,
			})
		}
	}
	var werr error
	res.Report, werr = home.WriteReport(report)
	return res, werr
}
