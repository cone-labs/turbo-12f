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
					}},
				{ID: "loaf", Layout: "detail", Name: "Grain sourdough", Eyebrow: "Sourdough", Headline: "Grain sourdough", Tagline: "Our signature loaf. Rye and wholemeal flours, lightly sweetened with molasses and packed with flaxseed, pumpkin, sesame and sunflower seeds. A dense, nutty crumb with plenty of texture.", Cta: "Add to cart",
					Items: []rolecontext.MockItem{
						{Title: "Price", Meta: "$9.50"}, {Title: "Weight", Text: "800 g"}, {Title: "Keeps", Text: "5 days in a paper bag"}, {Title: "Collect", Text: "From 7:30, Tuesday to Saturday"},
					}},
				{ID: "cart", Name: "Cart", Headline: "Cart", Cta: "Checkout",
					Items: []rolecontext.MockItem{
						{Title: "Grain sourdough", Text: "Whole loaf", Meta: "$9.50"}, {Title: "San Francisco sourdough", Text: "Sliced", Meta: "$9.00"}, {Title: "Fig and walnut sourdough", Text: "Whole loaf", Meta: "$10.00"},
					}},
			},
		},
		"ceramics": {
			Template: rolecontext.TemplateEcommerce, Mood: "calm", Font: "sans", Brand: "Kiln & Co.",
			Theme: sampleTheme("#f3efe9", "#ffffff", "#232323", "#5d5b57", "#3f5147", "#8c6b4f", "#a65d3f"),
			Screens: []rolecontext.MockScreen{
				{ID: "shop", Layout: "list", Name: "Shop", Headline: "Everyday ceramics", Tagline: "Thrown and glazed by hand in a small studio in Leeds.", Cta: "View all",
					Items: []rolecontext.MockItem{
						{Title: "Stoneware mug", Text: "Speckled oat glaze, 300 ml", Meta: "$28"},
						{Title: "Low serving bowl", Text: "Fits four, dishwasher safe", Meta: "$64"},
						{Title: "Bud vase", Text: "Hand pinched, matt white", Meta: "$38"},
						{Title: "Dinner plate", Text: "27 cm, set of two", Meta: "$72"},
						{Title: "Milk jug", Text: "Pours clean, 400 ml", Meta: "$34"},
						{Title: "Oil bottle", Text: "Cork stopper included", Meta: "Sold out"},
					}},
				{ID: "mug", Layout: "detail", Name: "Stoneware mug", Eyebrow: "Mugs", Headline: "Stoneware mug", Tagline: "A generous 300 ml mug with a thumb rest, glazed in a speckled oat white that shows the clay through.", Cta: "Add to cart",
					Items: []rolecontext.MockItem{
						{Title: "Price", Meta: "$28"}, {Title: "Size", Text: "300 ml"}, {Title: "Care", Text: "Dishwasher and microwave safe"}, {Title: "Ships", Text: "Within 3 working days"},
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
					}},
				{ID: "bar", Layout: "detail", Name: "Handlebar", Eyebrow: "Cockpit", Headline: "Carbon handlebar", Tagline: "Compact drop, 420 mm wide, 31.8 mm clamp. Laid up in Taiwan, tested to 3x the ISO load.", Cta: "Add to cart",
					Items: []rolecontext.MockItem{
						{Title: "Price", Meta: "$189"}, {Title: "Weight", Text: "218 g"}, {Title: "Reach", Text: "70 mm"}, {Title: "Warranty", Text: "5 years"},
					}},
				{ID: "cart", Name: "Cart", Headline: "Cart", Cta: "Check out",
					Items: []rolecontext.MockItem{
						{Title: "Carbon handlebar", Text: "420 mm", Meta: "$189"}, {Title: "Tubeless tyre 700x32", Text: "Pair", Meta: "$124"}, {Title: "Chain wax kit", Meta: "$29"},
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
	for name, spec := range specs {
		for _, s := range spec.Screens {
			for _, design := range []string{designCircuit, designPaddock, designBrand} {
				for _, device := range []string{"desktop", "tablet", "mobile"} {
					doc := renderMockUI(spec, s.ID, device, design, "n", mockNow)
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
		if doc := renderMockUI(spec, "bread", "desktop", designBrand, "n", mockNow); !strings.Contains(doc, `data-flavour="`+want+`"`) {
			t.Errorf("mood %s is not drawn as the %s shop", mood, want)
		}
	}
	spec := shopSamples()["bakery"]
	spec.Mood = ""
	if doc := renderMockUI(spec, "bread", "desktop", designBrand, "n", mockNow); !strings.Contains(doc, `data-flavour="calm"`) {
		t.Error("a light theme with no mood is the calm shop")
	}
	spec.Theme = sampleTheme("#0b0b12", "#16161f", "#f5f5f7", "#a1a1aa", "#a78bfa", "#38bdf8", "#f59e0b")
	if doc := renderMockUI(spec, "bread", "desktop", designBrand, "n", mockNow); !strings.Contains(doc, `data-flavour="clean"`) {
		t.Error("a dark theme with no mood is the clean shop")
	}
}

func TestShopAnnouncementBarIsTheWarmShelfsEyebrowAndNothingElse(t *testing.T) {
	bakery, ceramics := shopSamples()["bakery"], shopSamples()["ceramics"]
	if doc := renderMockUI(bakery, "bread", "desktop", designBrand, "n", mockNow); countOf(doc, `class="ann"`) != 1 || !strings.Contains(doc, "Order online by 18 December") {
		t.Error("the warm shelf's eyebrow is its announcement bar")
	}
	for _, id := range []string{"loaf", "cart"} {
		if doc := renderMockUI(bakery, id, "desktop", designBrand, "n", mockNow); strings.Contains(doc, `class="ann"`) {
			t.Errorf("the %s screen draws a promo bar", id)
		}
	}
	ceramics.Screens[0].Eyebrow = "Free postage over $50"
	doc := renderMockUI(ceramics, "shop", "desktop", designBrand, "n", mockNow)
	if strings.Contains(doc, `class="ann"`) || !strings.Contains(doc, `<p class="eyb">Free postage over $50</p>`) {
		t.Error("the calm shelf has no bar: the eyebrow is the small line above its title")
	}
}

func TestShopPricesKeepTheirDigitsAndCentsTotalInTwoDecimals(t *testing.T) {
	bakery := shopSamples()["bakery"]
	shelf := renderMockUI(bakery, "bread", "desktop", designBrand, "n", mockNow)
	for _, want := range []string{`<span class="price num ">$9.50</span>`, `<span class="price num ">$12.00</span>`} {
		if !strings.Contains(shelf, want) {
			t.Errorf("the shelf lacks %q", want)
		}
	}
	if cart := renderMockUI(bakery, "cart", "desktop", designBrand, "n", mockNow); !strings.Contains(cart, `<b class="num">$28.50</b>`) {
		t.Error("a cart of $9.50 + $9.00 + $10.00 totals $28.50")
	}
	if cart := renderMockUI(shopSamples()["bikes"], "cart", "desktop", designBrand, "n", mockNow); !strings.Contains(cart, `<b class="num">$342</b>`) {
		t.Error("whole-dollar lines total without cents")
	}
}

func TestShopCartIsReachedFromTheHeaderNotTheNavAndStartsWithItsLines(t *testing.T) {
	bakery := shopSamples()["bakery"]
	shelf := renderMockUI(bakery, "bread", "desktop", designBrand, "n", mockNow)
	nav := shelf[strings.Index(shelf, `<nav`):strings.Index(shelf, `</nav>`)]
	if strings.Contains(nav, `data-screen="cart"`) || !strings.Contains(shelf, `<a class="cartl" href="?screen=cart`) || !strings.Contains(shelf, `<b data-cart>0</b>`) {
		t.Error("the cart is the header's own link, not a nav item, and starts empty")
	}
	cart := renderMockUI(bakery, "cart", "desktop", designBrand, "n", mockNow)
	if !strings.Contains(cart, `<a class="cartl" aria-current="page"`) || !strings.Contains(cart, `<b data-cart>3</b>`) {
		t.Error("on the cart screen the header link is the current page and counts its three lines")
	}
	if strings.Contains(cart, `class="tb"`) {
		t.Error("the shop draws its own header, not the app top bar")
	}
	clean := renderMockUI(shopSamples()["bikes"], "parts", "desktop", designBrand, "n", mockNow)
	if !strings.Contains(clean, `<span class="sr">Cart</span>`) || strings.Contains(clean, `Cart <b data-cart>`) {
		t.Error("the clean shop's cart is a bag with a count bubble and a hidden name")
	}
}

func TestShopSoldOutCannotBeAddedAndTheBadgeIsOnlyTheSpecsWord(t *testing.T) {
	doc := renderMockUI(shopSamples()["ceramics"], "shop", "desktop", designBrand, "n", mockNow)
	if countOf(mainOf(doc), `data-add`) != 5 || countOf(doc, ` disabled>`) != 1 || countOf(doc, `class="badge">Sold out</span>`) != 1 {
		t.Error("five products can be added, the sold-out one cannot and says so on its picture")
	}
	doc = renderMockUI(shopSamples()["bikes"], "parts", "desktop", designBrand, "n", mockNow)
	if countOf(doc, `class="badge"`) != 1 || strings.Contains(doc, `class="meta num">New`) {
		t.Error("a New in the spec's meta is a badge on the picture and not a second price line")
	}
	doc = renderMockUI(shopSamples()["bakery"], "bread", "desktop", designBrand, "n", mockNow)
	if strings.Contains(doc, `class="badge"`) {
		t.Error("a badge with nothing behind it")
	}
}

func TestShopRulesHoldThreeToOneOnEveryGround(t *testing.T) {
	rule := regexp.MustCompile(`--rule:(#[0-9a-f]{6})`)
	for name, spec := range shopSamples() {
		for _, design := range allDesigns {
			doc := renderMockUI(spec, spec.Screens[0].ID, "desktop", design, "n", mockNow)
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
	doc := renderMockUI(spec, "contact", "desktop", designBrand, "n", mockNow)
	if !strings.Contains(doc, `data-flavour="warm"`) || !strings.Contains(doc, `class="form"`) || strings.Contains(doc, `class="tb"`) {
		t.Error("a contact form inside the shop keeps the shop's header")
	}
}

func TestShopProductPageKeepsFactsAfterTheAddRow(t *testing.T) {
	doc := renderMockUI(shopSamples()["bikes"], "bar", "desktop", designBrand, "n", mockNow)
	add, facts := strings.Index(doc, `class="buyrow"`), strings.Index(doc, `class="rows facts"`)
	if add < 0 || facts < add || countOf(mainOf(doc), `data-add`) != 1 || countOf(mainOf(doc), `<h1>`) != 1 {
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
