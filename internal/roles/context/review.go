package rolecontext

import (
	"fmt"
	"strings"

	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/spec"
)

// ReviewEnv sets what the rubric judge does to a plan that is ready to confirm: off, warn (the default) or block.
const ReviewEnv = "T12_SPEC_JUDGE"

type reviewMode string

const (
	reviewOff   reviewMode = "off"
	reviewWarn  reviewMode = "warn"
	reviewBlock reviewMode = "block"
)

// maxBlockingReviews bounds block mode: the judge failed 18 of 21 confirmed changes on its first run and changed its verdict
// between runs on 6 of them (docs/evidence/spec-judge-2026-12-13), so a person is never held for more than this many
// failing reviews in a row.
const maxBlockingReviews = 2

func reviewModeOf(o Options) (reviewMode, error) {
	raw := ""
	for _, kv := range o.environ() {
		if v, ok := strings.CutPrefix(kv, ReviewEnv+"="); ok {
			raw = v
		}
	}
	switch m := reviewMode(strings.ToLower(strings.TrimSpace(raw))); m {
	case "":
		return reviewWarn, nil
	case reviewOff, reviewWarn, reviewBlock:
		return m, nil
	}
	return reviewWarn, fmt.Errorf("%s=%q: use off, warn or block", ReviewEnv, raw)
}

type reviewFinding struct {
	Requirement string `json:"requirement"`
	Title       string `json:"title,omitempty"`
	Reason      string `json:"reason"`
}

// review is what the rubric judge said about one draft that was ready to confirm.
type review struct {
	Draft    string          `json:"draft"`
	Passed   bool            `json:"passed"`
	Blocking bool            `json:"blocking,omitempty"`
	Round    int             `json:"round"`
	Findings []reviewFinding `json:"findings,omitempty"`
	Whole    string          `json:"whole,omitempty"`
}

func (r *review) lines() []string {
	if r == nil || r.Passed {
		return nil
	}
	var out []string
	for _, f := range r.Findings {
		out = append(out, strings.TrimSpace(f.Title+": "+f.Reason))
	}
	if r.Whole != "" {
		out = append(out, "As a whole: "+r.Whole)
	}
	return out
}

// reviewDraft runs the judge on a draft that is ready to confirm, once for each distinct draft. A judge that cannot
// finish never holds the turn: it is logged and the plan goes on without a review.
func reviewDraft(home record.Home, req string, st *state, change spec.Change, opts Options) *review {
	mode, err := reviewModeOf(opts)
	if err != nil || mode == reviewOff {
		return nil
	}
	hash := draftHash(change)
	prev := st.Review
	if prev != nil && prev.Draft == hash {
		if prev.Passed {
			return prev
		}
		// The same plan was flagged and a turn went by without changing it: do not pay for the same verdict again, but count
		// the turn, so a person is never held by findings the Context creator judged wrong.
		again := *prev
		again.Round++
		again.Blocking = mode == reviewBlock && again.Round <= maxBlockingReviews
		return &again
	}
	round := 1
	if prev != nil && !prev.Passed {
		round = prev.Round + 1
	}
	blocking := mode == reviewBlock && round <= maxBlockingReviews
	uiProgress("context: a reviewer is reading the plan")
	res, err := judgeChange(home, req, change, "", opts, judgeRun{step: fmt.Sprintf("spec-gate-%d", st.Turns), blocking: blocking, skipSingular: true})
	if err != nil {
		uiProgress("context: the review could not finish: %v", err)
		return nil
	}
	r := &review{Draft: hash, Passed: res.Passed, Whole: res.Whole, Round: round, Blocking: blocking && !res.Passed}
	title := map[string]string{}
	for _, l := range change.Requirements() {
		title[l.Requirement.ID] = l.Requirement.Title
	}
	for _, it := range res.Items {
		r.Findings = append(r.Findings, reviewFinding{Requirement: it.ID, Title: title[it.ID], Reason: oneLineText(it.Reason)})
	}
	return r
}

// reviewNote is what the person reads under the plan when the judge found gaps.
func reviewNote(r *review) string {
	if r == nil || r.Passed {
		return ""
	}
	var b strings.Builder
	if r.Blocking {
		b.WriteString("\n\nA reviewer who read only the plan found gaps that whoever builds it would have to guess at, so it is not ready yet:\n")
	} else {
		b.WriteString("\n\nA reviewer who read only the plan found gaps that whoever builds it would have to guess at:\n")
	}
	for _, l := range r.lines() {
		b.WriteString("- " + l + "\n")
	}
	b.WriteString("\nAnswer any of these in your own words and I will put what you say in the plan.")
	if !r.Blocking {
		b.WriteString(" Or confirm the plan as it is.")
	}
	return b.String()
}

// reviewPrompt hands the findings to the Context creator for the turn that follows them.
func reviewPrompt(r *review) string {
	lines := r.lines()
	if len(lines) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n## A reviewer's findings on your last draft\n\n")
	b.WriteString("A reviewer who had not seen this conversation read your last draft and found these gaps. Each is a place a builder would have to guess. " +
		"The person has been shown them and may answer some in their own words in the message above. For each finding do exactly one of these:\n" +
		"1. The person's message answers it: put their words in the draft. Change only what the finding names. " +
		"Add no other requirement or scenario, and do not split a requirement because it states more than one thing.\n" +
		"2. The person asks you to close the gaps and an entry of the catalogue or their earlier words already give the answer: put it in the draft. " +
		"Where nothing gives it, ask an `open_point` question with a recommended answer they can take by saying yes. " +
		"Ask at most 5 this turn, the most consequential first, and leave the rest for a later round.\n" +
		"3. Otherwise leave the draft as it is for this finding: do not ask about it and do not guess.\n" +
		"Do not settle a finding yourself in `decided`, and never invent a number, a wording or a rule the person did not give. " +
		"If a finding is wrong, leave the draft as it is.\n\n")
	for _, l := range lines {
		b.WriteString("- " + l + "\n")
	}
	return b.String()
}
