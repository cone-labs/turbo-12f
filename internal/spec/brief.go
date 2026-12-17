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
	Sections    map[string]string
	Lines       map[string]string
	ScreenLines map[string]string
}

func ParseVisualBrief(design string) VisualBrief {
	b := VisualBrief{Sections: map[string]string{}, Lines: map[string]string{}, ScreenLines: map[string]string{}}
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
			if current == "screens" {
				b.ScreenLines[strings.ToLower(m[1])] += m[2] + "\n"
			}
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

// WithoutRestated drops from design every labelled line whose label override also writes, with the lines that
// continue a dropped section, so a reader meets one Direction, one Palette and one line per screen.
func WithoutRestated(design, override string) string {
	set := map[string]bool{}
	for _, line := range strings.Split(override, "\n") {
		if m := briefLineRe.FindStringSubmatch(line); m != nil {
			set[strings.ToLower(m[1])] = true
		}
	}
	var kept []string
	dropping := ""
	for _, line := range strings.Split(design, "\n") {
		m := briefLineRe.FindStringSubmatch(line)
		switch {
		case m != nil && slices.Contains(briefLabels, strings.ToLower(m[1])):
			dropping = ""
			if label := strings.ToLower(m[1]); set[label] {
				dropping = label
				continue
			}
		case m != nil && set[strings.ToLower(m[1])]:
			continue
		case m != nil && dropping != "" && dropping != "screens":
			continue
		case m == nil && strings.HasPrefix(strings.TrimSpace(line), "#"):
			dropping = ""
		case m == nil && dropping != "" && strings.TrimSpace(line) != "":
			continue
		}
		kept = append(kept, line)
	}
	return strings.TrimSpace(strings.Join(kept, "\n"))
}

func (b VisualBrief) Complete() bool {
	return strings.TrimSpace(b.Sections["direction"]) != "" && strings.TrimSpace(b.Sections["palette"]) != ""
}
