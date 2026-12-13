package rolecontext

import (
	"fmt"
	"strings"

	"github.com/cone-labs/turbo-12f/internal/record"
	"github.com/cone-labs/turbo-12f/internal/spec"
)

// ReviewEnv sets what the rubric judge does to a plan that is ready to confirm: off, warn (the default) or block.
const ReviewEnv = "T12_SPEC_JUDGE"

type reviewMode string

const (
	reviewOff   reviewMode = "off"
	reviewWarn  reviewMode = "warn"
	reviewBlock reviewMode = "block"
)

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

func isBlockingRound(mode reviewMode, round int) bool {
	return mode == reviewBlock && round <= maxBlockingReviews
}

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
		again := *prev
		again.Round++
		again.Blocking = isBlockingRound(mode, again.Round)
		return &again
	}
	round := 1
	if prev != nil && !prev.Passed {
		round = prev.Round + 1
	}
	blocking := isBlockingRound(mode, round)
	uiProgress("context: a reviewer is reading the plan")
	run := judgeRun{step: fmt.Sprintf("spec-gate-%d", st.Turns), isBlocking: blocking, isSingularSkipped: true}
	res, err := judgeChange(home, req, change, "", opts, run)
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
		r.Findings = append(r.Findings, reviewFinding{
			Requirement: it.ID,
			Title:       title[it.ID],
			Reason:      oneLineText(it.Reason),
		})
	}
	return r
}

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
