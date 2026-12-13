package ui

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// shopSamples are four real-world shops, one per flavour and a plant shop that has a badge word and a long title.
func shopSamples() map[string]rolecontext.MockUISpec {
	return map[string]rolecontext.MockUISpec{
		"bakery": {
			Template: rolecontext.TemplateEcommerce, Mood: "warm", Font: "serif", Brand: "Hearth & Rye",
			Theme: sampleTheme("#f6f1e7", "#ffffff", "#2f2a22", "#625a4d", "#4d6152", "#8a5a2b", "#b45309"),
			Screens: []rolecontext.MockScreen{
				{ID: "bread", Layout: "list", Name: "Bread", Eyebrow: "Christmas pre-orders open. Order online by 18 December for Christmas Eve delivery.", Headline: "Sourdough breads", Tagline: "Every loaf is long fermented for 36 hours, baked in a stone-floor oven before dawn and sold the same morning.", Cta: "View cart",
					Items: []rolecontext.MockItem{
						{Title: "Grain sourdough", Meta: "$9.50"},
						{Title: "San Francisco sourdough", Meta: "$9.00"},
						{Title: "Jalapeño and cheddar tin loaf", Meta: "$12.00"},
						{Title: "Fig and walnut sourdough", Meta: "$10.00"},
						{Title: "Olive and thyme sourdough", Meta: "$9.50"},
						{Title: "Spiced-fruit English muffins (5 pack)", Meta: "$10.00"},
						{Title: "Turmeric tin loaf", Meta: "$9.50"},
						{Title: "Pain au levain", Meta: "$9.00"},
					}},
				{ID: "loaf", Layout: "detail", Name: "Grain sourdough", Eyebrow: "Sourdough", Headline: "Grain sourdough", Tagline: "Our signature loaf. Rye and wholemeal flours, lightly sweetened with molasses and packed with flaxseed, pumpkin, sesame and sunflower seeds. A dense, nutty crumb with plenty of texture.", Cta: "Add to cart",
					Items: []rolecontext.MockItem{
						{Title: "Price", Meta: "$9.50"}, {Title: "Size", Text: "Whole, Sliced"}, {Title: "Weight", Text: "800 g"}, {Title: "Keeps", Text: "5 days in a paper bag, or freeze it sliced for a month"}, {Title: "Collect", Text: "From 7:30, Tuesday to Saturday, at the bakery door on Cuba Street"}, {Title: "Delivery", Text: "Auckland and Waikato, Tuesday and Friday"},
					}},
				{ID: "cart", Name: "Cart", Headline: "Cart", Tagline: "Free delivery on orders over $60.", Cta: "Checkout",
					Items: []rolecontext.MockItem{
						{Title: "Grain sourdough", Text: "Whole loaf", Meta: "$9.50"}, {Title: "San Francisco sourdough", Text: "Sliced", Meta: "$9.00"}, {Title: "Fig and walnut sourdough", Text: "Whole loaf", Meta: "$10.00"},
					}},
			},
		},
		"ceramics": {
			Template: rolecontext.TemplateEcommerce, Mood: "calm", Font: "sans", Brand: "Kiln & Co.",
			Theme: sampleTheme("#f3efe9", "#ffffff", "#232323", "#5d5b57", "#3f5147", "#8c6b4f", "#a65d3f"),
			Screens: []rolecontext.MockScreen{
				{ID: "shop", Layout: "list", Name: "Shop", Eyebrow: "Free postage on orders over $50 within the UK", Headline: "Everyday ceramics", Tagline: "Thrown and glazed by hand in a small studio in Leeds.", Cta: "View all",
					Items: []rolecontext.MockItem{
						{Title: "Stoneware mug", Text: "Speckled oat glaze, 300 ml", Meta: "$28"},
						{Title: "Low serving bowl", Text: "Fits four, dishwasher safe", Meta: "$64"},
						{Title: "Bud vase", Text: "Hand pinched, matt white", Meta: "$38"},
						{Title: "Dinner plate", Text: "27 cm, set of two", Meta: "$72"},
						{Title: "Milk jug", Text: "Pours clean, 400 ml", Meta: "$34"},
						{Title: "Oil bottle", Text: "Cork stopper included", Meta: "Sold out"},
						{Title: "Salt cellar", Text: "With a wooden spoon", Meta: "$26"},
						{Title: "Serving platter", Text: "40 cm, oat glaze", Meta: "$58 was $72"},
					}},
				{ID: "mug", Layout: "detail", Name: "Stoneware mug", Eyebrow: "Mugs", Headline: "Stoneware mug", Tagline: "A generous 300 ml mug with a thumb rest, glazed in a speckled oat white that shows the clay through.", Cta: "Add to cart",
					Items: []rolecontext.MockItem{
						{Title: "Price", Meta: "$28 was $34"}, {Title: "Glaze", Text: "Oat, Moss, Clay"}, {Title: "Size", Text: "300 ml"}, {Title: "Care", Text: "Dishwasher and microwave safe"}, {Title: "Ships", Text: "Within 3 working days from the studio in Leeds"}, {Title: "Returns", Text: "Free within 30 days if it arrives damaged"},
					}},
				{ID: "basket", Name: "Basket", Headline: "Your basket", Cta: "Check out",
					Items: []rolecontext.MockItem{
						{Title: "Stoneware mug", Text: "Oat glaze", Meta: "$56"}, {Title: "Bud vase", Text: "Matt white", Meta: "$38"},
					}},
			},
		},
		"bikes": {
			Template: rolecontext.TemplateEcommerce, Mood: "techy", Font: "sans", Brand: "Torque Cycles",
			Theme: sampleTheme("#ffffff", "#f5f5f5", "#111111", "#595959", "#111111", "#4f46e5", "#e11d48"),
			Screens: []rolecontext.MockScreen{
				{ID: "parts", Layout: "list", Name: "Parts", Headline: "Components", Tagline: "Race-proven parts for road and gravel.", Cta: "View all",
					Items: []rolecontext.MockItem{
						{Title: "Carbon handlebar", Text: "420 mm, 31.8 clamp", Meta: "$189"},
						{Title: "Tubeless tyre 700x32", Text: "Gravel and road", Meta: "$62"},
						{Title: "Ceramic bottom bracket", Text: "BSA threaded", Meta: "$94"},
						{Title: "Clipless pedals", Meta: "$139"},
						{Title: "Aero bottle cage", Text: "Weighs 22 g", Meta: "New"},
						{Title: "Chain wax kit", Text: "Lasts 600 km", Meta: "$29"},
						{Title: "Gravel wheelset", Text: "Tubeless ready, 1,540 g", Meta: "$720"},
						{Title: "Aero saddle", Text: "Carbon rails, 143 mm", Meta: "$159"},
					}},
				{ID: "bar", Layout: "detail", Name: "Handlebar", Eyebrow: "Cockpit", Headline: "Carbon handlebar", Tagline: "Compact drop, 420 mm wide, 31.8 mm clamp. Laid up in Taiwan, tested to 3x the ISO load.", Cta: "Add to cart",
					Items: []rolecontext.MockItem{
						{Title: "Price", Meta: "$189"}, {Title: "Width", Text: "400, 420, 440 mm"}, {Title: "Weight", Text: "218 g"}, {Title: "Warranty", Text: "5 years, covering cracks and delamination"}, {Title: "Shipping", Text: "Ships free within two working days"},
					}},
				{ID: "cart", Name: "Cart", Headline: "Cart", Cta: "Check out",
					Items: []rolecontext.MockItem{
						{Title: "Carbon handlebar", Text: "420 mm", Meta: "$189"}, {Title: "Tubeless tyre 700x32", Text: "Pair", Meta: "$124"}, {Title: "Chain wax kit", Meta: "$29"},
					}},
			},
		},
		"outfit": {
			Template: rolecontext.TemplateEcommerce, Mood: "bold", Font: "sans", Brand: "North Quay",
			Theme: sampleTheme("#ffffff", "#f5f5f5", "#222222", "#5c5c5c", "#111111", "#2f2b2a", "#5f6b3c"),
			Screens: []rolecontext.MockScreen{
				{ID: "all", Layout: "list", Name: "Shop", Headline: "Products", Cta: "View cart",
					Items: []rolecontext.MockItem{
						{Title: "Allied down hooded jacket", Meta: "$545.00"},
						{Title: "Tapered wool pants", Meta: "$211.00"},
						{Title: "Standard crew sweatshirt", Meta: "$128.00"},
						{Title: "Merino open polo", Meta: "$211.00"},
						{Title: "Boa fleece zip jacket", Meta: "$218.00"},
						{Title: "Cafe long-sleeve tee", Meta: "$70.00"},
						{Title: "Flannel work shirt", Meta: "Sold out"},
						{Title: "Chambray overshirt", Meta: "$204.00"},
					}},
				{ID: "jacket", Layout: "detail", Name: "Jacket", Headline: "Allied down hooded jacket", Tagline: "A packable down jacket cut roomy through the body, with a storm hood and a two-way zip.", Cta: "Add to cart",
					Items: []rolecontext.MockItem{
						{Title: "Price", Meta: "$545.00"}, {Title: "Size", Text: "XS, S, M, L, XL, XXL"}, {Title: "Fill", Text: "800 down"}, {Title: "Care", Text: "Machine wash cold, tumble dry low with two dryer balls"}, {Title: "Shipping", Text: "Free over $250"},
					}},
				{ID: "cart", Name: "Cart", Headline: "Cart", Cta: "Check out",
					Items: []rolecontext.MockItem{
						{Title: "Allied down hooded jacket", Text: "M", Meta: "$545.00"},
					}},
			},
		},
		"plants": {
			Template: rolecontext.TemplateEcommerce, Mood: "festive", Font: "rounded", Brand: "Leaf Society",
			Theme: sampleTheme("#fdf8f1", "#ffffff", "#1d2b20", "#4b5b4e", "#1f6f43", "#b45309", "#c2410c"),
			Screens: []rolecontext.MockScreen{
				{ID: "plants", Layout: "list", Name: "Plants", Eyebrow: "Free delivery on orders over $60", Headline: "Easy houseplants", Tagline: "Healthy, potted and posted in recycled packaging.", Cta: "View cart",
					Items: []rolecontext.MockItem{
						{Title: "Monstera deliciosa", Text: "Medium, 40 cm", Meta: "$48"},
						{Title: "Snake plant", Text: "Low light, hard to kill", Meta: "Sale"},
						{Title: "Pothos in a terracotta pot", Meta: "$22"},
						{Title: "Rubber plant", Text: "Glossy leaves", Meta: "$36"},
					}},
				{ID: "cart", Name: "Cart", Headline: "Cart", Cta: "Checkout",
					Items: []rolecontext.MockItem{{Title: "Monstera deliciosa", Text: "Medium", Meta: "$48"}, {Title: "Pothos in a terracotta pot", Meta: "$22"}}},
			},
		},
	}
}

// shopKinds names one product for every drawing the shop has, so a shelf of them is the art's contact sheet.
func shopKinds() rolecontext.MockUISpec {
	var items []rolecontext.MockItem
	for _, k := range []string{"Sliced grain loaf", "English muffins", "Baguette", "Tin loaf", "Rye batard", "Sourdough boule", "Stoneware mug", "Serving bowl", "Dinner plates", "Water jug", "Bud vase", "Honey jar", "Olive oil bottle", "Snake plant", "Monstera", "Gift box", "Down jacket", "Cotton tee", "Tapered pants", "Crew sweatshirt", "Gravel tyre", "Chainring", "Handlebar", "Coffee beans"} {
		items = append(items, rolecontext.MockItem{Title: k, Meta: "$10"})
	}
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplateEcommerce, Mood: "calm", Font: "sans", Brand: "Kinds",
		Theme:   sampleTheme("#f6f1e7", "#ffffff", "#2f2a22", "#625a4d", "#4d6152", "#8a5a2b", "#b45309"),
		Screens: []rolecontext.MockScreen{{ID: "all", Layout: "list", Name: "All", Headline: "Every drawing", Items: items}},
	}
}

func TestEveryProductNameDrawsItsOwnKind(t *testing.T) {
	seen := map[string]bool{}
	for _, it := range shopKinds().Screens[0].Items {
		seen[artKindOf(it.Title, 0)] = true
	}
	if len(seen) != len(shopKinds().Screens[0].Items) {
		t.Errorf("%d names drew %d kinds: %v", len(shopKinds().Screens[0].Items), len(seen), seen)
	}
	for kind := range artBodies {
		if !seen[kind] {
			t.Errorf("no sample name draws %q", kind)
		}
	}
}

func TestWriteShopSamples(t *testing.T) {
	dir := os.Getenv("T12_MOCK_HTML_DIR")
	if dir == "" {
		t.Skip("T12_MOCK_HTML_DIR names the folder the sample pages are written to")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	specs := shopSamples()
	specs["worst"] = shopWorstCase()
	specs["kinds"] = shopKinds()
	for name, spec := range specs {
		for _, s := range spec.Screens {
			for _, design := range []string{designCircuit, designPaddock, designBrand} {
				for _, device := range []string{"desktop", "tablet", "mobile"} {
					doc := renderDrawnMockUI(spec, s.ID, device, design, "n", mockNow)
					f := filepath.Join(dir, "shop__"+name+"-"+s.ID+"__"+design+"__"+device+".html")
					if err := os.WriteFile(f, []byte(doc), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
}

func TestShopFlavourFollowsTheMood(t *testing.T) {
	for mood, want := range map[string]string{
		"warm": flavourWarm, "festive": flavourWarm, "playful": flavourWarm, "elegant": flavourWarm,
		"calm": flavourCalm, "techy": flavourClean, "bold": flavourClean, "dark": flavourClean,
	} {
		spec := shopSamples()["bakery"]
		spec.Mood = mood
		if doc := renderDrawnMockUI(spec, "bread", "desktop", designBrand, "n", mockNow); !strings.Contains(doc, `data-flavour="`+want+`"`) {
			t.Errorf("mood %s is not drawn as the %s shop", mood, want)
		}
	}
	spec := shopSamples()["bakery"]
	spec.Mood = ""
	if doc := renderDrawnMockUI(spec, "bread", "desktop", designBrand, "n", mockNow); !strings.Contains(doc, `data-flavour="calm"`) {
		t.Error("a light theme with no mood is the calm shop")
	}
	spec.Theme = sampleTheme("#0b0b12", "#16161f", "#f5f5f7", "#a1a1aa", "#a78bfa", "#38bdf8", "#f59e0b")
	if doc := renderDrawnMockUI(spec, "bread", "desktop", designBrand, "n", mockNow); !strings.Contains(doc, `data-flavour="clean"`) {
		t.Error("a dark theme with no mood is the clean shop")
	}
}

func TestShopAnnouncementBarIsTheShelfsEyebrowOnEveryPageAndNothingElse(t *testing.T) {
	bakery, ceramics := shopSamples()["bakery"], shopSamples()["ceramics"]
	if doc := renderDrawnMockUI(bakery, "bread", "desktop", designBrand, "n", mockNow); countOf(doc, `class="ann"`) != 1 || !strings.Contains(doc, "Order online by 18 December") {
		t.Error("the warm shelf's eyebrow is its announcement bar")
	}
	if doc := renderDrawnMockUI(bakery, "loaf", "desktop", designBrand, "n", mockNow); countOf(doc, `class="ann"`) != 1 || !strings.Contains(doc, "Order online by 18 December") {
		t.Error("Volare carries the bar on every page, with the shelf's own words")
	}
	if doc := renderDrawnMockUI(shopSamples()["outfit"], "jacket", "desktop", designBrand, "n", mockNow); strings.Contains(doc, `class="ann"`) {
		t.Error("Horizon has no bar")
	}
	cart := renderDrawnMockUI(bakery, "cart", "desktop", designBrand, "n", mockNow)
	if countOf(cart, `class="ann"`) != 1 || !strings.Contains(cart, `<div class="bd" aria-hidden="true" inert>`) {
		t.Error("the warm cart is a drawer over the dimmed shelf, so the shelf's own bar shows once behind it")
	}
	ceramics.Screens[0].Eyebrow = "Free postage over $50"
	doc := renderDrawnMockUI(ceramics, "shop", "desktop", designBrand, "n", mockNow)
	if countOf(doc, `class="ann"`) != 1 || strings.Contains(doc, `<p class="eyb">Free postage over $50</p>`) {
		t.Error("Craft's shelf also opens with the bar, and the eyebrow is not repeated above the title")
	}
	{
		outfit := shopSamples()["outfit"]
		outfit.Screens[0].Eyebrow = "Free postage over $50"
		doc := renderDrawnMockUI(outfit, "all", "desktop", designBrand, "n", mockNow)
		if strings.Contains(doc, `class="ann"`) || !strings.Contains(doc, `<p class="eyb">Free postage over $50</p>`) {
			t.Error("Horizon has no bar: the eyebrow is the small line above its title")
		}
	}
}

func TestShopPricesKeepTheirDigitsAndCentsTotalInTwoDecimals(t *testing.T) {
	bakery := shopSamples()["bakery"]
	shelf := renderDrawnMockUI(bakery, "bread", "desktop", designBrand, "n", mockNow)
	for _, want := range []string{`<span class="price num ">$9.50</span>`, `<span class="price num ">$12.00</span>`} {
		if !strings.Contains(shelf, want) {
			t.Errorf("the shelf lacks %q", want)
		}
	}
	if cart := renderDrawnMockUI(bakery, "cart", "desktop", designBrand, "n", mockNow); !strings.Contains(cart, `<b class="num">$28.50</b>`) {
		t.Error("a cart of $9.50 + $9.00 + $10.00 totals $28.50")
	}
	if cart := renderDrawnMockUI(shopSamples()["bikes"], "cart", "desktop", designBrand, "n", mockNow); !strings.Contains(cart, `<b class="num">$342</b>`) {
		t.Error("whole-dollar lines total without cents")
	}
}

func TestShopCartIsReachedFromTheHeaderNotTheNavAndStartsWithItsLines(t *testing.T) {
	bakery := shopSamples()["bakery"]
	shelf := renderDrawnMockUI(bakery, "bread", "desktop", designBrand, "n", mockNow)
	nav := shelf[strings.Index(shelf, `<nav`):strings.Index(shelf, `</nav>`)]
	if strings.Contains(nav, `data-screen="cart"`) || !strings.Contains(shelf, `<a class="cartl" href="?screen=cart`) || !strings.Contains(shelf, `<b data-cart>0</b>`) {
		t.Error("the cart is the header's own link, not a nav item, and starts empty")
	}
	cart := renderDrawnMockUI(bakery, "cart", "desktop", designBrand, "n", mockNow)
	if !strings.Contains(cart, `<a class="cartl" aria-current="page"`) || !strings.Contains(cart, `<b data-cart>3</b>`) {
		t.Error("on the cart screen the header link is the current page and counts its three lines")
	}
	if strings.Contains(cart, `class="tb"`) {
		t.Error("the shop draws its own header, not the app top bar")
	}
	clean := renderDrawnMockUI(shopSamples()["bikes"], "parts", "desktop", designBrand, "n", mockNow)
	if !strings.Contains(clean, `<span class="sr">Cart</span>`) || strings.Contains(clean, `Cart <b data-cart>`) {
		t.Error("the clean shop's cart is a bag with a count bubble and a hidden name")
	}
}

func TestShopSoldOutCannotBeAddedAndTheBadgeIsOnlyTheSpecsWord(t *testing.T) {
	doc := renderDrawnMockUI(shopSamples()["ceramics"], "shop", "desktop", designBrand, "n", mockNow)
	if countOf(mainOf(doc), `data-add`) != 7 || countOf(doc, ` disabled>`) != 1 || countOf(doc, `class="badge">Sold out</span>`) != 1 {
		t.Error("seven products can be added, the sold-out one cannot and says so on its picture")
	}
	doc = renderDrawnMockUI(shopSamples()["outfit"], "all", "desktop", designBrand, "n", mockNow)
	if countOf(doc, `class="qa" data-add`) != 7 || countOf(doc, `class="qa" disabled`) != 1 || countOf(doc, `class="btn ghost"`) != 0 {
		t.Error("Horizon's shelf adds with the round button on the picture, and the sold-out one is disabled")
	}
	doc = renderDrawnMockUI(shopSamples()["bikes"], "parts", "desktop", designBrand, "n", mockNow)
	if countOf(doc, `class="badge"`) != 1 || strings.Contains(doc, `class="meta num">New`) {
		t.Error("a New in the spec's meta is a badge on the picture and not a second price line")
	}
	doc = renderDrawnMockUI(shopSamples()["bakery"], "bread", "desktop", designBrand, "n", mockNow)
	if strings.Contains(doc, `class="badge"`) {
		t.Error("a badge with nothing behind it")
	}
}

func TestShopPriceWithAnOldPriceStrikesTheOldOneThrough(t *testing.T) {
	ceramics := shopSamples()["ceramics"]
	shelf := renderDrawnMockUI(ceramics, "shop", "desktop", designBrand, "n", mockNow)
	if !strings.Contains(shelf, `<s class="was num">$72</s><span class="price num ">$58</span>`) {
		t.Error("the platter's card shows $72 struck through before $58")
	}
	pdp := renderDrawnMockUI(ceramics, "mug", "desktop", designBrand, "n", mockNow)
	if !strings.Contains(pdp, `<s class="was num">$34</s><span class="price num big">$28</span>`) || !strings.Contains(pdp, `<span class="badge on">Sale</span>`) {
		t.Error("a product with an old price is on sale: old price struck, new price, a Sale badge")
	}
}

func TestShopFactsBecomePillsAndRowsAndTheOtherPagesKeepTheirOwnGallery(t *testing.T) {
	bakery := renderDrawnMockUI(shopSamples()["bakery"], "loaf", "desktop", designBrand, "n", mockNow)
	for _, want := range []string{`<legend class="lbl">Size</legend>`, `<label class="pill"><input type="radio" name="o0" checked><span>Whole</span></label>`, `<label class="pill"><input type="radio" name="o0"><span>Sliced</span></label>`, `<legend class="lbl">Weight</legend>`} {
		if !strings.Contains(bakery, want) {
			t.Errorf("the loaf page lacks %q", want)
		}
	}
	if strings.Contains(bakery, `<legend class="lbl">Keeps</legend>`) || countOf(bakery, `class="strip"`) != 1 || countOf(bakery, `<li><svg class="gl"`) != 3 {
		t.Error("a sentence is not a choice: Keeps, Collect and Delivery are the strip under the box")
	}
	if countOf(bakery, `class="plate pa gt`) != 1 {
		t.Error("Volare's box holds one picture and its dots")
	}
	clean := renderDrawnMockUI(shopSamples()["outfit"], "jacket", "desktop", designBrand, "n", mockNow)
	if countOf(clean, `class="plate pa gt`) != 6 || countOf(clean, `<label class="pill">`) != 7 || countOf(clean, `<details class="acc"`) != 2 {
		t.Error("Horizon's page is a six-picture mosaic, size pills XS to XXL plus the fill, and the care and shipping facts as rows")
	}
	calm := renderDrawnMockUI(shopSamples()["ceramics"], "mug", "desktop", designBrand, "n", mockNow)
	if countOf(calm, `class="plate pa gt`) != 5 || !strings.Contains(calm, `class="btn lg ghost" data-add>Add to cart</button><button type="button" class="btn lg now">Buy it now</button>`) {
		t.Error("the calm page is a picture over four thumbnails, Add as an outline and Buy it now filled")
	}
	if got := primaryButtons(calm); got != 1 {
		t.Errorf("the calm page has %d primary buttons", got)
	}
}

func TestShopCartsFollowTheirStores(t *testing.T) {
	calm := renderDrawnMockUI(shopSamples()["ceramics"], "basket", "desktop", designBrand, "n", mockNow)
	for _, want := range []string{`>Continue shopping</a>`, `class="th" aria-hidden="true"><span>Product</span><span>Quantity</span><span>Total</span>`, `>Subtotal</span><b class="num">$94</b>`} {
		if !strings.Contains(calm, want) {
			t.Errorf("the calm cart lacks %q", want)
		}
	}
	if strings.Contains(calm, `class="rel"`) || strings.Contains(calm, `class="disc"`) {
		t.Error("Craft's cart is its lines and the subtotal: no suggestions, no discount row")
	}
	clean := renderDrawnMockUI(shopSamples()["outfit"], "cart", "desktop", designBrand, "n", mockNow)
	for _, want := range []string{`class="chip"`, `class="disc"`, `>Estimated total<`, `class="rel"`, `class="rm" role="img" aria-label="Remove"`} {
		if !strings.Contains(clean, want) {
			t.Errorf("Horizon's cart lacks %q", want)
		}
	}
	if countOf(clean, `<li class="rc">`) != 4 {
		t.Error("Horizon's cart suggests four products")
	}
	for _, doc := range []string{calm, clean} {
		if primaryButtons(doc) != 1 {
			t.Errorf("a cart has %d primary buttons", primaryButtons(doc))
		}
	}
}

func TestShopWarmCartIsTheDrawerOverTheDimmedShelf(t *testing.T) {
	cart := renderDrawnMockUI(shopSamples()["bakery"], "cart", "desktop", designBrand, "n", mockNow)
	for _, want := range []string{`<aside class="dw" data-layout="cart" aria-label="Cart">`, `<p class="dnote">Free delivery on orders over $60.</p>`, `class="scrim"`, `>Subtotal:<`, `>Close</a>`} {
		if !strings.Contains(cart, want) {
			t.Errorf("the cart lacks %q", want)
		}
	}
	if strings.Contains(cart[strings.Index(cart, `class="bd"`):strings.Index(cart, `class="scrim"`)], ` data-k=`) {
		t.Error("the shelf behind the drawer carries comment markers")
	}
	spec := shopSamples()["bakery"]
	spec.Screens = spec.Screens[2:]
	if alone := renderDrawnMockUI(spec, "cart", "desktop", designBrand, "n", mockNow); !strings.Contains(alone, `class="dw solo"`) || strings.Contains(alone, `class="scrim"`) {
		t.Error("a shop with no shelf draws the cart as a plain column")
	}
}

func TestEveryShopPictureIsDrawnInTheProjectsColoursOnly(t *testing.T) {
	hex := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b`)
	ramp := regexp.MustCompile(`style="--m0:[^"]*"`)
	backdrop := regexp.MustCompile(`style="--bd:#[0-9a-f]{6}"`)
	spec := shopKinds()
	spec.Theme = sampleTheme("#112233", "#223344", "#eeeeee", "#aaaaaa", "#445566", "#665544", "#774433")
	doc := renderDrawnMockUI(spec, "all", "desktop", designBrand, "n", mockNow)
	art := doc[strings.Index(doc, `<main`):strings.Index(doc, `</main>`)]
	if n := countOf(art, `<svg class="art"`); n != len(spec.Screens[0].Items) {
		t.Errorf("%d drawings for %d products", n, len(spec.Screens[0].Items))
	}
	if n := len(ramp.FindAllString(art, -1)); n != len(spec.Screens[0].Items) {
		t.Errorf("%d colour ramps for %d drawings", n, len(spec.Screens[0].Items))
	}
	for _, m := range hex.FindAllString(backdrop.ReplaceAllString(ramp.ReplaceAllString(art, ""), ""), -1) {
		if m != "#fff" {
			t.Errorf("a drawing holds the colour %s outside its ramp of the project's colours", m)
		}
	}
	if strings.Contains(art, "http") || strings.Contains(art, "<image") {
		t.Error("a picture reaches outside the page")
	}
}

func TestShopRulesHoldThreeToOneOnEveryGround(t *testing.T) {
	rule := regexp.MustCompile(`--rule:(#[0-9a-f]{6})`)
	for name, spec := range shopSamples() {
		for _, design := range allDesigns {
			doc := renderDrawnMockUI(spec, spec.Screens[0].ID, "desktop", design, "n", mockNow)
			bg, m := rootColours(doc)["bg"], rule.FindStringSubmatch(doc)
			if m == nil {
				t.Fatalf("%s/%s: the shop names no rule colour", name, design)
			}
			if got := rolecontext.Contrast(m[1], bg); got < 3 {
				t.Errorf("%s/%s: the box and button lines are %.2f:1 on the page, WCAG 1.4.11 needs 3", name, design, got)
			}
		}
	}
}

func TestShopScreensOtherThanShelfProductCartKeepTheShopFrame(t *testing.T) {
	spec := shopSamples()["bakery"]
	spec.Screens = append(spec.Screens, rolecontext.MockScreen{ID: "contact", Name: "Contact", Layout: "form", Headline: "Say hello", Cta: "Send",
		Items: []rolecontext.MockItem{{Title: "Name"}, {Title: "Message", Text: "What can we bake for you?"}}})
	doc := renderDrawnMockUI(spec, "contact", "desktop", designBrand, "n", mockNow)
	if !strings.Contains(doc, `data-flavour="warm"`) || !strings.Contains(doc, `class="form"`) || strings.Contains(doc, `class="tb"`) {
		t.Error("a contact form inside the shop keeps the shop's header")
	}
}

func TestShopProductPageKeepsFactsAfterTheAddRow(t *testing.T) {
	doc := renderDrawnMockUI(shopSamples()["bikes"], "bar", "desktop", designBrand, "n", mockNow)
	add, facts := strings.Index(doc, `class="buyrow"`), strings.Index(doc, `class="accs"`)
	if add < 0 || facts < add || countOf(mainOf(doc), `class="btn lg" data-add`) != 1 || countOf(mainOf(doc), `<h1>`) != 1 {
		t.Error("the product page is title, price, one Add row, then the fact rows")
	}
}

// shopWorstCase is the page a real catalogue produces: unbreakable names, a missing price, seven items, a very long brand.
func shopWorstCase() rolecontext.MockUISpec {
	return rolecontext.MockUISpec{
		Template: rolecontext.TemplateEcommerce, Mood: "playful", Font: "display", Brand: "The Extraordinarily Long-Named Pottery and Preserves Company of Wellington",
		Theme: sampleTheme("#fff7ed", "#ffffff", "#431407", "#7c2d12", "#c2410c", "#9a3412", "#ca8a04"),
		Screens: []rolecontext.MockScreen{
			{ID: "all-products-and-seasonal-gift-boxes", Layout: "list", Name: "All products and seasonal gift boxes", Eyebrow: "Orders placed before the twentieth of December arrive before Christmas anywhere in New Zealand and Australia", Headline: "Handmade preserves, pickles and pottery for the whole family table", Tagline: "Small batches, big flavours, and packaging that is entirely compostable or returnable for a refund on your next order.", Cta: "Open your shopping basket",
				Items: []rolecontext.MockItem{
					{Title: "Supercalifragilisticexpialidocious-handmade-ceramic-teapot-set-of-four", Text: "Includes lid, strainer and four matching cups with a hand-painted fern", Meta: "$1,249.00 per set"},
					{Title: "Jam"},
					{Title: "Seasonal fruit preserve", Text: "A very long description that keeps going well past two lines so the row has to give it room without pushing the neighbours around", Meta: "$8"},
					{Title: "Pickled beetroot", Meta: "From $7.50"},
					{Title: "Chilli oil", Meta: "Sold out"},
					{Title: "Gift box for two", Meta: "Limited"},
					{Title: "Honey", Meta: "$16"},
				}},
			{ID: "product-detail-page", Layout: "detail", Name: "Product", Eyebrow: "Gift boxes", Headline: "Supercalifragilisticexpialidocious-handmade-ceramic-teapot-set-of-four", Tagline: "Hand thrown in Wellington from a local red clay and finished with a food-safe glaze that is fired twice for strength.", Cta: "Add this set to your shopping basket",
				Items: []rolecontext.MockItem{
					{Title: "Price", Meta: "$1,249.00"}, {Title: "Contents", Text: "One teapot with lid, one strainer, four cups, one tray and a card"}, {Title: "Dimensions of the largest piece", Text: "24 cm wide, 18 cm tall"}, {Title: "Origin", Text: "Wellington"},
				}},
			{ID: "stockists", Layout: "list", Name: "Stockists", Headline: "Where to find us", Items: []rolecontext.MockItem{{Title: "Wellington market", Meta: "$0"}}},
			{ID: "journal", Layout: "list", Name: "Journal", Headline: "Journal", Items: []rolecontext.MockItem{{Title: "Making quince paste", Meta: "$0"}}},
			{ID: "delivery", Layout: "list", Name: "Delivery and returns", Headline: "Delivery", Items: []rolecontext.MockItem{{Title: "Rural delivery", Meta: "$12"}}},
			{ID: "your-shopping-basket", Name: "Your shopping basket", Headline: "Your shopping basket for this order", Cta: "Continue to secure checkout",
				Items: []rolecontext.MockItem{
					{Title: "Supercalifragilisticexpialidocious-handmade-ceramic-teapot-set-of-four", Text: "Includes lid, strainer and four matching cups", Meta: "$1,249.00"}, {Title: "Honey", Text: "Raw clover, 500 g jar", Meta: "$16.00"},
				}},
		},
	}
}
