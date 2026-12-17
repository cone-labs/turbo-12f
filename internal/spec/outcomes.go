package spec

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

const (
	RuleOutcome            = "outcome"
	RuleOutcomeUnmeasured  = "outcome-unmeasured"
	RuleOutcomeUnserved    = "outcome-unserved"
	RuleOutcomeUntested    = "outcome-untested"
	RuleNoOutcomes         = "no-outcomes"
	RuleServesNothing      = "requirement-serves-nothing"
	RuleServesUnknown      = "serves-unknown-outcome"
	outcomeIDExample       = "O1"
	measureExample         = "under 10 seconds; sees the final score and a Play Again button"
	outcomesHeading        = "Outcomes"
	traceUnservedRowLabel  = "no outcome (existing behavior and quality)"
	otherOutcomeGroupLabel = "Other checks"
)

var (
	outcomeIDRe  = regexp.MustCompile(`^O\d+$`)
	numberWordRe = regexp.MustCompile(`(?i)\b(once|twice|zero|one|two|three|four|five|six|seven|eight|nine|ten)\b`)
	observableRe = regexp.MustCompile(`(?i)\b(sees?|shows?|shown|displays?|displayed|appears?|lists?|listed|opens?|lands?|receives?|reads?|hears?|says?|reaches|redirect\w*|navigat\w*|visible|saved|sent|downloads?|prints?|plays?)\b`)
)

func measured(measure string) bool {
	return digitRe.MatchString(measure) || quotedSpan.MatchString(measure) || numberWordRe.MatchString(measure) || observableRe.MatchString(measure)
}

func lintOutcomes(c Change, add func(rule, where, format string, args ...any)) {
	if len(c.Outcomes) == 0 && !GuardsOnly(c) {
		add(RuleNoOutcomes, c.ID, "the change has no outcomes: derive them from the goal, the users and the core journey, one for every task a user performs; each has an id (%s), a statement, the persona, the task and a measure (%s)", outcomeIDExample, measureExample)
	}
	ids := map[string]bool{}
	var known []string
	for _, o := range c.Outcomes {
		where := "outcome " + o.ID
		switch {
		case !outcomeIDRe.MatchString(o.ID):
			add(RuleOutcome, "outcome "+o.ID, "the outcome id %q must look like %s", o.ID, outcomeIDExample)
			continue
		case ids[o.ID]:
			add(RuleDuplicateID, where, "two outcomes have the id %s", o.ID)
			continue
		}
		ids[o.ID] = true
		known = append(known, o.ID)
		for _, f := range []struct{ name, text string }{{"statement", o.Statement}, {"persona", o.Persona}, {"task", o.Task}} {
			if oneLine(f.text) == "" {
				add(RuleOutcome, where, "outcome %s has no %s: write it in plain words", o.ID, f.name)
			}
		}
		switch {
		case oneLine(o.Measure) == "":
			add(RuleOutcomeUnmeasured, where, "outcome %s has no measure: write a number with a unit or what the person sees (%s)", o.ID, measureExample)
		case !measured(o.Measure):
			add(RuleOutcomeUnmeasured, where, "the measure of outcome %s (%q) cannot be checked: write a number with a unit or what the person sees (%s)", o.ID, oneLine(o.Measure), measureExample)
		}
		wordProblems(add, where, o.Measure)
	}

	servedBy := map[string][]Requirement{}
	for _, l := range c.Requirements() {
		r := l.Requirement
		for _, id := range r.Serves {
			switch {
			case ids[id]:
				servedBy[id] = append(servedBy[id], r)
			default:
				add(RuleServesUnknown, r.ID, "requirement %s/%s serves %q, which is not one of the outcomes (%s): fix the id or add the outcome", l.Capability, r.ID, id, strings.Join(known, ", "))
			}
		}
		if len(r.Serves) == 0 && (r.Priority == Must || r.Priority == Should) && !r.Keeps && l.Capability != QualityCapability {
			add(RuleServesNothing, r.ID, "requirement %s/%s serves no outcome: name the outcome it serves or drop it", l.Capability, r.ID)
		}
	}
	for _, id := range known {
		reqs := servedBy[id]
		if len(reqs) == 0 {
			add(RuleOutcomeUnserved, "outcome "+id, "outcome %s is served by no requirement: add the requirement that delivers it, or drop the outcome", id)
			continue
		}
		if !slices.ContainsFunc(reqs, func(r Requirement) bool { return len(r.Scenarios) > 0 }) {
			add(RuleOutcomeUntested, "outcome "+id, "outcome %s has no scenario: give a requirement that serves it a scenario that shows its measure", id)
		}
	}
}

type outcomeTrace struct {
	Outcome      Outcome
	Requirements []string
	Scenarios    []string
}

func traceOutcomes(c Change) (rows []outcomeTrace, unserved outcomeTrace) {
	idx := map[string]int{}
	for _, o := range c.Outcomes {
		if _, dup := idx[o.ID]; dup {
			continue
		}
		idx[o.ID] = len(rows)
		rows = append(rows, outcomeTrace{Outcome: o})
	}
	for _, l := range c.Requirements() {
		r := l.Requirement
		var hit []int
		for _, id := range r.Serves {
			if i, ok := idx[id]; ok && !slices.Contains(hit, i) {
				hit = append(hit, i)
			}
		}
		if len(hit) == 0 {
			unserved.Requirements = append(unserved.Requirements, r.ID)
			for _, s := range r.Scenarios {
				unserved.Scenarios = append(unserved.Scenarios, s.ID)
			}
			continue
		}
		for _, i := range hit {
			rows[i].Requirements = append(rows[i].Requirements, r.ID)
			for _, s := range r.Scenarios {
				rows[i].Scenarios = append(rows[i].Scenarios, s.ID)
			}
		}
	}
	return rows, unserved
}

func joinOrNone(ids []string) string {
	if len(ids) == 0 {
		return "none"
	}
	return strings.Join(ids, ", ")
}

func writeOutcomeTrace(b *strings.Builder, c Change) {
	if len(c.Outcomes) == 0 {
		return
	}
	rows, unserved := traceOutcomes(c)
	screens := len(c.Screens) > 0
	extra := func(s string) string {
		if screens {
			return " " + s + " |"
		}
		return ""
	}
	b.WriteString("| Outcome | Measure | Requirements | Scenarios |" + extra("Screens") + "\n|---|---|---|---|" + extra("---") + "\n")
	for _, row := range rows {
		o := row.Outcome
		fmt.Fprintf(b, "| %s: %s | %s | %s | %s |%s\n", o.ID, oneLine(o.Statement), oneLine(o.Measure), joinOrNone(row.Requirements), joinOrNone(row.Scenarios), extra(joinOrNone(screensServing(c, o.ID))))
	}
	if len(unserved.Requirements) > 0 {
		fmt.Fprintf(b, "| %s | | %s | %s |%s\n", traceUnservedRowLabel, joinOrNone(unserved.Requirements), joinOrNone(unserved.Scenarios), extra(""))
	}
	b.WriteString("\n")
}

func renderOutcomes(b *strings.Builder, c Change) {
	if len(c.Outcomes) == 0 {
		return
	}
	b.WriteString("\n## " + outcomesHeading + "\n\n")
	for _, o := range c.Outcomes {
		fmt.Fprintf(b, "- **%s:** %s\n  - **Persona:** %s\n  - **Task:** %s\n  - **Measure:** %s\n",
			oneLine(o.ID), oneLine(o.Statement), oneLine(o.Persona), oneLine(o.Task), oneLine(o.Measure))
	}
}

var (
	outcomeHeadRe  = regexp.MustCompile(`^- \*\*([^*]+):\*\*(?: (.*))?$`)
	outcomeFieldRe = regexp.MustCompile(`^  - \*\*(Persona|Task|Measure):\*\*(?: (.*))?$`)
)

func parseOutcomes(lines []string) []Outcome {
	var out []Outcome
	for _, line := range lines {
		line = strings.TrimRight(line, " \t\r")
		if m := outcomeHeadRe.FindStringSubmatch(line); m != nil {
			out = append(out, Outcome{ID: m[1], Statement: m[2]})
			continue
		}
		m := outcomeFieldRe.FindStringSubmatch(line)
		if m == nil || len(out) == 0 {
			continue
		}
		o := &out[len(out)-1]
		switch m[1] {
		case "Persona":
			o.Persona = m[2]
		case "Task":
			o.Task = m[2]
		case "Measure":
			o.Measure = m[2]
		}
	}
	return out
}

func outcomeSteps(c Change) []UATStep {
	idx := map[string]int{}
	for i, o := range c.Outcomes {
		if _, dup := idx[o.ID]; !dup {
			idx[o.ID] = i
		}
	}
	other := len(c.Outcomes)
	group := func(r Requirement) int {
		g := other
		for _, id := range r.Serves {
			if i, ok := idx[id]; ok && i < g {
				g = i
			}
		}
		return g
	}
	var out []UATStep
	journey := 0
	for g := 0; g <= other; g++ {
		var heading, name, story, outcome string
		if g < other {
			o := c.Outcomes[g]
			outcome, name = o.ID, fmt.Sprintf("%s: %s", o.ID, oneLine(o.Statement))
			heading, story = "Outcome "+name, fmt.Sprintf("%s: %s. Measure: %s.", oneLine(o.Persona), oneLine(o.Task), oneLine(o.Measure))
		} else {
			heading, name, story = otherOutcomeGroupLabel, otherOutcomeGroupLabel, "Requirements that guard existing behavior or serve no outcome."
		}
		started := false
		for _, errorCases := range []bool{false, true} {
			for _, l := range c.Requirements() {
				if l.Capability == QualityCapability || group(l.Requirement) != g {
					continue
				}
				for _, s := range l.Requirement.Scenarios {
					if s.Error != errorCases {
						continue
					}
					if !started {
						journey++
						started = true
					}
					out = append(out, UATStep{N: len(out) + 1, Journey: journey, JourneyName: name, Story: story,
						Name: oneLine(s.Name), Scenario: s.ID, Checks: l.Requirement.ID, Start: clauseText(s.Given), Do: clauseText(s.When), Expect: clauseText(s.Then),
						WhenSomethingGoesWrong: errorCases, Outcome: outcome, Heading: heading})
				}
			}
		}
	}
	return out
}
