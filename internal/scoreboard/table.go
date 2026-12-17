package scoreboard

import (
	"fmt"
	"strings"
	"text/tabwriter"
)

func row(name string, ms []Metrics, cell func(Metrics) string) []string {
	out := []string{name}
	for _, m := range ms {
		out = append(out, cell(m))
	}
	return out
}

func rows(ms []Metrics) [][]string {
	header := []string{"metric"}
	for _, m := range ms {
		header = append(header, m.Label)
	}
	out := [][]string{
		header,
		row("change", ms, func(m Metrics) string { return m.Change }),
		row("basis", ms, func(m Metrics) string {
			if m.Legacy {
				return "inferred (legacy)"
			}
			return "recorded"
		}),
		row("weighed", ms, func(m Metrics) string { return m.Weighed.String() }),
		row("alternatives", ms, func(m Metrics) string { return fmt.Sprintf("%d/%d", m.Alts, len(m.Detail)) }),
		row("outcomes_measurable", ms, func(m Metrics) string { return m.Measured.String() }),
		row("traced", ms, func(m Metrics) string { return m.Traced.String() }),
		row("untested_outcomes", ms, func(m Metrics) string {
			if m.Outcomes == 0 {
				return "n/a"
			}
			return fmt.Sprint(m.Untested)
		}),
		row("vibe (failed lines)", ms, func(m Metrics) string { return fmt.Sprint(m.Vibe) }),
	}
	return out
}

func Table(ms []Metrics) string {
	var b strings.Builder
	tw := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	for _, r := range rows(ms) {
		fmt.Fprintln(tw, strings.Join(r, "\t"))
	}
	tw.Flush()
	for _, m := range ms {
		if len(m.Failed) == 0 {
			fmt.Fprintf(&b, "\n%s: no rubric line failed\n", m.Label)
			continue
		}
		fmt.Fprintf(&b, "\n%s failed: %s\n", m.Label, strings.Join(m.Failed, ", "))
	}
	return b.String()
}

func Compare(a, b Metrics) string {
	ms := []Metrics{a, b}
	var out strings.Builder
	tw := tabwriter.NewWriter(&out, 0, 0, 2, ' ', 0)
	for i, r := range rows(ms) {
		mark := ""
		if i > 1 && r[1] != r[2] {
			mark = "\t*"
		} else if i == 0 {
			mark = "\t"
		}
		fmt.Fprintln(tw, strings.Join(r, "\t")+mark)
	}
	tw.Flush()
	fixed, broke := diffFailed(a.Failed, b.Failed)
	fmt.Fprintf(&out, "\nfailing in %s only: %s\nfailing in %s only: %s\n", a.Label, listOrNone(fixed), b.Label, listOrNone(broke))
	return out.String()
}

func diffFailed(a, b []string) (onlyA, onlyB []string) {
	in := func(xs []string, x string) bool {
		for _, y := range xs {
			if x == y {
				return true
			}
		}
		return false
	}
	for _, x := range a {
		if !in(b, x) {
			onlyA = append(onlyA, x)
		}
	}
	for _, x := range b {
		if !in(a, x) {
			onlyB = append(onlyB, x)
		}
	}
	return
}

func listOrNone(xs []string) string {
	if len(xs) == 0 {
		return "none"
	}
	return strings.Join(xs, ", ")
}
