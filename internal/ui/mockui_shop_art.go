package ui

import (
	"fmt"
	"strings"
)

// Product art is the shop's photograph: one product drawn as a lit solid on a transparent ground, in the project's own
// colours. The kind comes from the product's name (a loaf, a jar, a mug, a plant, a jacket), the colour ramp from the
// project's primary, secondary or accent, so a bakery page is breads and a ceramics page is clay without the spec
// naming a picture. Every drawing is a 100 x 100 square; the plate around it sets the shape and the backdrop.

// artKinds is the order in which a name is matched: the first kind with a word in the name draws it.
var artKinds = []struct {
	kind  string
	words []string
}{
	{"bag", []string{"sliced", "wrapped", "bagged"}},
	{"muffin", []string{"muffin", "bun", "roll", "bagel", "scone", "cookie", "croissant", "donut"}},
	{"baguette", []string{"baguette", "ficelle", "stick"}},
	{"tin", []string{"tin loaf", "tin", "sandwich loaf", "toast"}},
	{"batard", []string{"batard", "rye", "grain", "seeded", "multigrain", "levain", "ciabatta", "focaccia", "jalape", "cheddar", "turmeric", "cumin"}},
	{"boule", []string{"sourdough", "loaf", "bread", "boule", "cob", "bake", "tart", "pie", "galette", "cake"}},
	{"mug", []string{"mug", "cup", "tumbler", "espresso"}},
	{"bowl", []string{"bowl", "dish", "basin"}},
	{"plates", []string{"plate", "platter", "saucer", "tableware", "dinner"}},
	{"jug", []string{"jug", "pitcher", "carafe", "teapot", "kettle"}},
	{"vase", []string{"vase", "bud", "planter"}},
	{"jar", []string{"jar", "jam", "honey", "preserve", "pickle", "chutney", "marmalade", "spread", "relish", "candle", "balm"}},
	{"bottle", []string{"bottle", "oil", "vinegar", "sauce", "syrup", "wine", "cider", "kombucha", "tonic", "serum", "cleaner", "wax"}},
	{"spiky", []string{"snake", "aloe", "cactus", "succulent", "yucca", "agave"}},
	{"plant", []string{"plant", "monstera", "pothos", "rubber", "fiddle", "fern", "ivy", "palm", "leaf", "philodendron", "orchid", "herb", "basil"}},
	{"box", []string{"box", "gift", "kit", "set", "bundle", "hamper", "pack", "crate"}},
	{"pants", []string{"pants", "trouser", "jeans", "chino", "shorts", "skirt"}},
	{"sweat", []string{"sweatshirt", "crew", "long-sleeve", "long sleeve", "ls tee", "knit", "pullover", "shirt-jac"}},
	{"jacket", []string{"jacket", "coat", "blouson", "hoodie", "hooded", "parka", "fleece", "puffer", "anorak", "sweater", "jumper", "cardigan"}},
	{"tee", []string{"tee", "shirt", "top", "polo", "tank", "overshirt"}},
	{"tyre", []string{"tyre", "tire", "wheel", "rim", "hoop"}},
	{"ring", []string{"bracket", "chainring", "gear", "cassette", "ring", "pedal"}},
	{"bar", []string{"handlebar", "bar", "stem", "seatpost", "frame"}},
	{"pouch", []string{"coffee", "tea", "beans", "granola", "flour", "snack", "pouch", "blend", "roast", "mix", "powder"}},
}

var artFallback = []string{"pouch", "box", "jar", "bottle"}

// artKindOf names the drawing for a product: the first kind whose word is in the title, else one of four plain
// packages chosen by the item's place on the shelf so neighbours differ.
func artKindOf(title string, i int) string {
	t := strings.ToLower(title)
	for _, k := range artKinds {
		for _, w := range k.words {
			if strings.Contains(t, w) {
				return k.kind
			}
		}
	}
	return artFallback[i%len(artFallback)]
}

// artRamp is the paint of one drawing: base, light, dark and highlight of one project colour, a kraft tone for paper
// and cork, paper white for labels and the ink that prints on them. Every value is a mix of validated theme colours.
func (c *mockCtx) artRamp(tone int) string {
	th := c.th
	base := [3]string{th.Secondary, th.Primary, th.Accent}[((tone%3)+3)%3]
	// A colour as bright as the page would vanish into it: pull it toward the text until it reads as an object.
	if lo := mix(base, th.Background, 1); lo == base {
		base = mix(base, th.Text, .3)
	}
	paper := mix(th.Background, "#ffffff", .65)
	green := th.Primary
	return fmt.Sprintf(`--m0:%s;--m1:%s;--m2:%s;--m3:%s;--m4:%s;--m5:%s;--m6:%s;--g0:%s;--g1:%s;--g2:%s;--g3:%s`,
		base, mix(base, "#ffffff", .3), mix(base, "#000000", .38), mix(base, "#ffffff", .72),
		mix(th.Secondary, th.Background, .55), paper, mix(th.Text, paper, .35),
		green, mix(green, "#ffffff", .3), mix(green, "#000000", .38), mix(green, "#ffffff", .72))
}

// artTone is the project colour a drawing is painted in: food and plant pots take the warm two of the project's colours,
// whose ramp the loaf or the clay is lit with, so no loaf is the project's green; everything else cycles through all three.
func artTone(kind string, i int) int {
	switch kind {
	case "boule", "batard", "tin", "baguette", "bag", "muffin", "plant", "spiky":
		return [2]int{0, 2}[((i%2)+2)%2]
	}
	return ((i % 3) + 3) % 3
}

// shopArtDefs are the three lights every drawing shares: a side-lit gradient, a dome gradient and the soft floor shadow.
const shopArtDefs = `<defs><linearGradient id="l@" x1="0" y1="0" x2="1" y2="0"><stop offset="0" style="stop-color:var(--m1)"/><stop offset=".5" style="stop-color:var(--m0)"/><stop offset="1" style="stop-color:var(--m2)"/></linearGradient>` +
	`<radialGradient id="r@" cx=".36" cy=".28" r=".85"><stop offset="0" style="stop-color:var(--m1)"/><stop offset=".5" style="stop-color:var(--m0)"/><stop offset="1" style="stop-color:var(--m2)"/></radialGradient>` +
	`<linearGradient id="g@" x1="0" y1="0" x2="1" y2="1"><stop offset="0" style="stop-color:var(--g1)"/><stop offset=".55" style="stop-color:var(--g0)"/><stop offset="1" style="stop-color:var(--g2)"/></linearGradient><linearGradient id="k@" x1="0" y1="0" x2="1" y2="0"><stop offset="0" style="stop-color:var(--m4)"/><stop offset=".55" style="stop-color:var(--m4)"/><stop offset="1" style="stop-color:var(--m2);stop-opacity:.55"/></linearGradient>` +
	`<radialGradient id="s@"><stop offset="0" style="stop-color:var(--text);stop-opacity:.34"/><stop offset="1" style="stop-color:var(--text);stop-opacity:0"/></radialGradient></defs>`

const floor = `<ellipse cx="50" cy="89" rx="@W" ry="4.5" fill="url(#s@)"/>`

// stroke is a round, unfilled line of the given colour variable.
func stroke(d, v string, w float64, op float64) string {
	return fmt.Sprintf(`<path d="%s" fill="none" stroke-linecap="round" stroke-linejoin="round" stroke-width="%g" style="stroke:var(%s);opacity:%g"/>`, d, w, v, op)
}

func speckles(v string, op float64, pts ...[2]int) string {
	var b strings.Builder
	for _, p := range pts {
		fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r=".9" style="fill:var(%s);opacity:%g"/>`, p[0], p[1], v, op)
	}
	return b.String()
}

var artBodies = map[string]string{
	"boule": strings.ReplaceAll(floor, "@W", "34") +
		`<path d="M15 62C15 40 31 28 50 28s35 12 35 34c0 16-15 25-35 25S15 78 15 62z" fill="url(#r@)"/>` +
		`<path d="M15 62c5 9 18 14 35 14s30-5 35-14c0 16-15 25-35 25S15 78 15 62z" style="fill:var(--m2);opacity:.4"/>` +
		stroke("M28 50c7-8 17-12 27-10", "--m3", 3.4, .9) + stroke("M42 42c8-4 17-2 25 4", "--m3", 3.4, .85) + stroke("M32 58c10 5 26 5 37-1", "--m2", 1.6, .35) +
		`<ellipse cx="37" cy="40" rx="11" ry="4.5" transform="rotate(-24 37 40)" style="fill:var(--m3);opacity:.22"/>` +
		speckles("--m3", .6, [2]int{26, 60}, [2]int{62, 36}, [2]int{70, 56}, [2]int{48, 70}, [2]int{58, 66}, [2]int{34, 72}),
	"batard": strings.ReplaceAll(floor, "@W", "38") +
		`<g transform="rotate(-14 50 58)"><path d="M10 58c0-14 18-22 40-22s40 8 40 22c0 14-18 22-40 22S10 72 10 58z" fill="url(#r@)"/>` +
		`<path d="M10 58c4 8 20 14 40 14s36-6 40-14c0 14-18 22-40 22S10 72 10 58z" style="fill:var(--m2);opacity:.4"/>` +
		stroke("M24 50l10 14", "--m3", 3.6, .9) + stroke("M40 46l10 16", "--m3", 3.6, .9) + stroke("M56 46l10 15", "--m3", 3.6, .9) + stroke("M72 49l8 11", "--m3", 3, .85) +
		`<ellipse cx="34" cy="44" rx="14" ry="4" style="fill:var(--m3);opacity:.2"/>` +
		speckles("--m3", .55, [2]int{22, 62}, [2]int{46, 70}, [2]int{64, 68}, [2]int{80, 62}, [2]int{30, 56}) + `</g>`,
	"tin": strings.ReplaceAll(floor, "@W", "32") +
		`<path d="M24 52h52l-3 34H27z" style="fill:var(--m2);opacity:.5"/>` +
		`<path d="M22 54V44c0-12 12-18 28-18s28 6 28 18v10z" fill="url(#r@)"/>` +
		`<rect x="24" y="52" width="52" height="34" rx="3" fill="url(#l@)" style="opacity:.95"/>` +
		`<path d="M22 54V44c0-12 12-18 28-18s28 6 28 18v10c0 2-1 3-3 3H25c-2 0-3-1-3-3z" fill="url(#r@)"/>` +
		stroke("M34 40c6-6 24-6 32 0", "--m3", 3, .8) + stroke("M50 30v22", "--m2", 1.6, .35) + stroke("M30 66h40", "--m3", 1, .3) +
		`<rect x="22" y="52" width="56" height="3" rx="1.5" style="fill:var(--m2);opacity:.45"/>` + speckles("--m3", .6, [2]int{34, 36}, [2]int{62, 34}, [2]int{44, 46}, [2]int{58, 44}, [2]int{70, 40}),
	"baguette": strings.ReplaceAll(floor, "@W", "40") +
		`<g transform="rotate(-32 50 52)">` +
		`<path d="M8 53c0-8 6-12 14-12h56c8 0 14 4 14 12s-6 12-14 12H22c-8 0-14-4-14-12z" fill="url(#r@)"/>` +
		`<path d="M10 56c3 6 9 9 16 9h52c7 0 13-3 16-9-1 8-6 12-14 12H22c-8 0-13-4-12-12z" style="fill:var(--m2);opacity:.4"/>` +
		stroke("M22 46l9 12", "--m3", 3, .9) + stroke("M38 45l9 12", "--m3", 3, .9) + stroke("M54 45l9 12", "--m3", 3, .9) + stroke("M70 46l8 11", "--m3", 3, .9) + `</g>`,
	"bag": strings.ReplaceAll(floor, "@W", "26") +
		`<path d="M27 16h46l4 70H23z" fill="url(#k@)"/>` +
		`<path d="M27 16h46l1 8H26z" style="fill:var(--m2);opacity:.25"/>` + stroke("M26 24h48", "--m2", 1, .3) +
		`<path d="M73 16l4 70h-3l-4-70z" style="fill:var(--m2);opacity:.22"/>` +
		`<rect x="38" y="46" width="22" height="36" rx="3" style="fill:var(--m2);opacity:.55"/>` +
		`<ellipse cx="49" cy="66" rx="8" ry="15" fill="url(#r@)"/>` + stroke("M45 58c2 4 2 10 0 14", "--m3", 1.6, .6) + stroke("M51 56c2 5 2 12 0 18", "--m3", 1.6, .55) +
		`<rect x="38" y="46" width="22" height="36" rx="3" style="fill:var(--m5);opacity:.18"/>` +
		`<rect x="31" y="28" width="30" height="15" rx="1.5" style="fill:var(--m5)"/>` +
		`<rect x="36" y="32" width="14" height="2.4" rx="1.2" style="fill:var(--m6)"/><rect x="36" y="37" width="20" height="1.6" rx=".8" style="fill:var(--m6);opacity:.55"/>`,
	"muffin": strings.ReplaceAll(floor, "@W", "38") +
		`<circle cx="34" cy="68" r="17" fill="url(#r@)"/><circle cx="66" cy="68" r="17" fill="url(#r@)"/><circle cx="50" cy="42" r="17" fill="url(#r@)"/>` +
		`<circle cx="34" cy="68" r="12" style="fill:var(--m1);opacity:.45"/><circle cx="66" cy="68" r="12" style="fill:var(--m1);opacity:.45"/><circle cx="50" cy="42" r="12" style="fill:var(--m1);opacity:.45"/>` +
		`<circle cx="34" cy="68" r="17" fill="none" style="stroke:var(--m2);opacity:.35"/><circle cx="66" cy="68" r="17" fill="none" style="stroke:var(--m2);opacity:.35"/><circle cx="50" cy="42" r="17" fill="none" style="stroke:var(--m2);opacity:.35"/>` +
		speckles("--m3", .7, [2]int{30, 64}, [2]int{38, 72}, [2]int{62, 64}, [2]int{70, 72}, [2]int{46, 38}, [2]int{54, 46}),
	"jar": strings.ReplaceAll(floor, "@W", "27") +
		`<rect x="31" y="22" width="38" height="64" rx="9" style="fill:var(--m5);opacity:.5"/>` +
		`<rect x="33" y="40" width="34" height="44" rx="7" fill="url(#l@)"/>` +
		`<path d="M33 46c6 3 12 3 17 0s11-3 17 0" style="fill:none;stroke:var(--m1);stroke-width:2;opacity:.6"/>` +
		`<rect x="31" y="22" width="38" height="64" rx="9" fill="none" style="stroke:var(--text);stroke-opacity:.22"/>` +
		`<rect x="34" y="12" width="32" height="12" rx="3" fill="url(#l@)" style="filter:none"/><rect x="34" y="12" width="32" height="4" rx="2" style="fill:var(--m3);opacity:.45"/>` +
		`<rect x="35" y="50" width="30" height="24" rx="2" style="fill:var(--m5)"/><rect x="39" y="55" width="14" height="2.6" rx="1.3" style="fill:var(--m6)"/><rect x="39" y="61" width="21" height="1.6" rx=".8" style="fill:var(--m6);opacity:.55"/><rect x="39" y="66" width="17" height="1.6" rx=".8" style="fill:var(--m6);opacity:.55"/>` +
		`<rect x="35" y="26" width="3.4" height="52" rx="1.7" style="fill:#fff;opacity:.5"/>`,
	"bottle": strings.ReplaceAll(floor, "@W", "22") +
		`<path d="M43 10h14v8h-14z" style="fill:var(--m4)"/><path d="M43 10h14v3H43z" style="fill:var(--m3);opacity:.5"/>` +
		`<path d="M44 18h12v10c0 6 12 12 12 24v28c0 5-4 8-8 8H40c-4 0-8-3-8-8V52c0-12 12-18 12-24z" fill="url(#l@)"/>` +
		`<rect x="34" y="52" width="32" height="26" rx="2" style="fill:var(--m5)"/><rect x="38" y="57" width="14" height="2.6" rx="1.3" style="fill:var(--m6)"/><rect x="38" y="63" width="22" height="1.6" rx=".8" style="fill:var(--m6);opacity:.55"/><rect x="38" y="68" width="18" height="1.6" rx=".8" style="fill:var(--m6);opacity:.55"/>` +
		`<path d="M46 22v8c0 6-9 10-11 20" fill="none" stroke-linecap="round" stroke-width="2.6" style="stroke:#fff;opacity:.45"/>`,
	"pouch": strings.ReplaceAll(floor, "@W", "27") +
		`<path d="M26 14h48l3 14-1 56c0 2-2 3-4 3H28c-2 0-4-1-4-3l-1-56z" fill="url(#l@)"/>` +
		`<rect x="24" y="14" width="52" height="8" rx="2" style="fill:var(--m2);opacity:.45"/>` + stroke("M26 18h48", "--m3", 1, .5) +
		`<rect x="31" y="34" width="38" height="34" rx="2" style="fill:var(--m5)"/><circle cx="50" cy="45" r="5" fill="none" style="stroke:var(--m6)"/>` +
		`<rect x="38" y="54" width="24" height="2.6" rx="1.3" style="fill:var(--m6)"/><rect x="41" y="60" width="18" height="1.6" rx=".8" style="fill:var(--m6);opacity:.55"/>` +
		`<circle cx="50" cy="76" r="3" style="fill:var(--m2);opacity:.6"/><rect x="29" y="30" width="3.4" height="50" rx="1.7" style="fill:#fff;opacity:.3"/>`,
	"mug": strings.ReplaceAll(floor, "@W", "28") +
		`<path d="M70 40c16-2 18 22 0 24" fill="none" stroke-linecap="round" stroke-width="6.5" style="stroke:var(--m2)"/>` +
		`<path d="M70 40c16-2 18 22 0 24" fill="none" stroke-linecap="round" stroke-width="3" style="stroke:var(--m0)"/>` +
		`<path d="M24 28h48l-3 48c-.3 6-4 9-9 9H36c-5 0-8.700-3-9-9z" fill="url(#l@)"/>` +
		`<ellipse cx="48" cy="28" rx="24" ry="6.500" style="fill:var(--m1)"/><ellipse cx="48" cy="28.500" rx="20" ry="4.600" style="fill:var(--m2);opacity:.75"/>` +
		`<rect x="31" y="34" width="4" height="40" rx="2" style="fill:#fff;opacity:.4"/>` + speckles("--m2", .5, [2]int{44, 44}, [2]int{56, 52}, [2]int{40, 62}, [2]int{60, 66}, [2]int{50, 74}, [2]int{62, 42}),
	"bowl": strings.ReplaceAll(floor, "@W", "34") +
		`<path d="M16 42h68c0 26-14 40-34 40S16 68 16 42z" fill="url(#l@)"/>` +
		`<ellipse cx="50" cy="42" rx="34" ry="8" style="fill:var(--m1)"/><ellipse cx="50" cy="43" rx="30" ry="6" style="fill:var(--m2);opacity:.65"/>` +
		`<rect x="38" y="80" width="24" height="5" rx="2" style="fill:var(--m2);opacity:.7"/>` +
		`<path d="M24 52c3 10 9 18 18 22" fill="none" stroke-linecap="round" stroke-width="3" style="stroke:#fff;opacity:.4"/>` + speckles("--m2", .5, [2]int{40, 60}, [2]int{58, 66}, [2]int{68, 54}, [2]int{50, 74}),
	"plates": strings.ReplaceAll(floor, "@W", "38") +
		`<ellipse cx="50" cy="74" rx="38" ry="12" fill="url(#l@)"/><ellipse cx="50" cy="72" rx="38" ry="12" style="fill:var(--m1)"/><ellipse cx="50" cy="73" rx="29" ry="8" style="fill:var(--m0);opacity:.7"/>` +
		`<ellipse cx="50" cy="56" rx="34" ry="11" fill="url(#l@)"/><ellipse cx="50" cy="54" rx="34" ry="11" style="fill:var(--m1)"/><ellipse cx="50" cy="55" rx="26" ry="7.500" style="fill:var(--m0);opacity:.7"/>` +
		`<ellipse cx="50" cy="40" rx="30" ry="10" fill="url(#l@)"/><ellipse cx="50" cy="38" rx="30" ry="10" style="fill:var(--m1)"/><ellipse cx="50" cy="39" rx="22" ry="6.500" style="fill:var(--m0);opacity:.7"/>`,
	"jug": strings.ReplaceAll(floor, "@W", "28") +
		`<path d="M68 38c18-2 16 28-2 28" fill="none" stroke-linecap="round" stroke-width="6" style="stroke:var(--m2)"/><path d="M68 38c18-2 16 28-2 28" fill="none" stroke-linecap="round" stroke-width="2.800" style="stroke:var(--m0)"/>` +
		`<path d="M24 20l8 3h30c4 6 6 14 6 24v28c0 6-4 10-10 10H34c-6 0-10-4-10-10V47c0-10 2-18 0-27z" fill="url(#l@)"/>` +
		`<ellipse cx="48" cy="23" rx="16" ry="4" style="fill:var(--m2);opacity:.6"/><rect x="32" y="32" width="4" height="46" rx="2" style="fill:#fff;opacity:.4"/>`,
	"vase": strings.ReplaceAll(floor, "@W", "25") +
		stroke("M50 40C48 26 46 16 38 8", "--primary", 1.6, 1) + stroke("M50 40C52 24 58 14 66 10", "--primary", 1.6, 1) + stroke("M50 40V14", "--primary", 1.6, 1) +
		`<ellipse cx="38" cy="10" rx="6" ry="3" transform="rotate(-38 38 10)" style="fill:var(--primary)"/><ellipse cx="66" cy="12" rx="6" ry="3" transform="rotate(38 66 12)" style="fill:var(--primary)"/><circle cx="50" cy="13" r="4.200" style="fill:var(--accent)"/>` +
		`<path d="M42 38h16c-1 8 3 12 8 20 6 8 6 14 2 20-3 5-10 7-18 7s-15-2-18-7c-4-6-4-12 2-20 5-8 9-12 8-20z" fill="url(#l@)"/>` +
		`<ellipse cx="50" cy="38" rx="8" ry="2.4" style="fill:var(--m2);opacity:.7"/><path d="M38 60c-2 6-2 10 1 14" fill="none" stroke-linecap="round" stroke-width="3" style="stroke:#fff;opacity:.4"/>`,
	"plant": strings.ReplaceAll(floor, "@W", "24") +
		stroke("M50 66Q44 50 30 40", "--g2", 1.6, 1) + stroke("M50 66V26", "--g2", 1.6, 1) + stroke("M50 66Q56 50 70 40", "--g2", 1.6, 1) + stroke("M50 66Q40 62 33 56", "--g2", 1.4, 1) + stroke("M50 66Q60 62 67 56", "--g2", 1.4, 1) +
		leaf(30, 40, -38, 28) + leaf(70, 40, 38, 28) + leaf(50, 26, 0, 32) + leaf(33, 56, -72, 22) + leaf(67, 56, 72, 22) + leaf(42, 44, -14, 20) + leaf(58, 44, 14, 20) +
		`<path d="M30 64h40l-4 22c-.5 3-3 4-6 4H40c-3 0-5.500-1-6-4z" fill="url(#l@)"/><rect x="28" y="60" width="44" height="8" rx="2" fill="url(#l@)"/><rect x="28" y="60" width="44" height="2.600" rx="1.3" style="fill:var(--m3);opacity:.5"/>`,
	"spiky": strings.ReplaceAll(floor, "@W", "24") +
		blade(50, 66, -34, 44) + blade(50, 66, -16, 54) + blade(50, 66, 14, 56) + blade(50, 66, 34, 42) + blade(50, 66, 0, 62) +
		`<path d="M30 66h40l-4 20c-.5 3-3 4-6 4H40c-3 0-5.500-1-6-4z" fill="url(#l@)"/>` + `<rect x="28" y="62" width="44" height="8" rx="2" fill="url(#l@)"/><rect x="28" y="62" width="44" height="2.600" rx="1.3" style="fill:var(--m3);opacity:.5"/>`,
	"box": strings.ReplaceAll(floor, "@W", "34") +
		`<path d="M20 38h60v46c0 2-1 3-3 3H23c-2 0-3-1-3-3z" fill="url(#l@)"/>` +
		`<rect x="16" y="26" width="68" height="16" rx="2" fill="url(#l@)"/><rect x="16" y="26" width="68" height="4" rx="2" style="fill:var(--m3);opacity:.4"/>` +
		`<rect x="45" y="26" width="10" height="61" style="fill:var(--m5)"/><rect x="45" y="26" width="3" height="61" style="fill:#fff;opacity:.4"/>` +
		`<path d="M50 26c-6-14-22-12-18-5 3 5 12 5 18 5z" style="fill:var(--m5)"/><path d="M50 26c6-14 22-12 18-5-3 5-12 5-18 5z" style="fill:var(--m5)"/><circle cx="50" cy="26" r="3.600" style="fill:var(--m6);opacity:.55"/>`,
	"jacket": strings.ReplaceAll(floor, "@W", "30") +
		`<path d="M30 26L40 20H60L70 26L87 70L76 75L70 48V85H30V48L24 75L13 70z" fill="url(#l@)"/>` +
		`<path d="M37 24C36 4 64 4 63 24L57 31H43z" fill="url(#r@)"/><path d="M43 25C42 12 58 12 57 25" fill="none" style="stroke:var(--m2);stroke-width:1.6;opacity:.55"/>` +
		`<path d="M50 31V85" style="stroke:var(--m2);stroke-width:1.2;opacity:.6"/><rect x="34" y="62" width="11" height="13" rx="2" style="fill:var(--m2);opacity:.3"/><rect x="55" y="62" width="11" height="13" rx="2" style="fill:var(--m2);opacity:.3"/>` +
		`<path d="M15 71l10 4M85 71l-10 4M30 80h40" style="stroke:var(--m2);stroke-width:2.6;opacity:.5;stroke-linecap:round"/><path d="M32 30L18 62" style="stroke:var(--m3);stroke-width:2;opacity:.45;stroke-linecap:round"/>`,
	"pants": strings.ReplaceAll(floor, "@W", "28") +
		`<path d="M32 10H68L72 88H55L50 40L45 88H28z" fill="url(#l@)"/><rect x="32" y="10" width="36" height="7" style="fill:var(--m2);opacity:.45"/>` +
		`<path d="M50 17V40M45 17c0 8 3 14 5 17" fill="none" style="stroke:var(--m2);stroke-width:1.2;opacity:.5"/><path d="M33 80h13M56 80h13" style="stroke:var(--m2);stroke-width:1.4;opacity:.4"/><path d="M36 16L33 60" style="stroke:var(--m3);stroke-width:1.8;opacity:.4;stroke-linecap:round"/>`,
	"sweat": strings.ReplaceAll(floor, "@W", "30") +
		`<path d="M32 18L44 13C45 19 55 19 56 13L68 18L87 64L77 69L70 44V85H30V44L23 69L13 64z" fill="url(#l@)"/>` +
		`<path d="M44 13C45 19 55 19 56 13" fill="none" style="stroke:var(--m2);stroke-width:2.2;opacity:.6"/><rect x="30" y="78" width="40" height="7" style="fill:var(--m2);opacity:.35"/>` +
		`<path d="M14 64l9 5M86 64l-9 5" style="stroke:var(--m2);stroke-width:3;opacity:.5;stroke-linecap:round"/><path d="M30 24L17 58" style="stroke:var(--m3);stroke-width:2;opacity:.4;stroke-linecap:round"/>`,
	"tee": strings.ReplaceAll(floor, "@W", "30") +
		`<path d="M32 18l12-5c1 6 11 6 12 0l12 5 20 14-8 14-10-5v46H30V41l-10 5-8-14z" fill="url(#l@)"/>` +
		`<path d="M44 13c1 8 11 8 12 0" fill="none" style="stroke:var(--m2);stroke-width:2.2;opacity:.6"/><path d="M30 78h40" style="stroke:var(--m2);stroke-width:1.2;opacity:.4"/>` +
		`<path d="M20 34l-6 10" style="stroke:var(--m3);stroke-width:2;opacity:.5;stroke-linecap:round"/>`,
	"tyre": strings.ReplaceAll(floor, "@W", "32") +
		`<circle cx="50" cy="52" r="33" fill="none" stroke-dasharray="1.8 2.2" style="stroke:var(--m2);stroke-width:11"/>` +
		`<circle cx="50" cy="52" r="33" fill="none" style="stroke:var(--text);stroke-width:8;opacity:.78"/>` +
		`<circle cx="50" cy="52" r="33" fill="none" stroke-dasharray="1.6 2.4" style="stroke:var(--m0);stroke-width:8;opacity:.5"/>` +
		`<circle cx="50" cy="52" r="24" fill="none" style="stroke:var(--m1);stroke-width:1.5;opacity:.7"/><circle cx="50" cy="52" r="4" style="fill:var(--m2)"/>` +
		stroke("M50 52L50 28M50 52L73 60M50 52L27 60M50 52L60 74M50 52L40 74", "--m1", .8, .5) + stroke("M26 36a33 33 0 0 1 20-14", "--m3", 2.4, .5),
	"ring": strings.ReplaceAll(floor, "@W", "30") +
		`<circle cx="50" cy="52" r="34" fill="none" stroke-dasharray="3.2 2.6" style="stroke:var(--m2);stroke-width:7"/>` +
		`<circle cx="50" cy="52" r="30" fill="url(#r@)"/><circle cx="50" cy="52" r="22" style="fill:var(--bg);opacity:.9"/>` +
		`<circle cx="50" cy="52" r="22" fill="none" style="stroke:var(--m1);stroke-width:1.4"/><circle cx="50" cy="52" r="9" fill="url(#r@)"/><circle cx="50" cy="52" r="3.200" style="fill:var(--bg)"/>` +
		stroke("M50 52L50 30M50 52L71 45M50 52L63 70M50 52L37 70M50 52L29 45", "--m0", 5, 1),
	"bar": strings.ReplaceAll(floor, "@W", "36") +
		stroke("M22 74C8 74 8 34 26 34H74C92 34 92 74 78 74", "--m2", 8, 1) + stroke("M22 74C8 74 8 34 26 34H74C92 34 92 74 78 74", "--m0", 5.200, 1) +
		stroke("M24 37H76", "--m3", 1.600, .7) + `<rect x="14" y="62" width="10" height="16" rx="4" transform="rotate(-18 19 70)" style="fill:var(--text);opacity:.75"/><rect x="76" y="62" width="10" height="16" rx="4" transform="rotate(18 81 70)" style="fill:var(--text);opacity:.75"/>` +
		`<rect x="44" y="30" width="12" height="9" rx="2" style="fill:var(--m2)"/>`,
}

// leaf is one pointed leaf drawn with its base at (x, y), turned deg off vertical, with its midrib.
func leaf(x, y, deg, length float64) string {
	return fmt.Sprintf(`<g transform="translate(%g %g) rotate(%g)"><path d="M0 0C%g %g %g %g 0 %g C%g %g %g %g 0 0z" fill="url(#g@)"/><path d="M0 -1V%g" fill="none" stroke-width=".7" style="stroke:var(--g3);opacity:.6"/></g>`,
		x, y, deg, -length*.34, -length*.15, -length*.36, -length*.66, -length, length*.36, -length*.66, length*.34, -length*.15, -length*.9)
}

// blade is one pointed leaf of a snake plant or aloe.
func blade(x, y, deg, length float64) string {
	return fmt.Sprintf(`<g transform="rotate(%g %g %g)"><path d="M%g %g L%g %g L%g %g Q%g %g %g %g z" fill="url(#l@)"/><path d="M%g %g V%g" fill="none" stroke-width=".9" style="stroke:var(--m3);opacity:.55"/></g>`,
		deg, x, y, x-5, y, x, y-length, x+5, y, x, y+1, x-5, y, x, y-2, y-length+4)
}

// productArt is the drawing of one product at the given tone. uid keeps the gradient ids of one page apart.
func (c *mockCtx) productArt(kind, uid string, tone int) string {
	body, ok := artBodies[kind]
	if !ok {
		kind, body = "box", artBodies["box"]
	}
	// Neighbours of one kind differ in more than colour: every second one is mirrored, every third turned a little.
	var turn string
	switch ((tone % 4) + 4) % 4 {
	case 1:
		turn = ` transform="translate(100 0) scale(-1 1)"`
	case 2:
		turn = ` transform="rotate(-4 50 90)"`
	case 3:
		turn = ` transform="translate(100 0) scale(-1 1) rotate(4 50 90)"`
	}
	tone = artTone(kind, tone)
	svg := `<svg class="art" viewBox="0 0 100 100" preserveAspectRatio="xMidYMid meet" style="` + c.artRamp(tone) + `" aria-hidden="true" focusable="false">` + shopArtDefs + `<g` + turn + `>` + body + `</g></svg>`
	return strings.ReplaceAll(svg, "@", uid)
}

// artTints is the backdrop behind the i-th drawing of a page: the project's ground, warmed or cooled a little.
func (c *mockCtx) artTints(i int) string {
	th := c.th
	if shopFlavourOf(c.spec) == flavourClean {
		return [4]string{mix(th.Background, th.Text, .05), mix(th.Background, th.Text, .08), mix(th.Background, th.Text, .06), mix(th.Background, th.Text, .1)}[i%4]
	}
	t := [4]string{mix(th.Background, th.Text, .06), mix(th.Background, th.Secondary, .16), mix(th.Background, th.Text, .1), mix(th.Background, th.Primary, .14)}
	return t[i%4]
}
