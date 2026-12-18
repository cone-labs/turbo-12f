package rolecontext

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/cone-labs/turbo-12f/internal/spec"
)

const screenBriefForm = "write change.screens: one entry per page or screen, each with its id (the glossary screen id), title, serves (outcome ids, or no_outcome for a system screen), purpose (one sentence), primary_action (label, and leads_to a screen id or an effect), hierarchy (what is seen first, second, third), states, content (the real words) and controls (every control with its label and what it does); for a game also game_rules (start, scoring, ending, opponent)"

func (st *state) screenBriefGap(mock *MockUISpec, c spec.Change, mh spec.MustHaves) string {
	if len(c.Screens) > 0 || spec.GuardsOnly(c) || !mh.Pages.Given() || !mh.CoreJourney.Given() {
		return ""
	}
	if mock == nil && st.Project != nil || !isUIProject(st.ProjectType, mock) {
		return ""
	}
	return "a UI project needs a brief for every screen before it can start, and change.screens is empty: " + screenBriefForm
}

var (
	quotedWordRe  = regexp.MustCompile(`"([^"\n]+)"|“([^”\n]+)”`)
	controlWordRe = regexp.MustCompile(`(?i)\b(?:buttons?|controls?|links?|toggles?|tabs?|menu items?)\b`)
)

func screenWords(s spec.ScreenBrief) []string {
	words := []string{s.Title, s.Purpose, s.Content.Heading, s.PrimaryAction.Label, s.PrimaryAction.Effect}
	words = append(words, s.Content.Words...)
	words = append(words, s.Hierarchy...)
	for _, st := range s.States {
		words = append(words, st.Name, st.Sees)
	}
	for _, c := range s.Controls {
		words = append(words, c.Label, c.Does)
	}
	return words
}

func controlWords(s spec.ScreenBrief) []string {
	words := []string{s.PrimaryAction.Label}
	for _, c := range s.Controls {
		words = append(words, c.Label)
	}
	return words
}

func containsWords(haystack []string, needle string) bool {
	n := normalize(needle)
	return slices.ContainsFunc(haystack, func(h string) bool { return strings.Contains(normalize(h), n) })
}

func checkDesignAgainstScreens(screens []spec.ScreenBrief, brief string) error {
	if len(screens) == 0 {
		return nil
	}
	byID := make(map[string]spec.ScreenBrief, len(screens))
	ids := make([]string, len(screens))
	for i, s := range screens {
		byID[s.ID], ids[i] = s, s.ID
	}
	lines := spec.ParseVisualBrief(brief).ScreenLines
	var problems []string
	for id := range lines {
		if _, ok := byID[id]; !ok {
			problems = append(problems, fmt.Sprintf("Screens: %q is not a screen of the screen brief (%s); the design may not add a screen (every other labelled line goes before the Screens: line)", id, strings.Join(ids, ", ")))
		}
	}
	for _, id := range ids {
		line := lines[id]
		for clause := range strings.SplitSeq(line, "\n") {
			if !controlWordRe.MatchString(clause) {
				continue
			}
			for _, m := range quotedWordRe.FindAllStringSubmatch(clause, -1) {
				if w := m[1] + m[2]; !containsWords(controlWords(byID[id]), w) {
					problems = append(problems, fmt.Sprintf("screens line %q names the control %q, which the screen brief does not have; the design may not add a control (it has: %s)", id, w, strings.Join(controlWords(byID[id]), ", ")))
				}
			}
		}
	}
	slices.Sort(problems)
	if len(problems) > 0 {
		return fmt.Errorf("brief: the design is written against the screen briefs:\n- %s", strings.Join(problems, "\n- "))
	}
	return nil
}
