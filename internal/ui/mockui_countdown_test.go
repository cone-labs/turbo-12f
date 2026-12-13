package ui

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

func TestACountdownPageTakesItsFlavourFromMoodAndFont(t *testing.T) {
	for _, tc := range []struct {
		name  string
		spec  rolecontext.MockUISpec
		attrs string
	}{
		{"a serif wedding is the elegant page", cdWeddingSpec(), `data-layout="countdown" data-look="elegant" style=`},
		{"a bold sans conference is the bold page", cdLaunchSpec(), `data-layout="countdown" data-look="bold" style=`},
		{"a festive rounded party is elegant and centred", cdBirthdaySpec(), `data-look="elegant" data-align="centre" style=`},
		{"a festive display New Year is bold", cdNewYearSpec(), `data-look="bold" style=`},
	} {
		doc := renderDrawnMockUI(tc.spec, "home", "desktop", designBrand, "n", mockNow)
		if !strings.Contains(doc, tc.attrs) {
			t.Errorf("%s: want %q", tc.name, tc.attrs)
		}
	}
	playful := cdLaunchSpec()
	playful.Mood = "playful"
	if doc := renderDrawnMockUI(playful, "home", "desktop", designBrand, "n", mockNow); !strings.Contains(doc, `data-look="bold" data-round style=`) {
		t.Error("a playful page keeps the rounded corners")
	}
	calm := cdLaunchSpec()
	calm.Mood = "calm"
	if doc := renderDrawnMockUI(calm, "home", "desktop", designBrand, "n", mockNow); !strings.Contains(doc, `data-look="elegant" style=`) {
		t.Error("a calm mood is the elegant page whatever the font")
	}
}

func TestTheWeddingOpeningIsNamesDateAndPlaceUnderATintedBarWithTheAction(t *testing.T) {
	wedding := renderDrawnMockUI(cdWeddingSpec(), "home", "desktop", designBrand, "n", mockNow)
	for _, want := range []string{
		`<h1 class="display" style="--n:6"><span class="nm">Ines</span><span class="nm j">&amp;</span><span class="nm">Rafael</span></h1>`,
		`<p class="cd-date">12 June 2027<i aria-hidden="true"></i><em>Quinta do Vale, Porto</em></p>`,
		`<p class="lbl">You are invited</p>`, `class="cd-ebar"`, `<svg viewBox="0 0 40 40"`, `>I&amp;R</text>`,
	} {
		if !strings.Contains(wedding, want) {
			t.Errorf("the wedding opening lacks %q", want)
		}
	}
	bar := wedding[strings.Index(wedding, `class="cd-ebar"`):strings.Index(wedding, `<header class="cd-mast"`)]
	if !strings.Contains(bar, `>Say you are coming<`) || countOf(wedding, ">Say you are coming<") != 1 || primaryButtons(wedding) != 1 {
		t.Error("the one action sits in the bar, as the Aisle page puts its button")
	}
	if strings.Contains(wedding, `class="lede"`) || strings.Contains(wedding, `class="cd-strip"`) {
		t.Error("a short place sits on the date line, and the elegant page has no strip of facts")
	}
	sentence := cdWeddingSpec()
	sentence.Screens[0].Tagline = "Join us for the ceremony, dinner and dancing at Quinta do Vale."
	if doc := renderDrawnMockUI(sentence, "home", "desktop", designBrand, "n", mockNow); !strings.Contains(doc, `<p class="lede">Join us`) || strings.Contains(doc, `<em>Join`) {
		t.Error("a sentence is the lede under the date, not the place")
	}
	headline := cdWeddingSpec()
	headline.Screens[0].Headline = "We are getting married"
	doc := renderDrawnMockUI(headline, "home", "desktop", designBrand, "n", mockNow)
	if !strings.Contains(doc, `<span class="nm">Ines</span>`) || !strings.Contains(doc, `<p class="lede">We are getting married</p>`) {
		t.Error("a headline that is not the names yields to the brand's two names and becomes the italic line")
	}
	neither := headline
	neither.Brand = "The Garden Party"
	if doc := renderDrawnMockUI(neither, "home", "desktop", designBrand, "n", mockNow); strings.Contains(doc, `class="nm`) || !strings.Contains(doc, `<h1 class="display plain">We are getting married</h1>`) {
		t.Error("with no two names anywhere the headline is the title as it is")
	}
	long := cdWeddingSpec()
	long.Screens[0].Headline = "Alexandra & Christopher"
	if doc := renderDrawnMockUI(long, "home", "desktop", designBrand, "n", mockNow); !strings.Contains(doc, `style="--n:11"`) {
		t.Error("the names size follows the longest name so it never overflows a phone")
	}
}

func TestTheBoldOpeningIsTheConfigFirstScreen(t *testing.T) {
	doc := renderDrawnMockUI(cdLaunchSpec(), "home", "desktop", designBrand, "n", mockNow)
	order := []string{
		`<header class="cd-b-top cd-paper" data-k="hero">`, `class="cd-logo"`, `<span class="a">Harbour Day</span><span>2027</span>`, `class="cd-links"`,
		`<h1 class="cd-tag">Seven talks about running a small shop well</h1>`, `class="cd-strip" data-k="facts"`,
		`<span>25 May 2027</span><span>09:00</span>`, `<span>Fish Market Hall</span><span>Bergen</span>`, `<p>Early tickets on sale now</p>`, `>Get tickets<`,
		`class="cd-field" data-k="stage"`, `<svg class="cd-art"`, `class="cd-night"`, `>Counting down<`, `class="clock" data-k="clock"`,
		`>At a glance<`, `<li>7 sessions</li>`, `<li>08:30 to 16:00</li>`, `<li>Fish Market Hall</li>`, `>Schedule<`, `class="rows sched cards"`,
		`class="cd-tix"`, `class="cd-sel"`, `<footer class="cd-foot-b`,
	}
	at := 0
	for _, want := range order {
		i := strings.Index(doc[at:], want)
		if i < 0 {
			t.Fatalf("the bold page lacks %q after offset %d", want, at)
		}
		at += i + len(want)
	}
	if countOf(doc, ">Get tickets<") != 1 || primaryButtons(doc) != 1 {
		t.Error("one primary action, in the strip")
	}
	if countOf(doc, `class="row row-toggle p`) != 7 || countOf(doc, `class="cd-plate"`) != 7 {
		t.Error("one picture card per session")
	}
	for _, want := range []string{`>08:30</span>`, `>Doors and coffee<`} {
		if !strings.Contains(doc, want) {
			t.Errorf("a card lacks %q", want)
		}
	}
	if strings.Contains(doc, `class="tb"`) || strings.Contains(doc, `class="brand"`) {
		t.Error("the bold page draws no factory top bar")
	}
}

func TestTheBoldStageIsDrawnFromTheBrandAndNeverTakesRawText(t *testing.T) {
	art := cdStageArt("Harbour Day", "Harbour Day")
	if !strings.HasPrefix(art, `<svg class="cd-art"`) || countOf(art, `<path d="M`) != 2 {
		t.Errorf("two lines of block letters: %s", art[:min(len(art), 200)])
	}
	if cdStageArt("Harbour Day", "Harbour Day") != art || cdStageArt("Harbour Day", "Other Brand") == art {
		t.Error("the same brand always gets the same artwork, another brand gets its own shapes")
	}
	hostile := cdStageArt(`<script>alert(1)</script> & "x"`, `"><x`)
	if strings.Contains(hostile, "<script") || strings.Contains(hostile, "alert") || strings.Count(hostile, "<svg") != 1 {
		t.Error("brand text reaches the art only as drawn cells")
	}
	if got := pixelWords("Harbour Day Conference Bergen Norway"); len(got) != 2 || got[0] != "HARBOUR" || got[1] != "DAY" {
		t.Errorf("a long name keeps its first two lines, got %v", got)
	}
	if got := pixelWords("Supercalifragilistic"); len(got) != 1 || len([]rune(got[0])) != 9 {
		t.Errorf("a long word is cut to nine letters, got %v", got)
	}
	if got := pixelWords("日本語"); len(got) != 0 {
		t.Errorf("letters the grid has no shape for are dropped, got %v", got)
	}
	if fallback := cdStageArt("日本語", "x"); countOf(fallback, `<path d="M`) != 1 {
		t.Error("a name with no drawable letters falls back to one line of a plain mark")
	}
	for r, g := range pixelGlyphs {
		for _, row := range g {
			if len(row) != len(g[0]) || strings.Trim(row, "01") != "" {
				t.Errorf("glyph %q has a ragged or non-binary row %q", r, row)
			}
		}
	}
}

func TestTheBoldPageColoursComeFromTheThemesTwoEndsAndKeepTheirContrast(t *testing.T) {
	cases := map[string]rolecontext.MockUISpec{"launch": cdLaunchSpec(), "new year": cdNewYearSpec()}
	dark := cdLaunchSpec()
	dark.Theme = sampleTheme("#0b0f1a", "#141a2b", "#f4f6ff", "#aab2cf", "#ffd23f", "#ff5a1f", "#7b61ff")
	cases["dark theme"] = dark
	vars := regexp.MustCompile(`--(cd-[a-z0-9]+):(#[0-9a-f]{6})`)
	for name, spec := range cases {
		for _, design := range allDesigns {
			doc := renderDrawnMockUI(spec, "home", "desktop", design, "n", mockNow)
			v := map[string]string{}
			for _, m := range vars.FindAllStringSubmatch(doc[strings.Index(doc, `class="app cd"`):], -1) {
				v[m[1]] = m[2]
			}
			id := name + "/" + design
			for _, p := range []struct {
				what, fg, bg string
				min          float64
			}{
				{"ink on the header", "cd-topink", "cd-top", 4.5}, {"muted on the header", "cd-pm", "cd-top", 4.5},
				{"light on night", "cd-paper", "cd-night", 4.5}, {"muted on night", "cd-nm", "cd-night", 4.5},
				{"block letters on the field", "cd-fink", "cd-field", 3}, {"time on card 1", "cd-i1", "cd-c1", 3},
				{"time on card 2", "cd-i2", "cd-c2", 3}, {"time on card 3", "cd-i3", "cd-c3", 3},
			} {
				if v[p.fg] == "" || v[p.bg] == "" {
					t.Fatalf("%s: no %s or %s in the page", id, p.fg, p.bg)
				}
				if got := rolecontext.Contrast(v[p.fg], v[p.bg]); got < p.min {
					t.Errorf("%s: %s is %.2f:1 (%s on %s), needs %.1f", id, p.what, got, v[p.fg], v[p.bg], p.min)
				}
			}
			if lp, ln := rolecontext.Contrast(v["cd-paper"], "#ffffff"), rolecontext.Contrast(v["cd-night"], "#ffffff"); lp > ln {
				t.Errorf("%s: the dark page is the lighter end", id)
			}
		}
	}
	if rolecontext.Contrast("#ffffff", "#f4f4f4") >= 4.5 {
		t.Error("the check can fail: white on near white is not readable")
	}
}

func TestLaterCountdownScreensAreChaptersWithoutTheClock(t *testing.T) {
	travel := renderDrawnMockUI(cdWeddingSpec(), "travel", "desktop", designBrand, "n", mockNow)
	if m := mainOf(travel); strings.Contains(m, `class="clock"`) || strings.Contains(m, `data-target`) {
		t.Error("an information screen does not count down")
	}
	for _, want := range []string{`<h1 class="cd-t">Getting there</h1>`, `<p class="lbl">Three</p>`, `rows sched flat`, `<span class="meta">25 min</span>`, `<span class="meta">€120 a night</span>`} {
		if !strings.Contains(travel, want) {
			t.Errorf("the travel screen lacks %q", want)
		}
	}
	if countOf(travel, `class="row row-toggle"`) != 3 || strings.Contains(travel, `class="cd-ebar"`) && strings.Contains(mainOf(travel), `>Say you are coming<`) {
		t.Error("one row per item, and the home page's action is not repeated")
	}
	timed := cdWeddingSpec()
	timed.Screens[2].Items = []rolecontext.MockItem{{Title: "Shuttle out", Meta: "14:45"}, {Title: "Shuttle back", Meta: "00:00"}}
	if doc := renderDrawnMockUI(timed, "travel", "desktop", designBrand, "n", mockNow); !strings.Contains(doc, `<span class="t num">14:45</span>`) || strings.Contains(doc, `sched flat`) {
		t.Error("items with times lead with their time")
	}
	bold := renderDrawnMockUI(cdLaunchSpec(), "register", "desktop", designBrand, "n", mockNow)
	if strings.Contains(bold, `class="cd-field"`) || strings.Contains(mainOf(bold), `class="clock"`) || !strings.Contains(bold, `<h1 class="cd-h2">Reserve your ticket</h1>`) || !strings.Contains(bold, `class="cd-logo"`) {
		t.Error("a later bold screen is the dark page under the same wordmark, with no stage and no clock")
	}
}

func TestTheCountdownReplyScreenIsTheRegisterBlockOfItsFlavour(t *testing.T) {
	elegant := renderDrawnMockUI(cdWeddingSpec(), "rsvp", "desktop", designBrand, "n", mockNow)
	if countOf(elegant, `class="cd-choice"`) != 2 || !strings.Contains(elegant, `aria-pressed="true"`) || !strings.Contains(elegant, `class="form" data-k="form"`) {
		t.Error("the wedding reply is two answers, then the fields")
	}
	if strings.Index(elegant, `class="cd-choices"`) > strings.Index(elegant, `class="form"`) || primaryButtons(elegant) != 1 || strings.Contains(elegant, `class="clock"`) {
		t.Error("the answers come first, there is one action, and no clock")
	}
	bold := renderDrawnMockUI(cdLaunchSpec(), "register", "desktop", designBrand, "n", mockNow)
	if strings.Contains(mainOf(bold), `cd-choice`) || !strings.Contains(bold, `class="form" data-k="form"`) || primaryButtons(bold) != 1 {
		t.Error("the conference register is one box of fields and one action, with no wedding answers")
	}
	party := cdBirthdaySpec()
	party.Screens[1].Headline = "Reserve your spot"
	party.Screens[1].Name = "Reserve"
	party.Screens[1].ID = "reserve"
	if doc := renderDrawnMockUI(party, "reserve", "desktop", designBrand, "n", mockNow); strings.Contains(mainOf(doc), `cd-choice`) {
		t.Error("a reservation is not a yes or no")
	}
}

func TestTheCountdownClockStaysOneRowOfFourOnAPhone(t *testing.T) {
	for _, spec := range []rolecontext.MockUISpec{cdWeddingSpec(), cdLaunchSpec()} {
		doc := renderDrawnMockUI(spec, "home", "mobile", designBrand, "n", mockNow)
		if countOf(doc, `<b data-u=`) != 4 {
			t.Error("days, hours, minutes and seconds")
		}
		css := styleOf(doc)
		if strings.Contains(css, `.clock{grid-template-columns:repeat(2`) || strings.Contains(css, `.clock>div:nth-child(3)`) || strings.Contains(css, `clock{grid-template-columns:repeat(2,minmax(0,1fr))}`) {
			t.Error("the clock does not fall to two rows")
		}
	}
}

func TestTheCountdownStylesheetIsOneSelfContainedPageWithItsOwnTokens(t *testing.T) {
	for _, banned := range []string{"url(", "@import", "http:", "https:", "@font-face", "<script"} {
		if strings.Contains(countdownCSS, banned) {
			t.Errorf("the countdown stylesheet uses %q: the page must need nothing from the network", banned)
		}
	}
	for _, m := range regexp.MustCompile(`font-size:([^;}]+)`).FindAllStringSubmatch(countdownCSS, -1) {
		if !strings.HasPrefix(m[1], "var(--t-") && !strings.HasPrefix(m[1], "var(--cd-") && !strings.HasPrefix(m[1], "clamp(") && !strings.HasPrefix(m[1], "min(") && m[1] != ".45em" {
			t.Errorf("font-size %q is neither the shared scale nor a countdown token", m[1])
		}
	}
	declared := map[string]bool{}
	for _, m := range regexp.MustCompile(`(--cd-[a-z0-9-]+):`).FindAllStringSubmatch(countdownCSS+boldVarNames, -1) {
		declared[m[1]] = true
	}
	for _, m := range regexp.MustCompile(`var\((--cd-[a-z0-9-]+)`).FindAllStringSubmatch(countdownCSS, -1) {
		if !declared[m[1]] {
			t.Errorf("%s is used and never declared", m[1])
		}
	}
	for _, m := range regexp.MustCompile(`(?:font-size|--cd-t-[a-z0-9]+):clamp\(([\d.]+)rem,[^)]*,([\d.]+)rem\)`).FindAllStringSubmatch(countdownCSS, -1) {
		lo, _ := strconv.ParseFloat(m[1], 64)
		hi, _ := strconv.ParseFloat(m[2], 64)
		if hi > lo*2.5 {
			t.Errorf("%s: the largest size is more than 2.5 times the smallest, so browser zoom cannot reach 200%%", m[0])
		}
	}
	if strings.Contains(countdownCSS, "filter:blur") || strings.Contains(countdownCSS, "backdrop-filter") {
		t.Error("no blur: it costs a full repaint on a long page")
	}
}

// boldVarNames are the properties boldVars sets inline on the page root.
const boldVarNames = `--cd-top: --cd-topink: --cd-paper: --cd-night: --cd-pm: --cd-nm: --cd-pl: --cd-nl: --cd-nf: --cd-field: --cd-fink: --cd-c1: --cd-i1: --cd-c2: --cd-i2: --cd-c3: --cd-i3: --cd-bar:`

func TestTheElegantBarKeepsItsTextReadableAndNumbersTheChapters(t *testing.T) {
	bar := regexp.MustCompile(`--cd-bar:(#[0-9a-f]{6})`)
	for _, design := range allDesigns {
		for _, spec := range []rolecontext.MockUISpec{cdWeddingSpec(), cdBirthdaySpec()} {
			doc := renderDrawnMockUI(spec, "home", "desktop", design, "n", mockNow)
			v := rootColours(doc)
			m := bar.FindStringSubmatch(doc)
			if m == nil {
				t.Fatalf("%s: the bar's tint is not set", design)
			}
			for _, fg := range []string{"text", "muted"} {
				if got := rolecontext.Contrast(v[fg], m[1]); got < 4.5 {
					t.Errorf("%s: %s on the bar is %.2f:1", design, fg, got)
				}
			}
		}
	}
	doc := renderDrawnMockUI(cdWeddingSpec(), "home", "desktop", designBrand, "n", mockNow)
	for _, want := range []string{
		`<a class="on" href=`, `<span aria-hidden="true">00</span><span class="sr">Wedding</span>`, `<span aria-hidden="true">02</span><span class="sr">Travel</span>`,
		`<p class="lbl">One</p><h2>Schedule</h2><p class="lbl">6 events</p>`, `href="#schedule">Begin`, `id="schedule"`, `class="cd-sign"`,
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("the elegant home lacks %q", want)
		}
	}
	if countOf(doc, `aria-current="page"`) != 1 {
		t.Error("one current screen in the bar, and the chapter index does not repeat it")
	}
}
