package closure

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/huyle-gradion/turbo-12f/internal/rules"
	"github.com/huyle-gradion/turbo-12f/internal/schema"
)

const systemPrompt = `You run the closure of a software factory run: a short agile retrospective.
You get the facts of one finished run as JSON: the parts that were built, send-backs with their findings, blocks and how they were resolved, questions asked mid-run, retried steps, tool errors, and time and cost per role.

Rules:
- Use only the facts. Name the part, role or step a point is about. Never invent events.
- went_well: what worked, with the evidence.
- failures: every send-back, block or retry cluster that cost time, what went wrong and how it was overcome (or "not overcome").
- improvements: concrete changes for the next run of this project.
- project_rules: at most five short rules that would have prevented a failure in this project. A title (one line) and a description (what to do and why). Skip a rule already listed as known.
- factory_lessons: at most five lessons about the factory itself (roles, prompts, checks), not about this project.
- Lists may be empty when there is nothing true to say.
- Finish by calling ` + ToolName + ` once.`

func argsSchema() schema.S {
	item := schema.Object(map[string]any{
		"title":       schema.Described(schema.Text(), "one line"),
		"description": schema.Described(schema.Text(), "what to do and why"),
	}, "title", "description")
	return schema.Object(map[string]any{
		"summary":   schema.Described(schema.Text(), "two to four sentences on what was built and how the run went"),
		"went_well": schema.Array(schema.Text(), maxList),
		"failures": schema.Array(schema.Object(map[string]any{
			"what":         schema.Text(),
			"how_overcome": schema.Text(),
		}, "what", "how_overcome"), maxList),
		"improvements":    schema.Array(schema.Text(), maxList),
		"project_rules":   schema.Array(item, maxRules),
		"factory_lessons": schema.Array(item, maxRules),
	}, "summary", "went_well", "failures", "improvements", "project_rules", "factory_lessons")
}

func checkAnswer(tool string, args map[string]any, facts Facts) (*Answer, string) {
	if tool != ToolName {
		return nil, fmt.Sprintf("the only answer is %s, not %q", ToolName, tool)
	}
	a, err := schema.Decode[Answer](ToolName, argsSchema(), args)
	if err != nil {
		return nil, err.Error()
	}
	var problems []string
	if facts.Hard() && len(a.Failures) == 0 {
		problems = append(problems, fmt.Sprintf("the run had %d send-back(s), %d block(s) and %d retry(ies): list them under failures with how each was overcome",
			len(facts.SendBacks), len(facts.Blocks), len(facts.Retries)))
	}
	for _, list := range []struct {
		name  string
		items []Item
	}{{"project_rules", a.ProjectRules}, {"factory_lessons", a.FactoryLessons}} {
		name, items := list.name, list.items
		seen := map[string]bool{}
		for i, it := range items {
			it.Title, it.Description = strings.TrimSpace(it.Title), strings.TrimSpace(it.Description)
			items[i] = it
			switch {
			case len(it.Title) > rules.MaxTitleLen:
				problems = append(problems, fmt.Sprintf("%s[%d]: the title is longer than %d characters", name, i, rules.MaxTitleLen))
			case strings.Contains(it.Title, "\n"):
				problems = append(problems, fmt.Sprintf("%s[%d]: the title is one line", name, i))
			case seen[rules.NormalTitle(it.Title)]:
				problems = append(problems, fmt.Sprintf("%s[%d]: %q repeats an earlier title", name, i, it.Title))
			}
			if len(it.Description) > rules.MaxDescLen {
				problems = append(problems, fmt.Sprintf("%s[%d]: the description is longer than %d characters", name, i, rules.MaxDescLen))
			}
			seen[rules.NormalTitle(it.Title)] = true
		}
	}
	if len(problems) > 0 {
		return nil, strings.Join(problems, "\n")
	}
	a.Summary = strings.TrimSpace(a.Summary)
	a.WentWell, a.Improvements = nonNil(a.WentWell), nonNil(a.Improvements)
	if a.Failures == nil {
		a.Failures = []Failure{}
	}
	if a.ProjectRules == nil {
		a.ProjectRules = []Item{}
	}
	if a.FactoryLessons == nil {
		a.FactoryLessons = []Item{}
	}
	return &a, ""
}

func nonNil(xs []string) []string {
	if xs == nil {
		return []string{}
	}
	return xs
}

func prompt(f Facts, known []rules.Rule) string {
	raw, _ := json.MarshalIndent(f, "", "  ")
	var b strings.Builder
	fmt.Fprintf(&b, "Closure of request %s.\n\n<facts>\n%s\n</facts>\n", f.Request, raw)
	if len(known) > 0 {
		b.WriteString("\nKnown rules (do not propose these again):\n")
		for _, r := range known {
			fmt.Fprintf(&b, "- %s\n", r.Title)
		}
	}
	return b.String()
}
