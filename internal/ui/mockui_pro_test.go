package ui

import (
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

func TestProIsChosenPerAppFromItsMoodAndItsNumbers(t *testing.T) {
	for name, c := range map[string]struct {
		spec rolecontext.MockUISpec
		want bool
	}{
		"a budget app, calm, first screen is the budget": {householdSpec(), true},
		"a bold studio":   {studioSpec(), true},
		"a techy console": {relaySpec(), true},
		"a dark mood":     {ledgerSpec(), true},
		"a planner with one budget screen among tasks": {plannerMock(), false},
		"a bakery whose pantry is the only gauge":      {bakerySpec(), false},
		"a planner as a phone app": {func() rolecontext.MockUISpec {
			s := householdSpec()
			s.Template = rolecontext.TemplateMobileApp
			return s
		}(), false},
		"a budget app that opens on its tasks": {plannerView(householdSpec()), false},
	} {
		if got := proApp(c.spec); got != c.want {
			t.Errorf("%s: proApp = %v, want %v", name, got, c.want)
		}
	}
}

func TestTheMoodPicksTheProductTheShellBorrowsFrom(t *testing.T) {
	for _, c := range []struct {
		spec rolecontext.MockUISpec
		want string
	}{{relaySpec(), proNeon}, {householdSpec(), proVercel}, {studioSpec(), proVercel}} {
		doc := renderDrawnMockUI(c.spec, c.spec.Screens[0].ID, "desktop", designCircuit, "n", mockNow)
		if !strings.Contains(doc, `data-pro="`+c.want+`"`) {
			t.Errorf("%s is not drawn as %s", c.spec.Brand, c.want)
		}
	}
}

func TestAVercelShellIsATeamSwitcherASearchAnIconNavAndASlimBar(t *testing.T) {
	doc := renderDrawnMockUI(householdSpec(), "budget", "desktop", designCircuit, "n", mockNow)
	for _, want := range []string{`class="px-team"`, `class="px-find"`, `<kbd>F</kbd>`, `<span class="nl">Tasks</span><span class="ct num">5</span>`, `class="px-top" data-k="topbar"`, `class="px-foot"`, `data-k="keys"`, `role="separator"`} {
		if !strings.Contains(doc, want) {
			t.Errorf("the shell lacks %q", want)
		}
	}
	side := doc[strings.Index(doc, `<aside`):strings.Index(doc, `</aside>`)]
	if strings.Count(side, `aria-current="page"`) != 1 {
		t.Error("one current screen in the sidebar")
	}
	if n := strings.Count(doc, `class="btn px-cta"`); n != 1 {
		t.Errorf("%d primary actions in the bar, want 1", n)
	}
	if strings.Contains(side, `Budget</span><span class="ct`) || strings.Contains(side, `Settings</span><span class="ct`) {
		t.Error("a budget and the settings are not lists of things, so they carry no count")
	}
}

func TestANeonShellPutsItsActionInThePageHeaderNotInTheBar(t *testing.T) {
	doc := renderDrawnMockUI(relaySpec(), "deployments", "desktop", designCircuit, "n", mockNow)
	for _, want := range []string{`class="px-gs"`, `class="px-sel"`, `class="px-conn"`, `data-k="header"`, `<nav class="px-bc"`} {
		if want == `<nav class="px-bc"` {
			want = `class="px-bc"`
		}
		if !strings.Contains(doc, want) {
			t.Errorf("the console lacks %q", want)
		}
	}
	head := doc[strings.Index(doc, `<header class="px-ph"`):]
	head = head[:strings.Index(head, `</header>`)]
	if !strings.Contains(head, `class="btn px-cta"`) || strings.Contains(doc[:strings.Index(doc, `<aside`)], `class="btn px-cta"`) {
		t.Error("Neon keeps the action in the page header, once")
	}
}

func TestAFormAndARecordKeepTheirActionInTheBodyNotInTheBar(t *testing.T) {
	for _, id := range []string{"new-token", "deploy-detail"} {
		for _, spec := range []rolecontext.MockUISpec{relaySpec(), func() rolecontext.MockUISpec { s := relaySpec(); s.Mood = "bold"; return s }()} {
			doc := renderDrawnMockUI(spec, id, "desktop", designCircuit, "n", mockNow)
			if got := primaryButtons(doc); got != 1 {
				t.Errorf("%s/%s: %d primary buttons in the page, want the one its body brings", spec.Mood, id, got)
			}
			if strings.Contains(doc[:strings.Index(doc, `<main`)], `class="btn px-cta"`) {
				t.Errorf("%s/%s: the bar repeats the body's action", spec.Mood, id)
			}
		}
	}
}

func TestTheUsageCardReadsEachRowsNumbersAsWritten(t *testing.T) {
	spec := relaySpec()
	spec.Mood = "bold"
	doc := renderDrawnMockUI(spec, "usage", "desktop", designCircuit, "n", mockNow)
	for _, want := range []string{`<em>3.4M</em> / 5M`, `<em>92 GB</em> / 100 GB`, `<em>71 hours</em> / 100 hours`, `<em>9.1k</em> / 10k`} {
		if !strings.Contains(doc, want) {
			t.Errorf("the usage card lacks %q", want)
		}
	}
	for _, want := range []string{`aria-label="Bandwidth: 92%"`, `class="pxr warn"`} {
		if !strings.Contains(doc, want) {
			t.Errorf("the rings lack %q", want)
		}
	}
	if strings.Contains(doc, "3,409") || strings.Contains(doc, "5,010") {
		t.Error("rows in different units were added into one total")
	}
}

func TestRowsInDifferentUnitsAreDrawnAsAShareOfTheirLimitAndMoneyInItsOwnUnit(t *testing.T) {
	mixed := renderDrawnMockUI(relaySpec(), "usage", "desktop", designCircuit, "n", mockNow)
	if !strings.Contains(mixed, `aria-label="Share of each limit used, by row"`) || !strings.Contains(mixed, `>100%</span>`) {
		t.Error("mixed units are a share of each limit with a 100% line")
	}
	money := renderDrawnMockUI(householdSpec(), "budget", "desktop", designCircuit, "n", mockNow)
	if !strings.Contains(money, `aria-label="Used and limit by row"`) || !strings.Contains(money, `$2k`) {
		t.Error("one unit is plotted in it, with the limit beside the spend")
	}
	if !strings.Contains(money, `<p class="px-lg"><span class="u">Used</span><span class="l">Limit</span></p>`) {
		t.Error("the chart names its two lines")
	}
}

func TestTheAlertsCardSaysWhatIsPastItsLimitFromTheNumbers(t *testing.T) {
	doc := renderDrawnMockUI(householdSpec(), "budget", "desktop", designCircuit, "n", mockNow)
	if !strings.Contains(doc, `Clothing is $22 past its limit.`) {
		t.Error("the alert names the row and how far it is over")
	}
	fine := householdSpec()
	for i := range fine.Screens[0].Items {
		fine.Screens[0].Items[i].Meta = "$10 / $500 limit"
	}
	if !strings.Contains(renderDrawnMockUI(fine, "budget", "desktop", designCircuit, "n", mockNow), `Everything is within its limit.`) {
		t.Error("with room everywhere the card says so and offers no review button")
	}
}

func TestAConsoleReadsItsOwnStateWordsAndKeepsTheRestOfTheMeta(t *testing.T) {
	doc := renderDrawnMockUI(relaySpec(), "deployments", "desktop", designCircuit, "n", mockNow)
	for _, want := range []string{`<span class="pxs ok"><i aria-hidden="true"></i>Ready</span>`, `<span class="pxs info"><i aria-hidden="true"></i>Building</span>`, `<span class="pxp bad"><i aria-hidden="true"></i>Failed</span>`, `data-l="Details">2m ago</td>`} {
		if !strings.Contains(doc, want) {
			t.Errorf("the table lacks %q", want)
		}
	}
	tone, word, rest := pxStatus(rolecontext.MockItem{Title: "Replace the tap", Meta: "Done · Sam"})
	if tone != "ok" || word != "Done" || rest != "Sam" {
		t.Errorf("Done · Sam read as %q %q %q", tone, word, rest)
	}
	if tone, word, rest := pxStatus(rolecontext.MockItem{Title: "Paid", Meta: "5 coins", Emoji: "✅"}); tone != "ok" || word != "Done" || rest != "5 coins" {
		t.Errorf("a done row keeps its score: %q %q %q", tone, word, rest)
	}
}

func TestAPhoneGetsTheScreensInADrawerThatNeedsNoScript(t *testing.T) {
	for _, spec := range []rolecontext.MockUISpec{householdSpec(), relaySpec()} {
		doc := renderDrawnMockUI(spec, spec.Screens[0].ID, "mobile", designCircuit, "n", mockNow)
		if !strings.Contains(doc, `id="px-menu" popover`) || !strings.Contains(doc, `popovertarget="px-menu"`) {
			t.Errorf("%s: the menu button opens no drawer", spec.Brand)
		}
		if strings.Count(doc, "<script") != 1 {
			t.Errorf("%s: the drawer brought a script", spec.Brand)
		}
		if !regexp.MustCompile(`\.px-pop:not\(:popover-open\)\{display:none\}`).MatchString(doc) {
			t.Errorf("%s: a closed drawer is drawn", spec.Brand)
		}
	}
}

func TestTheNeonBannerIsDrawnOnlyWhereARowIsNearItsLimit(t *testing.T) {
	if doc := renderDrawnMockUI(relaySpec(), "usage", "desktop", designCircuit, "n", mockNow); !strings.Contains(doc, `class="px-banner"`) || !strings.Contains(doc, `Email sends is at 91% of its limit.`) {
		t.Error("a row at 91% earns the banner")
	}
	if doc := renderDrawnMockUI(relaySpec(), "domains", "desktop", designCircuit, "n", mockNow); strings.Contains(doc, `class="px-banner"`) {
		t.Error("a screen with no numbers has no banner")
	}
}

func TestEveryProScreenIsAWholePageInEveryDesign(t *testing.T) {
	for name, spec := range proSamples() {
		for _, s := range spec.Screens {
			for _, d := range allDesigns {
				doc := renderDrawnMockUI(spec, s.ID, "desktop", d, "n", mockNow)
				if !strings.Contains(doc, `<h1>`) || strings.Contains(doc, "%!") || !strings.Contains(doc, `data-shell="pro"`) {
					t.Errorf("%s/%s/%s is not a whole pro page", name, s.ID, d)
				}
			}
		}
	}
}
