package rolecontext

import (
	"strings"
	"testing"

	"github.com/cone-labs/turbo-12f/assets"
)

func TestUpfrontPromptContract(t *testing.T) {
	ctxPrompt, err := assets.Files.ReadFile(PromptFile)
	if err != nil {
		t.Fatalf("read %s: %v", PromptFile, err)
	}
	ctxText := string(ctxPrompt)
	for _, want := range []string{
		"once the person confirms",
		"state transitions",
		"existing-repo",
		"never silently rename",
		"stage select",
		"with their role named",
		"zero questions once building starts",
		"outside technical mode, never ask about frameworks",
		"put each such choice in `decided`",
		"`message` names every decision that is new or changed",
		"`concern` in exactly the same words",
		"choices that shape the product",
		"`tradeoff`",
		"differ in genre, mechanic and goal",
		"never present the idea the request listed first as the only real option",
		"\"help me choose\"",
		"- `screens`: once `pages` and `core_journey` are given",
		"back to <screen>",
		"`game_rules`",
		"every outcome is served by at least one screen",
	} {
		if !strings.Contains(strings.ToLower(ctxText), want) {
			t.Errorf("%s missing upfront contract phrase %q", PromptFile, want)
		}
	}
	for _, gone := range []string{"takes your last recommendation"} {
		if strings.Contains(strings.ToLower(ctxText), gone) {
			t.Errorf("%s still lets a hand-back fill pages or look: %q", PromptFile, gone)
		}
	}

	for mode, wants := range map[Mode][]string{
		ModeDaily:     {"fewest questions", "### never ask", "user stories", "kpi", "on this device only", "help me choose"},
		ModeTechnical: {"p95", "kb gzipped", "coverage", "requests per second", "uptime", "the current stable release", "`quality` capability", "defaulted"},
		ModeBusiness:  {"kpis with targets", "stakeholders", "risks and mitigations", "change management", "rollout", "never ask who approves", "defaulted"},
	} {
		raw, err := assets.Files.ReadFile(modePromptFile(mode))
		if err != nil {
			t.Fatalf("read the %s mode section: %v", mode, err)
		}
		text := strings.ToLower(string(raw))
		for _, want := range append(wants, "decide yourself and announce in `decided`") {
			if !strings.Contains(text, want) {
				t.Errorf("%s missing %s mode contract phrase %q", modePromptFile(mode), mode, want)
			}
		}
	}

	judgePrompt, err := assets.Files.ReadFile(JudgePromptFile)
	if err != nil {
		t.Fatalf("read %s: %v", JudgePromptFile, err)
	}
	judgeText := string(judgePrompt)
	for _, want := range []string{
		"escalate mid-run",
		"open product decision",
	} {
		if !strings.Contains(strings.ToLower(judgeText), want) {
			t.Errorf("%s missing spec-judge contract phrase %q", JudgePromptFile, want)
		}
	}
}

func TestDesignerPromptContract(t *testing.T) {
	raw, err := assets.Files.ReadFile(designerPromptFile)
	if err != nil {
		t.Fatalf("read %s: %v", designerPromptFile, err)
	}
	for _, want := range []string{"`<screens>`", "add or remove a screen or a control", "written against that screen's brief"} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("%s missing screen-brief contract phrase %q", designerPromptFile, want)
		}
	}
}
