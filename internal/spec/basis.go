package spec

import (
	"regexp"
	"strings"
)

const (
	saidNote      = "Said: in their own words"
	defaultedNote = "Defaulted: nobody weighed this"
	choseLead     = "Chose: "
	othersLead    = " (other options: "
)

var choseNoteRe = regexp.MustCompile(`^  - Chose: (.*?)(?: \(other options: (.*)\))?$`)

func tidyNote(s string) string {
	s = strings.ReplaceAll(oneLine(s), "; ", ", ")
	return strings.ReplaceAll(s, " - ", " – ")
}

// BasisNote says in plain words how a must-have was decided: what was chosen and what else was on offer, that the person said it, or that nobody weighed it.
func (m MustHave) BasisNote() string {
	switch m.Basis {
	case BasisSaid:
		return saidNote
	case BasisDefaulted:
		return defaultedNote
	case BasisChose:
		note := choseLead + oneLine(m.Quote)
		var others []string
		for _, a := range m.Alternatives {
			if a.Tradeoff == "" {
				others = append(others, tidyNote(a.Label))
				continue
			}
			others = append(others, tidyNote(a.Label)+" - "+tidyNote(a.Tradeoff))
		}
		if len(others) > 0 {
			note += othersLead + strings.Join(others, "; ") + ")"
		}
		return note
	}
	return ""
}

func renderMustHave(b *strings.Builder, label string, m MustHave) {
	if !m.Given() {
		b.WriteString("- **" + label + ":** " + notGiven + "\n")
		return
	}
	b.WriteString("- **" + label + ":** " + oneLine(m.Text) + "\n")
	if m.Quote != "" {
		b.WriteString("  - Your words: " + quoteMark + oneLine(m.Quote) + quoteMark + "\n")
	}
	if note := m.BasisNote(); note != "" {
		b.WriteString("  - " + note + "\n")
	}
}

func parseBasisNote(line string, m *MustHave) bool {
	switch line {
	case "  - " + saidNote:
		m.Basis = BasisSaid
		return true
	case "  - " + defaultedNote:
		m.Basis = BasisDefaulted
		return true
	}
	c := choseNoteRe.FindStringSubmatch(line)
	if c == nil {
		return false
	}
	m.Basis, m.Quote = BasisChose, c[1]
	if c[2] == "" {
		return true
	}
	for _, part := range strings.Split(c[2], "; ") {
		label, tradeoff, _ := strings.Cut(part, " - ")
		m.Alternatives = append(m.Alternatives, Alternative{Label: label, Tradeoff: tradeoff})
	}
	return true
}
