package ui

import (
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
		{"a serif wedding is the elegant page", cdWeddingSpec(), `data-look="elegant">`},
		{"a bold sans conference is the bold page", cdLaunchSpec(), `data-look="bold">`},
		{"a festive rounded party is elegant and centred", cdBirthdaySpec(), `data-look="elegant" data-align="centre">`},
		{"a festive display New Year is bold", cdNewYearSpec(), `data-look="bold">`},
	} {
		doc := renderMockUI(tc.spec, "home", "desktop", designBrand, "n", mockNow)
		if !strings.Contains(doc, tc.attrs) {
			t.Errorf("%s: want %q", tc.name, tc.attrs)
		}
	}
	playful := cdLaunchSpec()
	playful.Mood = "playful"
	if doc := renderMockUI(playful, "home", "desktop", designBrand, "n", mockNow); !strings.Contains(doc, `data-look="bold" data-round>`) {
		t.Error("a playful page keeps the rounded corners")
	}
	calm := cdLaunchSpec()
	calm.Mood = "calm"
	if doc := renderMockUI(calm, "home", "desktop", designBrand, "n", mockNow); !strings.Contains(doc, `data-look="elegant">`) {
		t.Error("a calm mood is the elegant page whatever the font")
	}
}

func TestACountdownOpeningSetsNamesPlaceAndActionLikeTheReferences(t *testing.T) {
	wedding := renderMockUI(cdWeddingSpec(), "home", "desktop", designBrand, "n", mockNow)
	for _, want := range []string{
		`<h1 class="display"><span class="nm">Ines</span><span class="nm j">&amp;</span><span class="nm">Rafael</span></h1>`,
		`<p class="cd-date">12 June 2027<i aria-hidden="true"></i><em>Quinta do Vale, Porto</em></p>`,
	} {
		if !strings.Contains(wedding, want) {
			t.Errorf("the wedding opening lacks %q", want)
		}
	}
	if strings.Contains(wedding, `class="lede"`) || strings.Contains(wedding, `class="cd-strip"`) {
		t.Error("a short place sits on the date line, and the elegant page has no strip of facts")
	}
	sentence := cdWeddingSpec()
	sentence.Screens[0].Tagline = "Join us for the ceremony, dinner and dancing at Quinta do Vale."
	if doc := renderMockUI(sentence, "home", "desktop", designBrand, "n", mockNow); !strings.Contains(doc, `<p class="lede">Join us`) || strings.Contains(doc, `<em>Join`) {
		t.Error("a sentence is the lede under the date, not the place")
	}
	headline := cdWeddingSpec()
	headline.Screens[0].Headline = "We are getting married"
	if doc := renderMockUI(headline, "home", "desktop", designBrand, "n", mockNow); strings.Contains(doc, `class="nm`) {
		t.Error("a headline that is not two names is not split into lines")
	}

	launch := renderMockUI(cdLaunchSpec(), "home", "desktop", designBrand, "n", mockNow)
	strip := launch[strings.Index(launch, `class="cd-strip"`):strings.Index(launch, `<h1`)]
	for _, want := range []string{`<b>25 May 2027</b><span>09:00</span>`, `<b>Fish Market Hall, Bergen</b>`, `>Get tickets<`} {
		if !strings.Contains(strip, want) {
			t.Errorf("the strip of facts lacks %q", want)
		}
	}
	if countOf(launch, ">Get tickets<") != 1 || primaryButtons(launch) != 1 {
		t.Error("one primary action, in the strip")
	}
}

func TestLaterCountdownScreensAreChaptersWithoutTheClock(t *testing.T) {
	travel := renderMockUI(cdWeddingSpec(), "travel", "desktop", designBrand, "n", mockNow)
	if m := mainOf(travel); strings.Contains(m, `class="clock"`) || strings.Contains(m, `data-target`) {
		t.Error("an information screen does not count down")
	}
	for _, want := range []string{`<h1 class="cd-t">Getting there</h1>`, `rows sched flat`, `<span class="meta">25 min</span>`, `<span class="meta">€120 a night</span>`} {
		if !strings.Contains(travel, want) {
			t.Errorf("the travel screen lacks %q", want)
		}
	}
	if countOf(travel, `class="row row-toggle"`) != 3 {
		t.Error("one row per item")
	}
	timed := cdWeddingSpec()
	timed.Screens[2].Items = []rolecontext.MockItem{{Title: "Shuttle out", Meta: "14:45"}, {Title: "Shuttle back", Meta: "00:00"}}
	if doc := renderMockUI(timed, "travel", "desktop", designBrand, "n", mockNow); !strings.Contains(doc, `<span class="t num">14:45</span>`) || strings.Contains(doc, `sched flat`) {
		t.Error("items with times lead with their time")
	}
}

func TestTheCountdownReplyScreenIsTheRegisterBlockOfItsFlavour(t *testing.T) {
	elegant := renderMockUI(cdWeddingSpec(), "rsvp", "desktop", designBrand, "n", mockNow)
	if countOf(elegant, `class="cd-choice"`) != 2 || !strings.Contains(elegant, `aria-pressed="true"`) || !strings.Contains(elegant, `class="form" data-k="form"`) {
		t.Error("the wedding reply is two answers, then the fields")
	}
	if strings.Index(elegant, `class="cd-choices"`) > strings.Index(elegant, `class="form"`) || primaryButtons(elegant) != 1 || strings.Contains(elegant, `class="clock"`) {
		t.Error("the answers come first, there is one action, and no clock")
	}
	bold := renderMockUI(cdLaunchSpec(), "register", "desktop", designBrand, "n", mockNow)
	if strings.Contains(mainOf(bold), `cd-choice`) || !strings.Contains(bold, `class="form" data-k="form"`) || primaryButtons(bold) != 1 {
		t.Error("the conference register is one box of fields and one action, with no wedding answers")
	}
	party := cdBirthdaySpec()
	party.Screens[1].Headline = "Reserve your spot"
	party.Screens[1].Name = "Reserve"
	party.Screens[1].ID = "reserve"
	if doc := renderMockUI(party, "reserve", "desktop", designBrand, "n", mockNow); strings.Contains(mainOf(doc), `cd-choice`) {
		t.Error("a reservation is not a yes or no")
	}
}

func TestTheCountdownClockStaysOneRowOfFourOnAPhone(t *testing.T) {
	doc := renderMockUI(cdWeddingSpec(), "home", "mobile", designBrand, "n", mockNow)
	if countOf(doc, `<b data-u=`) != 4 {
		t.Error("days, hours, minutes and seconds")
	}
	css := styleOf(doc)
	if strings.Contains(css, `repeat(2,minmax(0,1fr))}.clock`) || strings.Contains(css, `.clock>div:nth-child(3)`) {
		t.Error("the clock does not fall to two rows")
	}
}
