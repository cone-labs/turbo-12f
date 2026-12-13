package ui

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// shopSiteSpecs are the shop samples plus a spec with the pages a shop has besides its products: a story (a list that sells
// nothing), a contact form and a settings page.
func shopSiteSpecs() map[string]rolecontext.MockUISpec {
	specs := shopSamples()
	bakery := specs["bakery"]
	story := rolecontext.MockUISpec{
		Template: rolecontext.TemplateEcommerce, Mood: "warm", Font: "serif", Brand: "Hearth & Rye", Theme: bakery.Theme,
		Screens: []rolecontext.MockScreen{
			bakery.Screens[0],
			{ID: "story", Layout: "list", Name: "Our story", Headline: "Baked before dawn", Tagline: "We started in a garage in 2009 with one oven and a lot of rye.", Cta: "Visit us",
				Items: []rolecontext.MockItem{{Title: "2009", Text: "The first loaf"}, {Title: "2015", Text: "A second oven"}, {Title: "2024", Text: "Three shops"}}},
			{ID: "contact", Layout: "form", Name: "Contact", Headline: "Say hello", Cta: "Send",
				Items: []rolecontext.MockItem{{Title: "Name"}, {Title: "Email"}, {Title: "Message"}}},
			{ID: "prefs", Layout: "settings", Name: "Preferences", Headline: "Your preferences", Cta: "Save",
				Items: []rolecontext.MockItem{{Title: "Delivery day", Meta: "Friday"}, {Title: "Sliced loaves", Meta: "Yes"}}},
		},
	}
	specs["story"] = story
	clean := story
	clean.Mood, clean.Brand, clean.Theme = "techy", "Torque Cycles", specs["bikes"].Theme
	specs["story-clean"] = clean
	dark := bakery
	dark.Brand = "Night Oven"
	dark.Theme = sampleTheme("#0b0b12", "#16161f", "#f5f5f7", "#a1a1aa", "#a78bfa", "#38bdf8", "#f59e0b")
	specs["bakery-dark"] = dark
	grey := specs["outfit"]
	grey.Brand = "Ash & Clay"
	grey.Theme = sampleTheme("#f4f4f4", "#ffffff", "#222222", "#666666", "#777777", "#999999", "#888888")
	specs["outfit-grey"] = grey
	specs["worst"] = shopWorstCase()
	return specs
}

var shopDevices = []string{"desktop", "tablet", "mobile"}

// Every screen of every shop spec is drawn from a site template on every device: nothing is left to the drawn shop, no
// slot is left open, and the brand, the headline, a link to every screen and the comment layer are on the page.
func TestShopScreensAreAllDrawnFromSiteTemplates(t *testing.T) {
	for name, spec := range shopSiteSpecs() {
		for _, sc := range spec.Screens {
			for _, device := range shopDevices {
				id := siteTemplateFor(spec, sc, device)
				if id == "" || siteTemplateByID(id) == nil {
					t.Errorf("%s/%s/%s: no site template (%q)", name, sc.ID, device, id)
					continue
				}
				doc := renderMockUI(spec, sc.ID, device, designBrand, "n", mockNow)
				if strings.Contains(doc, "{{") {
					t.Errorf("%s/%s/%s: a slot or placeholder is left on the page", name, sc.ID, device)
				}
				if strings.Contains(doc, `data-flavour=`) {
					t.Errorf("%s/%s/%s: the drawn shop answered instead of %s", name, sc.ID, device, id)
				}
				text := pageText(doc)
				if !strings.Contains(text, spec.Brand) {
					t.Errorf("%s/%s/%s: the brand %q is missing from the page", name, sc.ID, device, spec.Brand)
				}
				// a headline longer than the title box allows gives way to the screen's name
				if head := clipWords(sc.Headline, 24); len(sc.Headline) <= 60 && !strings.Contains(text, head) {
					t.Errorf("%s/%s/%s: the headline %q is missing from the page", name, sc.ID, device, head)
				}
				for _, other := range spec.Screens {
					if !strings.Contains(doc, `data-screen="`+other.ID+`"`) {
						t.Errorf("%s/%s/%s: no link to the %q screen", name, sc.ID, device, other.ID)
					}
				}
				if !strings.Contains(doc, `aria-current="page"`) {
					t.Errorf("%s/%s/%s: the shown screen is not marked in the navigation", name, sc.ID, device)
				}
				if !strings.Contains(doc, `<script nonce="n">`) || !strings.Contains(doc, "#t12-pins") {
					t.Errorf("%s/%s/%s: the comment layer is not on the page", name, sc.ID, device)
				}
				if !strings.Contains(doc, `--mk-primary:`+spec.Theme.Primary) {
					t.Errorf("%s/%s/%s: the project's primary colour is not on the page", name, sc.ID, device)
				}
			}
		}
	}
}

func siteShopSpec(mood string, screens ...rolecontext.MockScreen) rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplateEcommerce, Mood: mood, Font: "sans", Brand: "Marlowe",
		Theme:   sampleTheme("#fbf7ef", "#ffffff", "#2b2a26", "#625a4d", "#4d6152", "#8a5a2b", "#b45309"),
		Screens: screens,
	}
}

func siteShopItems(n int) []rolecontext.MockItem {
	items := make([]rolecontext.MockItem, n)
	for i := range items {
		items[i] = rolecontext.MockItem{Title: "Loaf " + string(rune('A'+i)), Meta: "$9.50"}
	}
	return items
}

// The look is the mood's, as the drawn shop chose it; the page is the screen's layout; a shelf of up to four products is
// one row, longer is two; a cart is the one-row shelf; what sells nothing is the store's text page; a form is its form.
func TestShopSiteTemplateFollowsMoodAndLayout(t *testing.T) {
	shelf := func(n int) rolecontext.MockScreen {
		return rolecontext.MockScreen{ID: "shop", Name: "Shop", Headline: "Shop", Layout: "list", Items: siteShopItems(n)}
	}
	cart := rolecontext.MockScreen{ID: "cart", Name: "Cart", Headline: "Cart", Items: siteShopItems(2)}
	product := rolecontext.MockScreen{ID: "loaf", Name: "Loaf", Headline: "Loaf", Layout: "detail", Items: []rolecontext.MockItem{{Title: "Price", Meta: "$9.50"}, {Title: "Size", Text: "Whole"}}}
	story := rolecontext.MockScreen{ID: "story", Name: "Story", Headline: "Story", Layout: "list", Items: []rolecontext.MockItem{{Title: "2009", Text: "First loaf"}}}
	aboutProduct := rolecontext.MockScreen{ID: "about", Name: "About", Headline: "About", Layout: "detail", Items: []rolecontext.MockItem{{Title: "Founded", Text: "2009"}}}
	contact := rolecontext.MockScreen{ID: "contact", Name: "Contact", Headline: "Contact", Layout: "form", Items: []rolecontext.MockItem{{Title: "Name"}, {Title: "Email"}}}
	prefs := rolecontext.MockScreen{ID: "prefs", Name: "Preferences", Headline: "Preferences", Layout: "settings", Items: []rolecontext.MockItem{{Title: "Day", Meta: "Friday"}}}
	week := rolecontext.MockScreen{ID: "week", Name: "Week", Headline: "Delivery week", Layout: "calendar", Items: []rolecontext.MockItem{{Title: "Loaf", Meta: "Mon 9:00"}}}
	for _, c := range []struct {
		name string
		mood string
		scr  rolecontext.MockScreen
		want string
	}{
		{"warm shelf of eight", "warm", shelf(8), "shop-volare-shelf"},
		{"festive shelf of five", "festive", shelf(5), "shop-volare-shelf"},
		{"playful shelf of four", "playful", shelf(4), "shop-volare-shelf4"},
		{"elegant shelf of one", "elegant", shelf(1), "shop-volare-shelf4"},
		{"techy shelf of eight", "techy", shelf(8), "shop-horizon-shelf"},
		{"bold shelf of three", "bold", shelf(3), "shop-horizon-shelf4"},
		{"calm shelf of six", "calm", shelf(6), "shop-horizon-shelf"},
		{"dark shelf of four", "dark", shelf(4), "shop-horizon-shelf4"},
		{"warm cart", "warm", cart, "shop-volare-shelf4"},
		{"clean cart", "techy", cart, "shop-horizon-shelf4"},
		{"warm product", "warm", product, "shop-volare-product"},
		{"clean product", "bold", product, "shop-horizon-product"},
		{"warm list that sells nothing", "warm", story, "shop-volare-info"},
		{"clean list that sells nothing", "techy", story, "shop-horizon-info"},
		{"detail that sells nothing", "warm", aboutProduct, "shop-volare-info"},
		{"warm form", "warm", contact, "shop-volare-form"},
		{"clean form", "techy", contact, "shop-horizon-info"},
		{"warm settings", "warm", prefs, "shop-volare-info"},
		{"clean calendar", "techy", week, "shop-horizon-info"},
	} {
		spec := siteShopSpec(c.mood, c.scr)
		for _, device := range shopDevices {
			if got := siteTemplateFor(spec, c.scr, device); got != c.want {
				t.Errorf("%s on %s: %q, want %q", c.name, device, got, c.want)
			}
		}
	}
	// no mood: a dark ground is the clean shop, a light one too (the calm shop stands in for the clean one)
	dark := siteShopSpec("", shelf(8))
	dark.Theme = sampleTheme("#0b0b12", "#16161f", "#f5f5f7", "#a1a1aa", "#a78bfa", "#38bdf8", "#f59e0b")
	if got := siteTemplateFor(dark, dark.Screens[0], "desktop"); got != "shop-horizon-shelf" {
		t.Errorf("a dark shop with no mood: %q", got)
	}
}

// The screen's own products fill the cards of the shelf and the cart, in order, with their prices.
func TestShopShelfAndCartShowTheScreensProductsAndPrices(t *testing.T) {
	for name, spec := range shopSamples() {
		for _, sc := range spec.Screens {
			if layoutOf(sc) != layoutList && layoutOf(sc) != layoutCart {
				continue
			}
			text := pageText(renderMockUI(spec, sc.ID, "desktop", designBrand, "n", mockNow))
			from := 0
			for _, it := range sc.Items {
				at := strings.Index(text[from:], clipWords(it.Title, 20))
				if at < 0 {
					t.Errorf("%s/%s: the product %q is missing, or out of order", name, sc.ID, it.Title)
					continue
				}
				from += at
				if price, _, ok := strings.Cut(it.Meta, " was "); ok && strings.HasPrefix(price, "$") && !strings.Contains(text, price) {
					t.Errorf("%s/%s: the price %q of %q is missing", name, sc.ID, price, it.Title)
				}
			}
		}
	}
}

// The product page is the screen's own: its title, its price and its facts.
func TestShopProductPageHoldsTheProductsPriceAndFacts(t *testing.T) {
	for name, spec := range shopSamples() {
		for _, sc := range spec.Screens {
			if layoutOf(sc) != layoutDetail {
				continue
			}
			text := pageText(renderMockUI(spec, sc.ID, "desktop", designBrand, "n", mockNow))
			if !strings.Contains(text, clipWords(sc.Headline, 24)) {
				t.Errorf("%s/%s: the product's name is missing", name, sc.ID)
			}
			price, _, _ := strings.Cut(sc.Items[0].Meta, " was ")
			if !strings.Contains(text, price) {
				t.Errorf("%s/%s: the price %q is missing", name, sc.ID, price)
			}
			facts := 0
			for _, it := range sc.Items[1:] {
				if strings.Contains(text, clipWords(it.Title, 20)) || (it.Text != "" && strings.Contains(text, clipWords(it.Text, 20))) {
					facts++
				}
			}
			if facts == 0 {
				t.Errorf("%s/%s: none of the product's facts is on the page", name, sc.ID)
			}
		}
	}
}

// A form's fields are the screen's items.
func TestShopFormPageHoldsTheFormsFields(t *testing.T) {
	spec := shopSiteSpecs()["story"]
	text := pageText(renderMockUI(spec, "contact", "desktop", designBrand, "n", mockNow))
	for _, field := range spec.Screens[2].Items {
		if !strings.Contains(text, field.Title) {
			t.Errorf("the field %q is missing from the form page", field.Title)
		}
	}
	if !strings.Contains(text, "Send") {
		t.Error("the form's button words are missing")
	}
}

// A template keeps none of the store's words: every text is a slot, so the page holds no sentence of its own.
func TestShopTemplatesHoldNoTextOfTheirOwn(t *testing.T) {
	slotRe := regexp.MustCompile(`\{\{[a-z0-9]+\}\}`)
	for _, id := range siteTemplateIDs(t) {
		if !strings.HasPrefix(id, "shop-") {
			continue
		}
		tpl := siteTemplateByID(id)
		text := slotRe.ReplaceAllString(pageText(tpl.html), " ")
		for _, w := range regexp.MustCompile(`[A-Za-z]{3,}`).FindAllString(text, -1) {
			t.Errorf("%s: the page says %q outside its slots", id, w)
			break
		}
		low := strings.ToLower(tpl.html)
		// class names and the style sheet stay as they are; what a reader sees, and what an attribute says, may not name
		// the store, its products or its files
		for _, m := range regexp.MustCompile(`(?s)<style.*?</style>`).Split(low, -1) {
			if hit := ownNames.FindString(attrAndText(m)); hit != "" {
				t.Errorf("%s: the page still names %q", id, hit)
			}
		}
	}
}

var ownNames = regexp.MustCompile(`\b(volare|shopify|horizon|hamilton|tapered|saturdays|shaggy|cardigan|sourdough)\b|/cdn/|\.(jpe?g|png|webp)`)

var (
	classRe = regexp.MustCompile(`\s(class|id)="[^"]*"`)
	tagName = regexp.MustCompile(`</?[a-z][\w-]*`)
)

// attrAndText is what a page says outside its class names, ids and tag names.
func attrAndText(doc string) string {
	return tagName.ReplaceAllString(classRe.ReplaceAllString(doc, ""), "<")
}

// TestWriteShopSiteSamples writes every shop sample screen as the site-first renderer draws it, for looking at in a browser.
func TestWriteShopSiteSamples(t *testing.T) {
	dir := os.Getenv("T12_MOCK_HTML_DIR")
	if dir == "" {
		t.Skip("T12_MOCK_HTML_DIR names the folder the sample pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, spec := range shopSiteSpecs() {
		for _, s := range spec.Screens {
			for _, device := range shopDevices {
				doc := renderMockUI(spec, s.ID, device, designBrand, "n", mockNow)
				if err := os.WriteFile(filepath.Join(dir, "site-shop-"+name+"__"+s.ID+"__"+device+".html"), []byte(doc), 0o644); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}
