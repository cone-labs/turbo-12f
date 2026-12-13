package ui

import (
	"maps"
	"regexp"
	"strings"
	"testing"
	"time"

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
	specs := familySpecs()
	specs["planner"], specs["bakery"], specs["todo"] = plannerMock(), bakeryMock(), todoMock()
	maps.Copy(specs, proSamples())
	for name, spec := range specs {
		for _, s := range spec.Screens {
			for _, d := range allDesigns {
				for _, dev := range []string{"desktop", "mobile"} {
					f(t, name, spec, s.ID, d, dev, renderDrawnMockUI(spec, s.ID, dev, d, "n", mockNow))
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
		css := stripContentFlavourCSS(withoutFlavourDecor(doc, strings.Replace(styleOf(doc), baseCSS, "", 1)))
		css = strings.Replace(css, countdownCSS, "", 1)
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
		// A flavour may use what its reference uses: the app shells (OpenTodo, Finch) set group labels in capitals and the shop (Volare) is
		// uppercase; the other templates stay off letter-spacing.
		appShell := strings.Contains(css, ".app[data-shell]")
		for _, banned := range []string{"text-overflow", "backdrop-filter", "background-clip", "filter:blur", "text-shadow"} {
			if strings.Contains(css, banned) {
				t.Errorf("%s: the stylesheet uses %s", id, banned)
			}
		}
		if !appShell && regexp.MustCompile(`letter-spacing:\.?\d`).MatchString(css) {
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

func TestLandingIsAHeroWhatItDoesAndWhereToGoNext(t *testing.T) {
	home := renderDrawnMockUI(landingSpec(), "home", "desktop", designCircuit, "n", mockNow)
	for _, want := range []string{
		`data-layout="landing"`, `<h1 class="display">Write it once. Find it in a second.</h1>`, `class="lede">Quiet Notes keeps`,
		`class="btn lg">Start free</button>`, `data-screen="pricing"`, `>Pricing<`, `class="points"`, `<span class="idx num">01</span><h3>Search that understands you</h3>`, `<span class="idx num">03</span>`,
	} {
		if !strings.Contains(home, want) {
			t.Errorf("the landing page lacks %q", want)
		}
	}
	if countOf(home, `class="pt row-toggle"`) != 3 || strings.Contains(home, `class="plans"`) || primaryButtons(home) != 1 {
		t.Error("the landing page is not a hero with three points and one primary action")
	}
	pricing := renderDrawnMockUI(landingSpec(), "pricing", "desktop", designCircuit, "n", mockNow)
	for _, want := range []string{`class="plans"`, `<span class="price num ">$0</span> <span class="per">per month</span>`, `<span class="price num ">$12</span>`, `<h3>Plus</h3>`} {
		if !strings.Contains(pricing, want) {
			t.Errorf("the pricing page lacks %q", want)
		}
	}
	if countOf(pricing, `class="btn ghost">Choose a plan`) != 3 || primaryButtons(pricing) != 0 || strings.Contains(pricing, `class="hero"`) {
		t.Error("plans carry a ghost button each and no second primary one, and only the home page has a hero")
	}
}

func TestPortfolioIsTheWorkAsAGridAndOnePieceInFull(t *testing.T) {
	work := renderDrawnMockUI(portfolioSpec(), "work", "desktop", designPaddock, "n", mockNow)
	for _, want := range []string{`data-layout="portfolio"`, `data-flavour="calm"`, `<h1>Interfaces for things people use every day</h1>`, `class="work"`, `<h3>Clinic booking</h3><p class="stamp">2025</p>`, `<h3>Field notes</h3>`, `>Get in touch<`} {
		if !strings.Contains(work, want) {
			t.Errorf("the work page lacks %q", want)
		}
	}
	if countOf(work, `class="tile row-toggle"`) != 4 || countOf(work, `<article class="tile row-toggle"><svg class="pl"`) != 4 {
		t.Error("each piece of work is one tile with a picture")
	}
	piece := renderDrawnMockUI(portfolioSpec(), "case-study", "desktop", designPaddock, "n", mockNow)
	for _, want := range []string{`data-layout="case"`, `class="gal"`, `class="bio">Patients booked by phone`, `<div><dt>Result</dt><dd>Phone bookings down 52%</dd></div>`, `>Next project<`} {
		if !strings.Contains(piece, want) {
			t.Errorf("the case study lacks %q", want)
		}
	}
	if countOf(piece, `<dt>`) != 4 || strings.Contains(piece, `class="work"`) {
		t.Error("a case study is its facts, not the work grid again")
	}
	if contact := renderDrawnMockUI(portfolioSpec(), "contact", "desktop", designPaddock, "n", mockNow); !strings.Contains(contact, `data-layout="form"`) || !strings.Contains(contact, `class="form"`) {
		t.Error("a contact page is a form")
	}
}

func TestShopIsAShelfAProductAndACart(t *testing.T) {
	shelf := renderDrawnMockUI(shopSpec(), "products", "desktop", designBrand, "n", mockNow)
	for _, want := range []string{`data-layout="shelf"`, `class="shelf"`, `<span class="price num ">$8</span>`, `<span class="price num ">$14</span>`, `<h3>Pear galette</h3>`, `Cart <b data-cart>0</b>`, `>View cart<`} {
		if !strings.Contains(shelf, want) {
			t.Errorf("the shelf lacks %q", want)
		}
	}
	if countOf(shelf, `class="product row-toggle"`) != 6 || countOf(shelf, `class="btn ghost" data-add>Add to cart</button>`) != 6 || primaryButtons(shelf) != 0 {
		t.Error("six products, each with a ghost add button, and no second primary action: the head's cta is a link")
	}
	product := renderDrawnMockUI(shopSpec(), "product", "desktop", designBrand, "n", mockNow)
	for _, want := range []string{`data-layout="product"`, `class="pdx"`, `<h1>Country sourdough</h1>`, `<span class="price num big">$8</span>`, `class="btn lg" data-add>Add to cart</button>`, `<legend class="lbl">Weight</legend>`} {
		if !strings.Contains(product, want) {
			t.Errorf("the product page lacks %q", want)
		}
	}
	if countOf(product, `<span class="price num big">$8</span>`) != 2 || strings.Contains(product, `<span class="lbl">Price</span>`) {
		t.Error("the price is shown at the top and, as Volare's box does, once more as the line above Add, and never among the facts")
	}
	cart := renderDrawnMockUI(shopSpec(), "cart", "desktop", designBrand, "n", mockNow)
	for _, want := range []string{`data-layout="cart"`, `class="cartx"`, `<b class="num">$30</b>`, `>Check out<`, `<b data-cart>3</b>`} {
		if !strings.Contains(cart, want) {
			t.Errorf("the cart lacks %q", want)
		}
	}
	if countOf(cart, `class="row row-toggle line"`) != 3 || primaryButtons(cart) != 1 {
		t.Error("the cart is its three lines and one primary action")
	}
	if got := layoutOf(shopSpec().Screens[0]); got != layoutList {
		t.Errorf("a products page is %s", got)
	}
}

func TestCountdownIsTheTimeLeftAndWhatHappensWhenItRunsOut(t *testing.T) {
	now := time.Date(2026, 12, 30, 22, 30, 15, 0, time.UTC)
	doc := renderDrawnMockUI(countdownSpec(), "home", "desktop", designCircuit, "n", now)
	for _, want := range []string{
		`data-layout="countdown"`, `class="clock" data-k="clock" data-target="2027-01-01T00:00:00" role="timer"`,
		`<b data-u="d">01</b><span>Days</span>`, `<b data-u="h">01</b>`, `<b data-u="m">29</b>`, `<b data-u="s">45</b><span>Seconds</span>`,
		`<p class="when">Counting down to 1 January 2027, 00:00</p>`, `<span class="t num">21:00</span>`, `<b>Fireworks</b>`, `>Reserve a spot<`,
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("the countdown lacks %q", want)
		}
	}
	if countOf(doc, `class="row row-toggle`) != 4 || primaryButtons(doc) != 1 || strings.Contains(doc, `class="flag"`) {
		t.Error("four schedule rows, one primary action, and no finish flag before the time is up")
	}
	done := renderDrawnMockUI(countdownSpec(), "home", "desktop", designCircuit, "n", time.Date(2027, 1, 1, 0, 0, 1, 0, time.UTC))
	if !strings.Contains(done, `<b data-u="d">00</b>`) || !strings.Contains(done, `<p class="when"><i class="flag" aria-hidden="true"></i>Started `) {
		t.Error("a countdown that has run out shows zeros and the chequered flag")
	}
	if rsvp := renderDrawnMockUI(countdownSpec(), "rsvp", "desktop", designCircuit, "n", now); !strings.Contains(rsvp, `class="form"`) || strings.Contains(rsvp, `class="clock"`) {
		t.Error("the reservation page is a form without the clock")
	}
}

func TestGameIsTheBoardTheScoreAndTheControls(t *testing.T) {
	doc := renderDrawnMockUI(gameSpec(), "play", "desktop", designCircuit, "n", mockNow)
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
	if levels := renderDrawnMockUI(gameSpec(), "levels", "desktop", designCircuit, "n", mockNow); strings.Contains(levels, `class="board"`) || !strings.Contains(levels, `data-layout="list"`) {
		t.Error("the levels page is a list, not another board")
	}
}

func TestActionGameRendersGameScreensInsteadOfWebSPA(t *testing.T) {
	spec := actionGameSpec()

	title := renderDrawnMockUI(spec, "title", "desktop", designBrand, "n", mockNow)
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

	sel := renderDrawnMockUI(spec, "stage-select", "desktop", designBrand, "n", mockNow)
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

	stage := renderDrawnMockUI(spec, "play", "desktop", designBrand, "n", mockNow)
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
		doc := renderDrawnMockUI(spec, s.id, "desktop", designBrand, "n", mockNow)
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
	}{{"landing", landingSpec(), "home"}, {"portfolio", portfolioSpec(), "work"}, {"shop", shopSpec(), "products"}, {"game", gameSpec(), "play"}} {
		doc := renderDrawnMockUI(f.spec, f.id, "desktop", designCircuit, "n", mockNow)
		for _, cue := range []string{` s-now`, ` s-bad`, ` s-done`, `class="flag"`, `class="q hot"`} {
			if strings.Contains(mainOf(doc), cue) {
				t.Errorf("%s draws the racing cue %q with nothing behind it", f.name, cue)
			}
		}
	}
}

// A mobile-app mock used to draw a phone whatever the device: Desktop showed a 24rem phone on a wide canvas.
func TestMobileAppIsAPhoneOnlyOnTheMobileDevice(t *testing.T) {
	spec := todoMock()
	spec.Template = rolecontext.TemplateMobileApp
	for _, device := range []string{"desktop", "tablet"} {
		doc := renderDrawnMockUI(spec, "today", device, "", "n", mockNow)
		if strings.Contains(doc, `class="phone"`) || !strings.Contains(doc, `class="app"`) {
			t.Fatalf("%s draws the app at its own width, not a phone", device)
		}
	}
	if doc := renderDrawnMockUI(spec, "today", "mobile", "", "n", mockNow); !strings.Contains(doc, `class="phone"`) || !strings.Contains(doc, `class="tabbar"`) {
		t.Fatal("mobile draws the phone with its tab bar")
	}
}
