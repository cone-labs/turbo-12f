package spec_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/spec"
)

func bakeryScreens() []spec.ScreenBrief {
	return []spec.ScreenBrief{{
		ID: "home", Title: "Home", Serves: []string{"O1"},
		Purpose:       "Read the newest post of the bakery.",
		PrimaryAction: spec.ScreenAction{Label: "Read the newest post", LeadsTo: "post-page"},
		Hierarchy:     []string{"the newest post title and date", "the list of older posts", "the opening hours"},
		States:        []spec.ScreenState{{Name: "empty", Sees: "the words No posts yet"}, {Name: "list", Sees: "posts newest first"}},
		Content:       spec.ScreenContent{Heading: "The bakery journal", Words: []string{"No posts yet"}},
		Controls:      []spec.ScreenControl{{Label: "Read the newest post", Does: "opens the newest post", LeadsTo: "post-page"}},
	}, {
		ID: "post-page", Title: "Post", Serves: []string{"O1"},
		Purpose:       "Read one post to the end.",
		PrimaryAction: spec.ScreenAction{Label: "Back to Home", LeadsTo: "home"},
		Hierarchy:     []string{"the post title", "the date", "the text in one column"},
		States:        []spec.ScreenState{{Name: "found", Sees: "the title, the date and the text"}},
		Content:       spec.ScreenContent{Heading: "The post's own title"},
		Controls:      []spec.ScreenControl{{Label: "Back to Home", Does: "returns to the list of posts", LeadsTo: "home"}},
	}}
}

func bakeryWithScreens() spec.Change {
	c := bakery()
	c.Screens = bakeryScreens()
	return c
}

func christmasGame() spec.Change {
	c := bakery()
	c.ID = "christmas-catch"
	c.Outcomes = []spec.Outcome{{
		ID: "O1", Statement: "A child plays a round in under a minute", Persona: "child",
		Task: "catches falling gifts", Measure: "sees the final score and a Play Again button after 60 seconds",
	}}
	c.Capabilities[0].Requirements[0].Serves = []string{"O1"}
	c.Screens = []spec.ScreenBrief{{
		ID: "title", Title: "Christmas Catch", Serves: []string{"O1"},
		Purpose:       "Start a round.",
		PrimaryAction: spec.ScreenAction{Label: "Play", LeadsTo: "game"},
		Hierarchy:     []string{"the game name", "the Play button"},
		States:        []spec.ScreenState{{Name: "idle", Sees: "the name and the Play button"}},
		Content:       spec.ScreenContent{Heading: "Christmas Catch", Words: []string{"Catch the gifts"}},
		Controls:      []spec.ScreenControl{{Label: "Play", Does: "starts a round", LeadsTo: "game"}},
	}, {
		ID: "game", Title: "Game", Serves: []string{"O1"},
		Purpose:       "Catch falling gifts for 60 seconds.",
		PrimaryAction: spec.ScreenAction{Label: "Pause", Effect: "pauses the round"},
		Hierarchy:     []string{"the score and the clock", "the play field", "the pause button"},
		States:        []spec.ScreenState{{Name: "playing", Sees: "gifts falling"}, {Name: "paused", Sees: "the Pause screen over the field"}},
		Content:       spec.ScreenContent{Heading: "Score", Words: []string{"Time left"}},
		Controls: []spec.ScreenControl{
			{Label: "Move left", Does: "moves the basket left", Game: true},
			{Label: "Move right", Does: "moves the basket right", Game: true},
			{Label: "Pause", Does: "pauses the round", LeadsTo: "pause"},
		},
	}, {
		ID: "pause", Title: "Paused", Serves: []string{"O1"},
		Purpose:       "Stop the round and choose what to do next.",
		PrimaryAction: spec.ScreenAction{Label: "Back to Game", LeadsTo: "game"},
		Hierarchy:     []string{"the word Paused", "the Back to Game button"},
		States:        []spec.ScreenState{{Name: "paused", Sees: "the round frozen behind a dark layer"}},
		Content:       spec.ScreenContent{Heading: "Paused"},
		Controls: []spec.ScreenControl{
			{Label: "Back to Game", Does: "resumes the round where it stopped", LeadsTo: "game"},
			{Label: "Back to Christmas Catch", Does: "abandons the round", LeadsTo: "title"},
		},
	}, {
		ID: "game-over", Title: "Game over", Serves: []string{"O1"},
		Purpose:       "See the final score and start again.",
		PrimaryAction: spec.ScreenAction{Label: "Play Again", Effect: "starts a new 60-second round"},
		Hierarchy:     []string{"the final score", "the Play Again button"},
		States:        []spec.ScreenState{{Name: "game over", Sees: "the final score and a Play Again button"}},
		Content:       spec.ScreenContent{Heading: "Game over"},
	}}
	c.GameRules = &spec.GameRules{
		Start:    "a round starts when the person presses Play and lasts 60 seconds",
		Scoring:  "each caught gift scores 10 points; a missed gift scores nothing",
		Ending:   "the clock reaching 0 ends the round and opens Game over",
		Opponent: "none: the person plays alone",
	}
	return c
}

func TestAScreenBriefThatFollowsEveryRulePasses(t *testing.T) {
	for name, c := range map[string]spec.Change{"bakery": bakeryWithScreens(), "game": christmasGame()} {
		if ps := spec.Lint(c); len(ps) != 0 {
			t.Errorf("%s: %v", name, ps)
		}
	}
}

func TestScreenRules(t *testing.T) {
	cases := []struct {
		name    string
		game    bool
		mutate  func(*spec.Change)
		rule    string
		message string
	}{
		{"screen serves nothing and says nothing", false, func(c *spec.Change) { c.Screens[0].Serves = nil }, spec.RuleScreenNoOutcome,
			"screen home serves no outcome: list the outcome ids it serves in serves (O1), or for a system screen such as not-found leave serves empty and write why it exists in no_outcome"},
		{"screen serves an unknown outcome", false, func(c *spec.Change) { c.Screens[0].Serves = []string{"O1", "O9"} }, spec.RuleScreenServesUnknown, `serves "O9"`},
		{"no primary action", false, func(c *spec.Change) { c.Screens[0].PrimaryAction = spec.ScreenAction{} }, spec.RuleScreenNoPrimaryAction,
			"screen home has no primary action: name the one control that matters most"},
		{"primary action leads nowhere in words", false, func(c *spec.Change) { c.Screens[0].PrimaryAction.LeadsTo = "" }, spec.RuleScreenNoPrimaryAction, "leads_to a screen id (home, post-page) or an effect"},
		{"primary action names a screen that does not exist", false, func(c *spec.Change) { c.Screens[0].PrimaryAction.LeadsTo = "menu" }, spec.RuleScreenActionLeadsNowhere,
			`the primary action "Read the newest post" of screen home leads to "menu", which is not a screen of this change (home, post-page)`},
		{"control names a screen that does not exist", false, func(c *spec.Change) { c.Screens[1].Controls[0].LeadsTo = "start" }, spec.RuleScreenActionLeadsNowhere,
			`the control "Back to Home" of screen post-page leads to "start"`},
		{"back to game goes to the title screen", true, func(c *spec.Change) {
			c.Screens[2].PrimaryAction.LeadsTo = "title"
			c.Screens[2].Controls[0].LeadsTo = "title"
		}, spec.RuleScreenLabelMismatch,
			`the control "Back to Game" on screen pause says it goes to "Game" but leads to title ("Christmas Catch"): lead it to the screen its label names, or rename it to say where it really goes (for example "Back to Christmas Catch")`},
		{"back label that leads nowhere", true, func(c *spec.Change) { c.Screens[2].Controls[0].LeadsTo = "" }, spec.RuleScreenLabelMismatch, "set leads_to to game"},
		{"return to a screen of another name", false, func(c *spec.Change) { c.Screens[1].PrimaryAction.Label = "Return to Shop" }, spec.RuleScreenLabelMismatch, `says it goes to "Shop" but leads to home ("Home")`},
		{"game controls without rules", true, func(c *spec.Change) { c.GameRules = nil }, spec.RuleGameRulesMissing,
			"screen game has game controls but the change declares no game rules for start, scoring, ending, opponent"},
		{"game rules without an opponent line", true, func(c *spec.Change) { c.GameRules.Opponent = " " }, spec.RuleGameRulesMissing, "game rules for opponent"},
		{"outcome no screen serves", false, func(c *spec.Change) {
			c.Outcomes = append(c.Outcomes, spec.Outcome{ID: "O2", Statement: "Rosa publishes", Persona: "Rosa", Task: "writes a post", Measure: "sees the post on the home page"})
			c.Capabilities[0].Requirements[1].Serves = []string{"O2"}
			c.Capabilities[0].Requirements[1].Scenarios = []spec.Scenario{{ID: "BLOG-SC-003", Name: "Rosa publishes", Given: []string{"Rosa wrote a post"}, When: []string{"Rosa presses Publish"}, Then: []string{"the page says Published"}}}
		}, spec.RuleOutcomeNoScreen, "outcome O2 is served by no screen: add it to the serves of the screen where the person gets it, or add the screen"},
		{"screen without a purpose", false, func(c *spec.Change) { c.Screens[0].Purpose = "" }, spec.RuleScreenBrief, "screen home has no purpose"},
		{"hierarchy with one entry", false, func(c *spec.Change) { c.Screens[0].Hierarchy = []string{"the list"} }, spec.RuleScreenBrief, "screen home has 1 hierarchy entries"},
		{"no states", false, func(c *spec.Change) { c.Screens[0].States = nil }, spec.RuleScreenBrief, "screen home has no states"},
		{"lorem ipsum content", false, func(c *spec.Change) { c.Screens[0].Content.Heading = "Lorem ipsum dolor sit amet" }, spec.RuleScreenBrief, `uses the placeholder "Lorem ipsum"`},
		{"no heading", false, func(c *spec.Change) { c.Screens[0].Content.Heading = "" }, spec.RuleScreenBrief, "has no heading in content"},
		{"control without words", false, func(c *spec.Change) { c.Screens[0].Controls[0].Does = "" }, spec.RuleScreenBrief, "has no label or no description of what it does"},
		{"duplicate screen id", false, func(c *spec.Change) { c.Screens[1].ID = "home" }, spec.RuleDuplicateID, "two screens have the id home"},
		{"vague purpose", false, func(c *spec.Change) { c.Screens[0].Purpose = "Quickly read the news." }, spec.RuleVague, "cannot be tested"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := bakeryWithScreens()
			if tc.game {
				c = christmasGame()
			}
			tc.mutate(&c)
			ps := problemsOf(c, tc.rule)
			if len(ps) == 0 {
				t.Fatalf("want rule %s, got %v", tc.rule, rules(spec.Lint(c)))
			}
			if !strings.Contains(ps[0].Message, tc.message) {
				t.Fatalf("message %q does not say %q", ps[0].Message, tc.message)
			}
		})
	}
}

func TestLabelsThatNameTheScreenTheyLeadToPass(t *testing.T) {
	for _, label := range []string{"Back to Game", "Go to the Game screen", "return to game", "Back to Game page"} {
		c := christmasGame()
		c.Screens[2].Controls[0].Label = label
		if ps := problemsOf(c, spec.RuleScreenLabelMismatch); len(ps) != 0 {
			t.Errorf("%q refused: %v", label, ps)
		}
	}
	c := christmasGame()
	c.Screens[3].PrimaryAction.Label = "Go to Wherever"
	c.Screens[3].PrimaryAction.LeadsTo, c.Screens[3].PrimaryAction.Effect = "", "opens the share sheet"
	if ps := problemsOf(c, spec.RuleScreenLabelMismatch); len(ps) != 0 {
		t.Errorf("a label that names no screen and leads to none was refused: %v", ps)
	}
}

func TestASystemScreenNeedsNoOutcomeButSaysWhy(t *testing.T) {
	c := bakeryWithScreens()
	c.Screens = append(c.Screens, spec.ScreenBrief{
		ID: "not-found", Title: "Not found", NoOutcome: "a lost visitor needs a way back",
		Purpose:       "Find the way back after a wrong address.",
		PrimaryAction: spec.ScreenAction{Label: "Back to Home", LeadsTo: "home"},
		Hierarchy:     []string{"the message", "the Back to Home button"},
		States:        []spec.ScreenState{{Name: "shown", Sees: "the words This page does not exist"}},
		Content:       spec.ScreenContent{Heading: "This page does not exist"},
	})
	if ps := spec.Lint(c); len(ps) != 0 {
		t.Fatalf("a system screen with a reason was refused: %v", ps)
	}
	c.Screens[2].NoOutcome = ""
	if len(problemsOf(c, spec.RuleScreenNoOutcome)) != 1 {
		t.Fatalf("a system screen without a reason was accepted: %v", rules(spec.Lint(c)))
	}
}

func TestAChangeWithoutScreensBreaksNoScreenRule(t *testing.T) {
	c := bakery()
	for _, p := range spec.Lint(c) {
		if strings.HasPrefix(p.Rule, "screen-") || p.Rule == spec.RuleOutcomeNoScreen || p.Rule == spec.RuleGameRulesMissing {
			t.Fatalf("a change with no screens broke %s", p)
		}
	}
}

func TestScreenBriefsSurviveWriteAndLoadWithTheDesignNotesAround(t *testing.T) {
	for name, c := range map[string]spec.Change{"bakery": bakeryWithScreens(), "game": christmasGame()} {
		t.Run(name, func(t *testing.T) {
			c.Design = "Direction: warm bakery journal\n\n## Design direction\n\nSource: the turbo-12f design system.\nPalette: background #faf3e6"
			dir := t.TempDir()
			if _, err := spec.Write(dir, c); err != nil {
				t.Fatal(err)
			}
			got, err := spec.Load(dir, c.ID)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, c) {
				t.Fatalf("round trip differs:\n got %+v\nwant %+v", got, c)
			}
			raw, err := os.ReadFile(filepath.Join(dir, "openspec", "changes", c.ID, "design.md"))
			if err != nil {
				t.Fatal(err)
			}
			design := string(raw)
			if !strings.HasPrefix(design, "Direction: warm bakery journal") || strings.Count(design, "\n## Screens\n") != 1 || strings.Index(design, "## Design direction") > strings.Index(design, "## Screens") {
				t.Fatalf("design.md is not the notes followed by one Screens section:\n%s", design)
			}
			for _, s := range c.Screens {
				if !strings.Contains(design, "### "+s.ID+": "+s.Title+"\n") {
					t.Errorf("design.md has no block for %s:\n%s", s.ID, design)
				}
			}
		})
	}
}

func TestDesignMdBlocksCarryEveryFieldOfAScreen(t *testing.T) {
	c := christmasGame()
	var design string
	for _, f := range spec.Files(c) {
		if f.Path == "design.md" {
			design = f.Content
		}
	}
	for _, want := range []string{
		"## Screens\n\n### Game rules\n\n- **Round start:** a round starts when the person presses Play and lasts 60 seconds\n",
		"- **Opponent:** none: the person plays alone\n",
		"### pause: Paused\n\n- **Serves:** O1\n- **Purpose:** Stop the round and choose what to do next.\n- **Primary action:** Back to Game\n  - **Leads to:** game\n",
		"- **Hierarchy:**\n  - the word Paused\n  - the Back to Game button\n",
		"- **States:**\n  - **paused:** the round frozen behind a dark layer\n",
		"- **Content:**\n  - **Heading:** Paused\n",
		"  - **Move left:** moves the basket left\n    - **Game control:** yes\n",
		"- **Primary action:** Play Again\n  - **Effect:** starts a new 60-second round\n",
	} {
		if !strings.Contains(design, want) {
			t.Errorf("design.md lacks %q:\n%s", want, design)
		}
	}
}

func TestAStoredChangeWithoutScreensLoadsAndBuildsUnchanged(t *testing.T) {
	legacy := bakery()
	raw, err := json.Marshal(legacy)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "screens") || strings.Contains(string(raw), "game_rules") {
		t.Fatalf("a legacy change has no screen keys: %s", raw)
	}
	dir := t.TempDir()
	if _, err := spec.Write(dir, legacy); err != nil {
		t.Fatal(err)
	}
	design, err := os.ReadFile(filepath.Join(dir, "openspec", "changes", legacy.ID, "design.md"))
	if err != nil || string(design) != "Server-render pages; keep posts in a table.\n" {
		t.Fatalf("design.md of a change without screens is not its notes alone: %q, %v", design, err)
	}
	loaded, err := spec.Load(dir, legacy.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Screens != nil || loaded.GameRules != nil || !reflect.DeepEqual(loaded, legacy) {
		t.Fatalf("a legacy change changed on load: %+v", loaded)
	}
	for _, f := range spec.Files(loaded) {
		if strings.Contains(f.Content, "Screens") || strings.Contains(f.Content, "Screen:") {
			t.Errorf("%s mentions screens for a change that has none:\n%s", f.Path, f.Content)
		}
	}
	if brief := spec.Brief(loaded); strings.Contains(brief, "## Screens") {
		t.Errorf("the task brief of a change without screens has a Screens section")
	}
}

func TestAStoredChangeThatBreaksTheScreenRulesStillLoadsBecauseLoadingDoesNotLint(t *testing.T) {
	c := christmasGame()
	c.Screens[2].Controls[0].LeadsTo = "title"
	c.GameRules = nil
	if len(spec.Lint(c)) == 0 {
		t.Fatal("fixture is not broken")
	}
	dir := t.TempDir()
	if _, err := spec.Write(dir, c); err != nil {
		t.Fatal(err)
	}
	got, err := spec.Load(dir, c.ID)
	if err != nil || !reflect.DeepEqual(got, c) {
		t.Fatalf("load: %v\n got %+v", err, got)
	}
}

func TestTheViewsNameScreensByIdAndTheBuilderBriefCarriesEveryScreen(t *testing.T) {
	c := bakeryWithScreens()
	c.Capabilities[0].Requirements[0].Scenarios[0].When = []string{"a customer opens the home page"}
	files := map[string]string{}
	for _, f := range spec.Files(c) {
		files[f.Path] = f.Content
	}
	for _, want := range []string{
		"| Screen | Title | Serves | Primary action | Leads to |",
		"| `home` | Home | O1 | Read the newest post | `post-page` |",
		"| `post-page` | Post | O1 | Back to Home | `home` |",
		"| Outcome | Measure | Requirements | Scenarios | Screens |",
		"| BLOG-REQ-001 | BLOG-SC-001, BLOG-SC-002 | home, post-page |",
	} {
		if !strings.Contains(files["srs.md"], want) {
			t.Errorf("srs.md lacks %q:\n%s", want, files["srs.md"])
		}
	}
	if !strings.Contains(files["uat.md"], "   - Screen: `home`\n") {
		t.Errorf("uat.md does not name the screen a step opens:\n%s", files["uat.md"])
	}
	brief := spec.Brief(c)
	for _, want := range []string{"## Screens", "### post-page: Post", "A control that leads somewhere other than its label says is a defect"} {
		if !strings.Contains(brief, want) {
			t.Errorf("the builder brief lacks %q", want)
		}
	}
}

func TestScreenRefsListEveryScreenWithItsIdAndTitle(t *testing.T) {
	c := christmasGame()
	got := c.ScreenRefs()
	want := []spec.ScreenRef{{ID: "title", Title: "Christmas Catch"}, {ID: "game", Title: "Game"}, {ID: "pause", Title: "Paused"}, {ID: "game-over", Title: "Game over"}}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v", got)
	}
	if s, ok := c.Screen("pause"); !ok || s.Title != "Paused" {
		t.Fatalf("Screen(pause) = %+v, %v", s, ok)
	}
	if _, ok := c.Screen("nowhere"); ok {
		t.Fatal("found a screen that is not there")
	}
	if len(bakery().ScreenRefs()) != 0 {
		t.Fatal("a change without screens lists some")
	}
}

func TestAHeadingOfTheNotesNamedScreensDoesNotSwallowTheBriefs(t *testing.T) {
	c := bakeryWithScreens()
	c.Design = "Direction: warm\n\n## Screens\n\nold text the model wrote"
	dir := t.TempDir()
	if _, err := spec.Write(dir, c); err != nil {
		t.Fatal(err)
	}
	got, err := spec.Load(dir, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Design != "Direction: warm" || !reflect.DeepEqual(got.Screens, c.Screens) {
		t.Fatalf("design %q, screens %+v", got.Design, got.Screens)
	}
}
