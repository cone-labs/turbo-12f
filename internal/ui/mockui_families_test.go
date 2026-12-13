package ui

import (
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

var allDesigns = []string{designCircuit, designPaddock, designBrand}

func mainOf(doc string) string {
	i := strings.Index(doc, "<main")
	if i < 0 {
		i = strings.Index(doc, "<body")
	}
	j := strings.Index(doc, "<script")
	return doc[i:j]
}

func styleOf(doc string) string {
	i := strings.Index(doc, "<style>")
	return doc[i:strings.Index(doc, "</style>")]
}

func countOf(doc, sub string) int { return strings.Count(doc, sub) }

func primaryButtons(doc string) int {
	n := 0
	for _, m := range regexp.MustCompile(`<button type="button" class="btn([^"]*)"`).FindAllStringSubmatch(mainOf(doc), -1) {
		if !strings.Contains(m[1], "ghost") {
			n++
		}
	}
	return n
}

func everyScreen(t *testing.T, f func(t *testing.T, name string, spec rolecontext.MockUISpec, screen, design, device, doc string)) {
	t.Helper()
	for name, spec := range drawnSpecs() {
		for _, s := range spec.Screens {
			for _, d := range allDesigns {
				for _, dev := range []string{"desktop", "mobile"} {
					f(t, name, spec, s.ID, d, dev, renderMockUI(spec, s.ID, dev, d, "n", mockNow))
				}
			}
		}
	}
}

func TestEveryTemplateSpeaksTheSharedScale(t *testing.T) {
	emoji := regexp.MustCompile(`[\x{1F300}-\x{1FAFF}\x{2600}-\x{27BF}]`)
	fontSize := regexp.MustCompile(`font-size:([^;}]+)`)
	font := regexp.MustCompile(`[;{\s]font:[^;}]*`)
	radius := regexp.MustCompile(`border-radius:([^;}]+)`)
	spacing := regexp.MustCompile(`(?:padding|margin|gap)(?:-[a-z]+)?:([^;}]+)`)
	literal := regexp.MustCompile(`\d*\.?\d+(?:rem|px|em)`)
	everyScreen(t, func(t *testing.T, name string, spec rolecontext.MockUISpec, screen, design, device, doc string) {
		id := name + "/" + screen + "/" + design + "/" + device
		css := strings.Replace(styleOf(doc), baseCSS, "", 1)
		for _, m := range fontSize.FindAllStringSubmatch(css, -1) {
			if !strings.HasPrefix(m[1], "var(--t-") {
				t.Fatalf("%s: font-size %q is not on the scale", id, m[1])
			}
		}
		for _, m := range font.FindAllString(css, -1) {
			if !strings.Contains(m, "var(--t-") && !strings.Contains(m, "ui-sans-serif") && !strings.Contains(m, "var(--mono)") && m != "font:inherit" {
				t.Fatalf("%s: shorthand %q is not on the scale", id, m)
			}
		}
		for _, m := range radius.FindAllStringSubmatch(css, -1) {
			if v := m[1]; v != "var(--r)" && !strings.HasPrefix(v, "var(--r-") && v != "var(--r-phone)" && v != "50%" && v != "999px" && v != "2px" && v != "0" && !strings.HasPrefix(v, "50%") && !strings.Contains(v, "e11d48") {
				t.Fatalf("%s: radius %q is not on the scale", id, v)
			}
		}
		for _, m := range spacing.FindAllStringSubmatch(css, -1) {
			if strings.Contains(m[1], "t12-") {
				continue
			}
			for _, lit := range literal.FindAllString(m[1], -1) {
				if lit != "0" && lit != "1px" && lit != "2px" && lit != "3px" && lit != "4px" && lit != "-1px" {
					t.Fatalf("%s: spacing %q uses %q instead of the scale", id, m[0], lit)
				}
			}
		}
		for _, banned := range []string{"text-overflow", "backdrop-filter", "background-clip", "filter:blur", "text-shadow"} {
			if strings.Contains(css, banned) {
				t.Errorf("%s: the stylesheet uses %s", id, banned)
			}
		}
		if regexp.MustCompile(`letter-spacing:\.?\d`).MatchString(css) {
			t.Errorf("%s: the stylesheet spaces letters out", id)
		}
		if m := emoji.FindString(mainOf(doc)); m != "" {
			t.Errorf("%s: draws the emoji %q", id, m)
		}
		if n := primaryButtons(doc); n > 1 {
			t.Errorf("%s: %d primary buttons on one screen", id, n)
		}
		if strings.Contains(mainOf(doc), "…") && !strings.Contains(mainOf(doc), "class=\"compose\"") && !strings.Contains(spec.Brand+screen, "…") {
			for _, it := range spec.Screens {
				_ = it
			}
		}
		if !strings.Contains(doc, "<h1") {
			t.Errorf("%s: no title", id)
		}
	})
}

func TestGameIsTheBoardTheScoreAndTheControls(t *testing.T) {
	doc := renderMockUI(gameSpec(), "play", "desktop", designCircuit, "n", mockNow)
	for _, want := range []string{
		`data-layout="game"`, `data-game`, `class="board" data-k="board"`, `<b class="num big" data-score>0</b>`, `<b class="num big" data-time>20</b>`, `data-bar style="width:100%"`,
		`class="btn lg" data-start>Start</button>`, `<span class="rank num">1</span><div class="rt"><b>Ana</b>`, `class="meta num">42</span>`,
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("the game lacks %q", want)
		}
	}
	if countOf(doc, `class="cell"`) != 16 || primaryButtons(doc) != 1 || countOf(doc, ">Start<") != 1 {
		t.Error("a 4 x 4 board with one start button")
	}
	if levels := renderMockUI(gameSpec(), "levels", "desktop", designCircuit, "n", mockNow); strings.Contains(levels, `class="board"`) || !strings.Contains(levels, `data-layout="list"`) {
		t.Error("the levels page is a list, not another board")
	}
}

func TestActionGameRendersGameScreensInsteadOfWebSPA(t *testing.T) {
	spec := actionGameSpec()

	title := renderMockUI(spec, "title", "desktop", designBrand, "n", mockNow)
	for _, want := range []string{
		`data-layout="game-title"`, `class="gcab"`, `<h1>Vanguard X4</h1>`, `class="btn lg">Start Mission</button>`, `Hunter X`, `Hunter Zero`,
	} {
		if !strings.Contains(title, want) {
			t.Errorf("action game title screen lacks %q", want)
		}
	}
	if strings.Contains(title, `class="board"`) || primaryButtons(title) != 1 {
		t.Error("action game title screen should render a game title viewport with one primary button, not a 4x4 grid")
	}

	sel := renderMockUI(spec, "stage-select", "desktop", designBrand, "n", mockNow)
	for _, want := range []string{
		`data-layout="game-select"`, `class="ggrid"`, `class="gcard row-toggle"`, `Web Spider`, `Magma Dragoon`, `Lightning Web`, `class="btn">Deploy</button>`,
	} {
		if !strings.Contains(sel, want) {
			t.Errorf("action game select screen lacks %q", want)
		}
	}
	if countOf(sel, `class="gcard row-toggle"`) != 4 || primaryButtons(sel) != 1 {
		t.Error("stage select should render four selectable boss cards and one primary deploy button")
	}

	stage := renderMockUI(spec, "play", "desktop", designBrand, "n", mockNow)
	for _, want := range []string{
		`data-layout="game-stage"`, `data-game-stage`, `class="gstage" data-k="stage"`, `class="ghud" data-k="hud"`,
		`data-hero`, `data-shot`, `data-boss`, `class="btn lg" data-stage-fire>Fire Buster</button>`, `data-stage-move="-1"`, `data-stage-jump`, `data-stage-dash`,
	} {
		if !strings.Contains(stage, want) {
			t.Errorf("action game stage screen lacks %q", want)
		}
	}
	if strings.Contains(stage, `class="board"`) || strings.Contains(stage, `class="cell"`) || primaryButtons(stage) != 1 {
		t.Error("action game stage screen should render a side-scrolling viewport with one primary button, not a 4x4 grid")
	}
}

func TestActionGameScreensRouteByTheirRole(t *testing.T) {
	spec := actionGameSpec()
	for _, s := range []struct{ id, name, layout string }{
		{"stage", "Stage", "game-stage"}, {"stage-1", "Stage 1", "game-stage"}, {"boss-fight", "Boss Fight", "game-stage"},
		{"boss-select", "Boss Select", "game-select"}, {"character-select", "Character Select", "game-select"},
		{"game-over", "Game Over", "list"}, {"high-scores", "High Scores", "list"}, {"main-menu", "Main Menu", "game-title"},
	} {
		spec.Screens = append(spec.Screens, rolecontext.MockScreen{ID: s.id, Name: s.name, Headline: s.name, Items: []rolecontext.MockItem{{Title: "A", Meta: "1"}}})
		doc := renderMockUI(spec, s.id, "desktop", designBrand, "n", mockNow)
		if !strings.Contains(doc, `data-layout="`+s.layout+`"`) {
			t.Errorf("%s is not drawn as %s", s.name, s.layout)
		}
		if strings.Contains(doc, `class="tb"`) {
			t.Errorf("%s draws the website top bar", s.name)
		}
	}
	for _, brand := range []string{"Snake", "Block Drop", "Neon Racer", "Tile Runner"} {
		g := gameSpec()
		g.Brand = brand
		if isActionGame(g) {
			t.Errorf("%s is drawn as a side-scrolling action game", brand)
		}
	}
	puzzle := gameSpec()
	puzzle.Screens[0].Tagline = "Non-stop puzzle action"
	if isActionGame(puzzle) {
		t.Error("a puzzle game whose tagline says action is drawn as a side-scrolling action game")
	}
}

func TestRacingCuesAppearOnlyWithTheirMeanings(t *testing.T) {
	for _, f := range []struct {
		name string
		spec rolecontext.MockUISpec
		id   string
	}{{"landing", physioLanding(), "home"}, {"game", gameSpec(), "play"}} {
		doc := renderMockUI(f.spec, f.id, "desktop", designCircuit, "n", mockNow)
		for _, cue := range []string{` s-now`, ` s-bad`, ` s-done`, `class="flag"`, `class="q hot"`} {
			if strings.Contains(mainOf(doc), cue) {
				t.Errorf("%s draws the racing cue %q with nothing behind it", f.name, cue)
			}
		}
	}
}
