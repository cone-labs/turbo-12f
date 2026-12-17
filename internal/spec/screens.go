package spec

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

const (
	RuleScreenBrief              = "screen-brief"
	RuleScreenNoOutcome          = "screen-no-outcome"
	RuleScreenServesUnknown      = "screen-serves-unknown-outcome"
	RuleScreenNoPrimaryAction    = "screen-no-primary-action"
	RuleScreenActionLeadsNowhere = "screen-action-leads-nowhere"
	RuleScreenLabelMismatch      = "screen-label-mismatch"
	RuleGameRulesMissing         = "game-rules-missing"
	RuleOutcomeNoScreen          = "outcome-has-no-screen"

	screensHeading   = "Screens"
	gameRulesHeading = "Game rules"
	minHierarchy     = 2
)

type ScreenAction struct {
	Label   string `json:"label"`
	LeadsTo string `json:"leads_to,omitempty"`
	Effect  string `json:"effect,omitempty"`
}

type ScreenState struct {
	Name string `json:"name"`
	Sees string `json:"sees"`
}

type ScreenContent struct {
	Heading string   `json:"heading"`
	Words   []string `json:"words,omitempty"`
}

type ScreenControl struct {
	Label   string `json:"label"`
	Does    string `json:"does"`
	LeadsTo string `json:"leads_to,omitempty"`
	Game    bool   `json:"game,omitempty"`
}

type ScreenBrief struct {
	ID            string          `json:"id"`
	Title         string          `json:"title"`
	Serves        []string        `json:"serves,omitempty"`
	NoOutcome     string          `json:"no_outcome,omitempty"`
	Purpose       string          `json:"purpose"`
	PrimaryAction ScreenAction    `json:"primary_action"`
	Hierarchy     []string        `json:"hierarchy"`
	States        []ScreenState   `json:"states"`
	Content       ScreenContent   `json:"content"`
	Controls      []ScreenControl `json:"controls,omitempty"`
}

type GameRules struct {
	Start    string `json:"start"`
	Scoring  string `json:"scoring"`
	Ending   string `json:"ending"`
	Opponent string `json:"opponent"`
}

type ScreenRef struct {
	ID    string
	Title string
}

func (c Change) ScreenRefs() []ScreenRef {
	out := make([]ScreenRef, len(c.Screens))
	for i, s := range c.Screens {
		out[i] = ScreenRef{ID: s.ID, Title: oneLine(s.Title)}
	}
	return out
}

func (c Change) Screen(id string) (ScreenBrief, bool) {
	for _, s := range c.Screens {
		if s.ID == id {
			return s, true
		}
	}
	return ScreenBrief{}, false
}

func (g GameRules) missing() []string {
	var out []string
	for _, f := range []struct{ name, text string }{{"start", g.Start}, {"scoring", g.Scoring}, {"ending", g.Ending}, {"opponent", g.Opponent}} {
		if oneLine(f.text) == "" {
			out = append(out, f.name)
		}
	}
	return out
}

var (
	loremRe       = regexp.MustCompile(`(?i)\blorem ipsum\b|\bdolor sit amet\b|\b(?:heading|title|text|button|label|your (?:text|title|heading)) (?:goes )?here\b|\bplaceholder\b|\bsample text\b`)
	backLabelRe   = regexp.MustCompile(`(?i)^\s*(?:back to|return to|go back to|go to)\s+(.+?)\s*$`)
	screenWordsRe = regexp.MustCompile(`(?i)^(?:the\s+)?(.*?)(?:\s+(?:screen|page))?$`)
)

func screenName(s string) string {
	s = strings.Trim(oneLine(s), `"'“”‘’`)
	if m := screenWordsRe.FindStringSubmatch(s); m != nil && strings.TrimSpace(m[1]) != "" {
		s = m[1]
	}
	return strings.ToLower(strings.TrimSpace(strings.ReplaceAll(s, "-", " ")))
}

func (s ScreenBrief) named(target string) bool {
	t := screenName(target)
	return t != "" && (screenName(s.Title) == t || screenName(s.ID) == t)
}

func lintScreens(c Change, add func(rule, where, format string, args ...any)) {
	if len(c.Screens) == 0 {
		return
	}
	outcomes := map[string]bool{}
	var outcomeIDs []string
	for _, o := range c.Outcomes {
		if outcomeIDRe.MatchString(o.ID) && !outcomes[o.ID] {
			outcomes[o.ID] = true
			outcomeIDs = append(outcomeIDs, o.ID)
		}
	}
	byID := map[string]ScreenBrief{}
	var ids []string
	for _, s := range c.Screens {
		switch {
		case !screenIDRe.MatchString(s.ID):
			add(RuleScreenBrief, "screen "+s.ID, "the screen id %q must be lower-case words joined by dashes (home, game-over)", s.ID)
		case byID[s.ID].ID != "":
			add(RuleDuplicateID, "screen "+s.ID, "two screens have the id %s", s.ID)
		default:
			byID[s.ID] = s
			ids = append(ids, s.ID)
		}
	}
	idList := strings.Join(ids, ", ")
	served := map[string]bool{}
	gameScreen := ""
	for _, s := range c.Screens {
		where := "screen " + s.ID
		for _, id := range s.Serves {
			if outcomes[id] {
				served[id] = true
				continue
			}
			add(RuleScreenServesUnknown, where, "screen %s serves %q, which is not one of the outcomes (%s): fix the id or add the outcome", s.ID, id, strings.Join(outcomeIDs, ", "))
		}
		if len(s.Serves) == 0 && oneLine(s.NoOutcome) == "" {
			add(RuleScreenNoOutcome, where, "screen %s serves no outcome: list the outcome ids it serves in serves (%s), or for a system screen such as not-found leave serves empty and write why it exists in no_outcome (for example \"a lost visitor needs a way back\")", s.ID, strings.Join(outcomeIDs, ", "))
		}
		for _, f := range []struct{ name, text, example string }{
			{"title", s.Title, "the name the person sees, such as Game"},
			{"purpose", s.Purpose, "one sentence: what the person does here, such as \"Catch falling gifts for 60 seconds\""},
		} {
			if oneLine(f.text) == "" {
				add(RuleScreenBrief, where, "screen %s has no %s: write %s", s.ID, f.name, f.example)
			}
		}
		wordProblems(add, where, s.Purpose)
		seen := 0
		for _, h := range s.Hierarchy {
			if oneLine(h) != "" {
				seen++
			}
		}
		if seen < minHierarchy {
			add(RuleScreenBrief, where, "screen %s has %d hierarchy entries: list what the person sees first, second and third (for example \"the score and the clock\", \"the play field\", \"the pause button\")", s.ID, seen)
		}
		if len(s.States) == 0 {
			add(RuleScreenBrief, where, "screen %s has no states: list each state it can be in with what the person sees (a game: playing, paused, game over; a list: empty, loading, error), only those that apply", s.ID)
		}
		for _, st := range s.States {
			if oneLine(st.Name) == "" || oneLine(st.Sees) == "" {
				add(RuleScreenBrief, where, "screen %s has a state with no name or no description of what the person sees: write both", s.ID)
			}
		}
		if oneLine(s.Content.Heading) == "" {
			add(RuleScreenBrief, where, "screen %s has no heading in content: write the real words of its heading, not a placeholder", s.ID)
		}
		for _, w := range slices.Concat([]string{s.Title, s.Content.Heading, s.PrimaryAction.Label}, s.Content.Words) {
			if m := loremRe.FindString(w); m != "" {
				add(RuleScreenBrief, where, "screen %s uses the placeholder %q: write the real words the person reads (%q)", s.ID, m, oneLine(w))
			}
		}

		a := s.PrimaryAction
		switch {
		case oneLine(a.Label) == "" || (oneLine(a.LeadsTo) == "" && oneLine(a.Effect) == ""):
			add(RuleScreenNoPrimaryAction, where, "screen %s has no primary action: name the one control that matters most (its label) and where it leads: leads_to a screen id (%s) or an effect (for example \"starts a new 60-second round\")", s.ID, idList)
		case a.LeadsTo != "" && byID[a.LeadsTo].ID == "":
			add(RuleScreenActionLeadsNowhere, where, "the primary action %q of screen %s leads to %q, which is not a screen of this change (%s): fix the id or add that screen", oneLine(a.Label), s.ID, a.LeadsTo, idList)
		default:
			labelMismatch(c, add, where, s, a.Label, a.LeadsTo, byID)
		}

		for _, ct := range s.Controls {
			switch {
			case oneLine(ct.Label) == "" || oneLine(ct.Does) == "":
				add(RuleScreenBrief, where, "a control of screen %s has no label or no description of what it does: write the words on it and what happens when the person uses it", s.ID)
				continue
			case ct.LeadsTo != "" && byID[ct.LeadsTo].ID == "":
				add(RuleScreenActionLeadsNowhere, where, "the control %q of screen %s leads to %q, which is not a screen of this change (%s): fix the id or add that screen", oneLine(ct.Label), s.ID, ct.LeadsTo, idList)
				continue
			}
			labelMismatch(c, add, where, s, ct.Label, ct.LeadsTo, byID)
			if ct.Game && gameScreen == "" {
				gameScreen = s.ID
			}
		}
	}

	for _, id := range outcomeIDs {
		if !served[id] {
			add(RuleOutcomeNoScreen, "outcome "+id, "outcome %s is served by no screen: add it to the serves of the screen where the person gets it, or add the screen", id)
		}
	}

	if gameScreen != "" {
		var missing []string
		if c.GameRules == nil {
			missing = []string{"start", "scoring", "ending", "opponent"}
		} else {
			missing = c.GameRules.missing()
		}
		if len(missing) > 0 {
			add(RuleGameRulesMissing, "screen "+gameScreen, "screen %s has game controls but the change declares no game rules for %s: write game_rules with start (how a round starts), scoring (how points are scored), ending (what ends it) and opponent (what the opponent can do and when; \"none\" for a game without one)", gameScreen, strings.Join(missing, ", "))
		}
	}
}

func labelMismatch(c Change, add func(rule, where, format string, args ...any), where string, from ScreenBrief, label, leadsTo string, byID map[string]ScreenBrief) {
	m := backLabelRe.FindStringSubmatch(label)
	if m == nil {
		return
	}
	target := m[1]
	if dest, ok := byID[leadsTo]; ok {
		if dest.named(target) {
			return
		}
		add(RuleScreenLabelMismatch, where, "the control %q on screen %s says it goes to %q but leads to %s (%q): lead it to the screen its label names, or rename it to say where it really goes (for example \"Back to %s\")", oneLine(label), from.ID, oneLine(target), dest.ID, oneLine(dest.Title), oneLine(dest.Title))
		return
	}
	for _, s := range c.Screens {
		if s.named(target) {
			add(RuleScreenLabelMismatch, where, "the control %q on screen %s says it goes to the screen %s but leads nowhere: set leads_to to %s", oneLine(label), from.ID, s.ID, s.ID)
			return
		}
	}
}

func cell(s string) string { return strings.ReplaceAll(oneLine(s), "|", "/") }

func actionWhere(a ScreenAction) string {
	switch {
	case oneLine(a.LeadsTo) != "" && oneLine(a.Effect) != "":
		return fmt.Sprintf("`%s`: %s", a.LeadsTo, oneLine(a.Effect))
	case oneLine(a.LeadsTo) != "":
		return "`" + a.LeadsTo + "`"
	}
	return oneLine(a.Effect)
}

func writeSRSScreens(b *strings.Builder, c Change) {
	if len(c.Screens) == 0 {
		return
	}
	b.WriteString("- **Screens** (the design brief of each one is in `design.md`):\n\n")
	b.WriteString("| Screen | Title | Serves | Primary action | Leads to |\n|---|---|---|---|---|\n")
	for _, s := range c.Screens {
		serves := joinOrNone(s.Serves)
		fmt.Fprintf(b, "| `%s` | %s | %s | %s | %s |\n", s.ID, cell(s.Title), serves, cell(s.PrimaryAction.Label), cell(actionWhere(s.PrimaryAction)))
	}
}

func screensServing(c Change, outcomeID string) []string {
	var out []string
	for _, s := range c.Screens {
		if slices.Contains(s.Serves, outcomeID) {
			out = append(out, s.ID)
		}
	}
	return out
}

func stepScreenIDs(c Change, s UATStep) []string {
	if len(c.Screens) == 0 {
		return nil
	}
	var terms []Term
	for _, t := range c.Glossary {
		if t.Screen != "" {
			if _, ok := c.Screen(t.Screen); ok {
				terms = append(terms, t)
			}
		}
	}
	var out []string
	for _, t := range StepScreens(s.Start+" "+s.Do+" "+s.Expect, terms) {
		if !slices.Contains(out, t.Screen) {
			out = append(out, t.Screen)
		}
	}
	return out
}

func renderScreens(b *strings.Builder, c Change) {
	if len(c.Screens) == 0 && c.GameRules == nil {
		return
	}
	b.WriteString("\n## " + screensHeading + "\n")
	if g := c.GameRules; g != nil {
		fmt.Fprintf(b, "\n### %s\n\n- **Round start:** %s\n- **Scoring:** %s\n- **Ending:** %s\n- **Opponent:** %s\n",
			gameRulesHeading, oneLine(g.Start), oneLine(g.Scoring), oneLine(g.Ending), oneLine(g.Opponent))
	}
	for _, s := range c.Screens {
		fmt.Fprintf(b, "\n### %s: %s\n\n", oneLine(s.ID), oneLine(s.Title))
		if len(s.Serves) > 0 {
			fmt.Fprintf(b, "- **Serves:** %s\n", strings.Join(s.Serves, ", "))
		} else {
			b.WriteString("- **Serves:** none\n")
		}
		if r := oneLine(s.NoOutcome); r != "" {
			fmt.Fprintf(b, "- **No outcome because:** %s\n", r)
		}
		fmt.Fprintf(b, "- **Purpose:** %s\n- **Primary action:** %s\n", oneLine(s.Purpose), oneLine(s.PrimaryAction.Label))
		if v := oneLine(s.PrimaryAction.LeadsTo); v != "" {
			fmt.Fprintf(b, "  - **Leads to:** %s\n", v)
		}
		if v := oneLine(s.PrimaryAction.Effect); v != "" {
			fmt.Fprintf(b, "  - **Effect:** %s\n", v)
		}
		b.WriteString("- **Hierarchy:**\n")
		for _, h := range s.Hierarchy {
			fmt.Fprintf(b, "  - %s\n", oneLine(h))
		}
		b.WriteString("- **States:**\n")
		for _, st := range s.States {
			fmt.Fprintf(b, "  - **%s:** %s\n", oneLine(st.Name), oneLine(st.Sees))
		}
		fmt.Fprintf(b, "- **Content:**\n  - **Heading:** %s\n", oneLine(s.Content.Heading))
		for _, w := range s.Content.Words {
			fmt.Fprintf(b, "  - **Words:** %s\n", oneLine(w))
		}
		if len(s.Controls) > 0 {
			b.WriteString("- **Controls:**\n")
			for _, ct := range s.Controls {
				fmt.Fprintf(b, "  - **%s:** %s\n", oneLine(ct.Label), oneLine(ct.Does))
				if v := oneLine(ct.LeadsTo); v != "" {
					fmt.Fprintf(b, "    - **Leads to:** %s\n", v)
				}
				if ct.Game {
					b.WriteString("    - **Game control:** yes\n")
				}
			}
		}
	}
}

func ScreensView(c Change) string {
	var b strings.Builder
	renderScreens(&b, c)
	return strings.TrimSpace(b.String())
}

func withScreens(design string, c Change) string {
	section := ScreensView(c)
	if section != "" {
		design, _, _ = splitScreens(design)
	}
	design = strings.TrimSpace(design)
	switch {
	case section == "":
		return design
	case design == "":
		return section
	}
	return design + "\n\n" + section
}

var (
	bulletRe       = regexp.MustCompile(`^( *)- (.*)$`)
	bulletKeyRe    = regexp.MustCompile(`^\*\*(.+?):\*\*(?: (.*))?$`)
	screenHeadRe   = regexp.MustCompile(`^### ([^\s:]+):(?: (.*))?$`)
	screenOutcomes = regexp.MustCompile(`\s*,\s*`)
)

func splitScreens(text string) (design string, screens []ScreenBrief, rules *GameRules) {
	var kept, section []string
	in := false
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimRight(line, " \t\r")
		switch {
		case trimmed == "## "+screensHeading:
			in = true
		case in && strings.HasPrefix(trimmed, "## "):
			in = false
			kept = append(kept, line)
		case in:
			section = append(section, trimmed)
		default:
			kept = append(kept, line)
		}
	}
	design = strings.TrimSpace(strings.Join(kept, "\n"))
	screens, rules = parseScreens(section)
	return design, screens, rules
}

func parseScreens(lines []string) ([]ScreenBrief, *GameRules) {
	var screens []ScreenBrief
	var rules *GameRules
	var cur *ScreenBrief
	inRules := false
	field, sub := "", ""
	for _, line := range lines {
		if strings.HasPrefix(line, "### ") {
			inRules, cur, field, sub = false, nil, "", ""
			if strings.TrimSpace(line[4:]) == gameRulesHeading {
				inRules = true
				rules = &GameRules{}
				continue
			}
			if m := screenHeadRe.FindStringSubmatch(line); m != nil {
				screens = append(screens, ScreenBrief{ID: m[1], Title: m[2]})
				cur = &screens[len(screens)-1]
			}
			continue
		}
		bm := bulletRe.FindStringSubmatch(line)
		if bm == nil {
			continue
		}
		indent, raw := len(bm[1]), bm[2]
		key, value := "", raw
		if km := bulletKeyRe.FindStringSubmatch(raw); km != nil {
			key, value = km[1], km[2]
		}
		switch {
		case inRules && indent == 0:
			switch strings.ToLower(key) {
			case "round start":
				rules.Start = value
			case "scoring":
				rules.Scoring = value
			case "ending":
				rules.Ending = value
			case "opponent":
				rules.Opponent = value
			}
		case cur == nil:
		case indent == 0:
			field, sub = strings.ToLower(key), ""
			switch field {
			case "serves":
				if v := strings.TrimSpace(value); v != "" && v != "none" {
					cur.Serves = screenOutcomes.Split(v, -1)
				}
			case "no outcome because":
				cur.NoOutcome = value
			case "purpose":
				cur.Purpose = value
			case "primary action":
				cur.PrimaryAction.Label = value
			}
		case indent == 2:
			switch field {
			case "primary action":
				switch strings.ToLower(key) {
				case "leads to":
					cur.PrimaryAction.LeadsTo = value
				case "effect":
					cur.PrimaryAction.Effect = value
				}
			case "hierarchy":
				cur.Hierarchy = append(cur.Hierarchy, raw)
			case "states":
				cur.States = append(cur.States, ScreenState{Name: key, Sees: value})
			case "content":
				switch strings.ToLower(key) {
				case "heading":
					cur.Content.Heading = value
				case "words":
					cur.Content.Words = append(cur.Content.Words, value)
				}
			case "controls":
				cur.Controls = append(cur.Controls, ScreenControl{Label: key, Does: value})
				sub = "control"
			}
		case indent == 4 && field == "controls" && sub == "control" && len(cur.Controls) > 0:
			ct := &cur.Controls[len(cur.Controls)-1]
			switch strings.ToLower(key) {
			case "leads to":
				ct.LeadsTo = value
			case "game control":
				ct.Game = strings.TrimSpace(value) == "yes"
			}
		}
	}
	return screens, rules
}
