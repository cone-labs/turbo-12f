package spec

import (
	"regexp"
	"slices"
	"strings"
)

var (
	briefLabels = []string{"direction", "palette", "typography", "composition", "art", "screens"}

	briefLineRe = regexp.MustCompile("(?i)^\\s*(?:[-*]\\s+)?(?:\\*\\*)?`?([a-z][a-z0-9-]*)`?(?:\\*\\*)?\\s*:(?:\\*\\*)?\\s*(.*)$")
)

type VisualBrief struct {
	Sections map[string]string
	Lines    map[string]string
}

func ParseVisualBrief(design string) VisualBrief {
	b := VisualBrief{Sections: map[string]string{}, Lines: map[string]string{}}
	current := ""
	for _, line := range strings.Split(design, "\n") {
		m := briefLineRe.FindStringSubmatch(line)
		switch {
		case m != nil && slices.Contains(briefLabels, strings.ToLower(m[1])):
			current = strings.ToLower(m[1])
			b.Sections[current] += m[2] + "\n"
			continue
		case m != nil:
			b.Lines[strings.ToLower(m[1])] += m[2] + "\n"
		case strings.HasPrefix(strings.TrimSpace(line), "#"):
			current = ""
			continue
		}
		if current != "" {
			b.Sections[current] += line + "\n"
		}
	}
	return b
}

func (b VisualBrief) Complete() bool {
	return strings.TrimSpace(b.Sections["direction"]) != "" && strings.TrimSpace(b.Sections["palette"]) != ""
}
