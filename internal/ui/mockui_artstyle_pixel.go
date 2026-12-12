package ui

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"unicode/utf8"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Pixel: a night level drawn on a grid of big square pixels. Flat sky in four steps with a dithered seam between them, square stars, a
// stepped moon, hills and pine trees as stair-step silhouettes, a grass strip over a checkered dirt, a small hero sprite and a coin, all
// as <rect>s in one inline SVG with crispEdges and a whole number of screen pixels to the unit (8 on a desktop, 6 on a tablet, 4 on a
// phone). Over it, panels with NES-style stepped borders (four box-shadows, so the corners are missing a square), chunky mono capitals
// with a hard black shadow, buttons that press in, an inventory row of the project's own words, and a player card with hearts. The recipe
// is design/mock-references/art-styles.md section 5 ("pixel"); the live references are NES.css (nostalgic-css.github.io/NES.css) and
// Spriteworks (fable-25.netlify.app/sprite/).
//
// The palette is a tight one: a night page in the project's background hue (drawn toward indigo), and the project's primary, secondary
// and accent as three flat lights, each fitted to carry the dark label. Every shape is flat: no gradient, no smoothed edge, no blur.

func init() {
	registerStyle(artStyle{
		ID:     "pixel",
		Tokens: pixelTokens,
		CSS:    pixelCSS,
		Heroes: map[string]func(c *mockCtx) string{
			"landing":   pixelLandingHero,
			"shop":      pixelShopHero,
			"countdown": pixelCountdownHero,
			"blog":      pixelBlogHero,
			"portfolio": pixelPortfolioHero,
			"game":      pixelGameHero,
		},
		Allow: map[slopRule]string{
			slopArrows: "not the style's: the shop's calm flavour and the blog's paper flavour draw their own chrome (pager, filter chevrons, newsletter go-arrow) that the house look draws as other flavours; no hero, button or link of this style adds an arrow",
			slopTilt:   "not the style's: the shop's product drawings and the blog's and portfolio's plate art carry rotated shapes in the template's own inline SVG; the style's CSS tilts nothing",
		},
	})
}

// ---------- tokens ----------

func pixelGap(a, b float64) float64 {
	d := math.Mod(math.Abs(a-b), 360)
	return math.Min(d, 360-d)
}

// pixelToward turns hue h toward target by at most max degrees along the short way.
func pixelToward(h, target, max float64) float64 {
	d := math.Mod(target-h+540, 360) - 180
	return math.Mod(h+math.Min(math.Max(d, -max), max)+360, 360)
}

// pixelLum is the WCAG relative luminance of a colour, read back from its contrast against black.
func pixelLum(hex string) float64 { return rolecontext.Contrast(hex, "#000000")*.05 - .05 }

// pixelAtLum is the hue at the lightness where its relative luminance reaches lum: each step of the sky and each tone of the ground is as
// bright as the step it is meant to match, whatever the hue.
func pixelAtLum(h, s, lum float64) string {
	lo, hi := .02, .95
	for range 24 {
		mid := (lo + hi) / 2
		if pixelLum(hexOfHSL(math.Mod(h+360, 360)/360, s, mid)) > lum {
			hi = mid
		} else {
			lo = mid
		}
	}
	return hexOfHSL(math.Mod(h+360, 360)/360, s, (lo+hi)/2)
}

// pixelHues is the four hues of the level, in degrees: the night, and the three lights (the primary's, the secondary's and the accent's,
// each kept 60 degrees from the others, turned when two are close). A colour with no saturation takes the style's (gold, cyan, pink).
func pixelHues(th rolecontext.MockTheme) (sky, l1, l2, l3 float64) {
	hue := func(hex string, fallback float64) float64 {
		h, s, _ := hslOf(hex)
		if s < .2 {
			return fallback
		}
		return h * 360
	}
	l1 = hue(th.Primary, 44)
	sky = pixelToward(hue(th.Background, hue(th.Primary, 250)), 250, 80)
	l2 = hue(th.Secondary, 190)
	if pixelGap(l2, l1) < 60 {
		l2 = math.Mod(l1+150, 360)
	}
	l3 = hue(th.Accent, 335)
	if pixelGap(l3, l1) < 60 || pixelGap(l3, l2) < 60 {
		l3 = math.Mod(l1+240, 360)
		if pixelGap(l3, l2) < 60 {
			l3 = math.Mod(l1+100, 360)
		}
	}
	return sky, l1, l2, l3
}

// pixelTokens is the night level in the project's hues: a night page, a panel a step lighter, three flat lights fitted to the dark label,
// and the colours of the picture (four steps of sky, two hills, grass, dirt, the moon, the skin of the hero).
func pixelTokens(th rolecontext.MockTheme) styleTokens {
	sky, l1, l2, l3 := pixelHues(th)
	hsl := func(h, s, l float64) string {
		return hexOfHSL(math.Mod(h+360, 360)/360, math.Min(math.Max(s, 0), 1), l)
	}
	const label = "#0b0b12"
	t := styleTokens{Bg: pixelAtLum(sky, .5, .012), Surface: pixelAtLum(sky, .45, .03)}
	light := func(hex string, h float64) string {
		_, s, _ := hslOf(hex)
		return fill(hsl(h, math.Min(math.Max(s, .75), .95), .62), label)
	}
	t.A1, t.A2, t.A3 = light(th.Primary, l1), light(th.Secondary, l2), light(th.Accent, l3)
	t.Action = t.A1
	horizon := pixelAtLum(sky, .5, .07)
	t.Extra = map[string]string{
		"sky1":  pixelAtLum(sky, .55, .014),
		"sky2":  pixelAtLum(sky, .52, .026),
		"sky3":  pixelAtLum(sky, .5, .045),
		"sky4":  horizon,
		"cloud": pixelAtLum(sky, .4, .12),
		"hill1": pixelAtLum(l2, .35, .045),
		"hill2": pixelAtLum(l2, .4, .028),
		"grass": pixelAtLum(l2, .55, .07),
		"dirt1": pixelAtLum(l1, .3, .03),
		"dirt2": pixelAtLum(l1, .3, .018),
		"pine":  pixelAtLum(l2, .5, .06),
		"moon":  pixelAtLum(l3, .55, .55),
		"shade": pixelAtLum(l3, .4, .28),
		"skin":  pixelAtLum(l1, .6, .6),
		"boot":  pixelAtLum(l1, .35, .03),
	}
	card := mix(t.Surface, "#ffffff", .14)
	t.Extra["a1t"] = holdOn(t.A1, 5.4, t.Bg, t.Surface, horizon, card)
	t.Extra["a2t"] = holdOn(t.A2, 5.4, t.Bg, t.Surface, horizon, card)
	t.Ink = holdOn(hsl(sky, .6, .96), 8, t.Bg, t.Surface, horizon)
	t.Muted = holdOn(hsl(sky, .45, .84), 4.5, t.Bg, t.Surface, horizon)
	t.Line = hsl(sky, .4, .8)
	return t.finish()
}

// ---------- the picture ----------

// pixelRects turns rows of letters into rects, one per run of the same letter on a row, offset by (ox, oy) units. A dot is empty; a
// letter is a key of classes.
func pixelRects(rows []string, ox, oy int, classes map[byte]string) string {
	var b strings.Builder
	for y, row := range rows {
		for x := 0; x < len(row); {
			c := row[x]
			j := x
			for j < len(row) && row[j] == c {
				j++
			}
			if cls, ok := classes[c]; ok {
				fmt.Fprintf(&b, `<rect class="%s" x="%d" y="%d" width="%d" height="1"/>`, cls, ox+x, oy+y, j-x)
			}
			x = j
		}
	}
	return b.String()
}

var (
	pixelSprite = []string{
		"....aaaa....",
		"...aaaaaa...",
		"..aaaaaaaa..",
		"..kkkkkkkk..",
		"..kookkook..",
		"..kkkkkkkk..",
		"...kkookk...",
		"..bbbbbbbb..",
		".bbbbbbbbbb.",
		".kbbbbbbbbk.",
		".kbbbbbbbbk.",
		"..bbbbbbbb..",
		"..bb....bb..",
		"..bb....bb..",
		"..tt....tt..",
		"..tt....tt..",
	}
	pixelSpriteClasses = map[byte]string{'a': "a3", 'k': "sk", 'o': "ou", 'b': "a1", 't': "bt"}

	pixelMoon = []string{
		"...mmmm...",
		".mmmmmmmm.",
		".mmmmcmmm.",
		"mmmmmmmmmm",
		"mmcmmmmmmm",
		"mmmmmmmcmm",
		"mmmmmmmmmm",
		".mmmmmmmm.",
		".mmmmmmmm.",
		"...mmmm...",
	}
	pixelMoonClasses = map[byte]string{'m': "mo", 'c': "ms"}

	pixelCloud        = []string{"..cccc....", ".cccccccc.", "cccccccccc"}
	pixelCloudClasses = map[byte]string{'c': "cl"}

	pixelCoin = []string{
		"..aaaa..",
		".aAAAAa.",
		"aAAaaAAa",
		"aAAaaAAa",
		"aAAaaAAa",
		"aAAaaAAa",
		".aAAAAa.",
		"..aaaa..",
	}
	pixelCoinClasses = map[byte]string{'a': "a3", 'A': "ml"}

	pixelPine        = []string{"..aa..", ".aaaa.", "..aa..", ".aaaa.", "aaaaaa", "..tt..", "..tt.."}
	pixelPineClasses = map[byte]string{'a': "pn", 't': "bt"}

	pixelHeart        = []string{".rr.rr.", "rrrrrrr", "rrrrrrr", ".rrrrr.", "..rrr..", "...r..."}
	pixelHeartClasses = map[byte]string{'r': "a3"}
)

// pixelHills is a stair-step silhouette from the left edge to the right one: it rises and falls every step units by a pick of the brand's
// own seed (amp units at most) from base, and closes down to the ground at gy.
func pixelHills(seed uint32, label string, gy, base, amp, step int) string {
	var d strings.Builder
	fmt.Fprintf(&d, "M0 %d", gy)
	y := base - seedPick(seed, label+"0", amp+1)
	fmt.Fprintf(&d, "V%d", y)
	for x, i := step, 1; x < 160; x, i = x+step, i+1 {
		y = base - seedPick(seed, fmt.Sprint(label, i), amp+1)
		fmt.Fprintf(&d, "H%dV%d", x, y)
	}
	fmt.Fprintf(&d, "H160V%dZ", gy)
	return d.String()
}

// pixelScene is the night level as one SVG. The tall picture (160 by 100 units, 1280 by 800 on a desktop) fills a landing or a countdown
// opening; the short one (160 by 40 units) is the banner above every other opening and the whole picture on a phone. Each has the same parts: four
// steps of sky with a dithered seam, stars, a moon, a cloud or two, two rows of hills, pines on the grass, a strip of grass over checkered
// dirt, and the hero with a coin.
func pixelScene(seed uint32, tall bool) string {
	h, gy := 40, 28
	bands := [4]int{12, 20, 25, 28}
	hillBase, hillAmp, nearBase := 22, 5, 25
	if tall {
		h, gy = 100, 76
		bands = [4]int{30, 50, 62, 76}
		hillBase, hillAmp, nearBase = 62, 10, 70
	}
	var b strings.Builder
	class := "px-svg sml"
	if tall {
		class = "px-svg big"
	}
	fmt.Fprintf(&b, `<svg class="%s" viewBox="0 0 160 %d" shape-rendering="crispEdges" preserveAspectRatio="xMidYMax meet" aria-hidden="true">`, class, h)
	for i, id := range []string{"pxd1", "pxd2", "pxd3"} {
		fmt.Fprintf(&b, `<pattern id="%s-%d" width="2" height="2" patternUnits="userSpaceOnUse"><rect class="d%d" width="1" height="1"/><rect class="d%d" x="1" y="1" width="1" height="1"/></pattern>`, id, h, i+1, i+1)
	}
	prev := 0
	for i, end := range bands[:3] {
		fmt.Fprintf(&b, `<rect class="s%d" x="0" y="%d" width="160" height="%d"/>`, i+1, prev, end-prev)
		prev = end
	}
	fmt.Fprintf(&b, `<rect class="s4" x="0" y="%d" width="160" height="%d"/>`, bands[2], gy-bands[2])
	for i, end := range bands[:3] {
		fmt.Fprintf(&b, `<rect fill="url(#pxd%d-%d)" x="0" y="%d" width="160" height="2"/>`, i+1, h, end-2)
	}
	stars := [][2]int{{6, 4}, {19, 9}, {33, 3}, {47, 8}, {61, 5}, {74, 10}, {88, 3}, {101, 7}, {113, 2}, {136, 9}, {148, 4}, {155, 11}, {27, 14}, {68, 15}}
	if tall {
		stars = append(stars, [][2]int{{12, 22}, {55, 24}, {94, 20}, {143, 26}, {40, 36}, {128, 34}}...)
	}
	dy := 0
	if tall {
		dy = 10
	}
	for i, s := range stars {
		if s[1] >= bands[0]-1 {
			continue
		}
		fmt.Fprintf(&b, `<rect class="st" x="%d" y="%d" width="1" height="1"/>`, s[0]+seedPick(seed, fmt.Sprint("sx", i), 3)-1, s[1]+dy)
	}
	moonX, moonY := 134, 12
	if !tall {
		moonX, moonY = 128, 3
	}
	b.WriteString(pixelRects(pixelMoon, moonX, moonY, pixelMoonClasses))
	if tall {
		b.WriteString(pixelRects(pixelCloud, 84+seedPick(seed, "cloud", 8), moonY+8, pixelCloudClasses))
	} else {
		b.WriteString(pixelRects(pixelCloud, 70+seedPick(seed, "cloud", 8), 6, pixelCloudClasses))
	}
	if tall {
		b.WriteString(pixelRects(pixelCloud, 14+seedPick(seed, "cloud2", 8), 24, pixelCloudClasses))
	}
	fmt.Fprintf(&b, `<path class="h1" d="%s"/>`, pixelHills(seed, "far", gy, hillBase, hillAmp, 12))
	fmt.Fprintf(&b, `<path class="h2" d="%s"/>`, pixelHills(seed, "near", gy, nearBase, hillAmp/2, 8))
	for i, x := range []int{4, 17, 31, 66, 126, 141, 150} {
		b.WriteString(pixelRects(pixelPine, x+seedPick(seed, fmt.Sprint("tx", i), 3), gy-len(pixelPine), pixelPineClasses))
	}
	fmt.Fprintf(&b, `<rect class="g1" x="0" y="%d" width="160" height="%d"/><rect class="g2" x="0" y="%d" width="160" height="2"/>`, gy, h-gy, gy)
	fmt.Fprintf(&b, `<pattern id="pxg-%d" width="8" height="8" patternUnits="userSpaceOnUse"><rect class="dd" width="4" height="4"/><rect class="dd" x="4" y="4" width="4" height="4"/></pattern>`, h)
	fmt.Fprintf(&b, `<rect fill="url(#pxg-%d)" x="0" y="%d" width="160" height="%d"/>`, h, gy+2, h-gy-2)
	if tall {
		fmt.Fprintf(&b, `<g transform="translate(130 %d) scale(2)">%s</g>`, gy-2*len(pixelSprite), pixelRects(pixelSprite, 0, 0, pixelSpriteClasses))
		b.WriteString(pixelRects(pixelCoin, 116, gy-22, pixelCoinClasses))
	} else {
		b.WriteString(pixelRects(pixelSprite, 112, gy-len(pixelSprite), pixelSpriteClasses))
		b.WriteString(pixelRects(pixelCoin, 100, gy-len(pixelSprite)-4, pixelCoinClasses))
	}
	return b.String() + `</svg>`
}

// pixelHearts is three hearts in a row, hidden from a screen reader: the player card's lives.
func pixelHearts() string {
	var b strings.Builder
	b.WriteString(`<span class="px-hearts" aria-hidden="true">`)
	for range 3 {
		b.WriteString(`<svg viewBox="0 0 7 6" shape-rendering="crispEdges">` + pixelRects(pixelHeart, 0, 0, pixelHeartClasses) + `</svg>`)
	}
	return b.String() + `</span>`
}

// pixelBackdrop is the picture behind an opening. A landing or countdown draws the tall one on a desktop and the short one on a phone;
// every other opening draws the short banner. All of it is decoration and hidden from a screen reader.
func pixelBackdrop(c *mockCtx, tall bool) string {
	seed := brandSeed(c.spec.Brand)
	if !tall {
		return `<div class="px-scene s" aria-hidden="true">` + pixelScene(seed, false) + `</div>`
	}
	return `<div class="px-scene" aria-hidden="true">` + pixelScene(seed, true) + pixelScene(seed, false) + `</div>`
}

// ---------- the project's own words in the opening ----------

type pixelFacts struct {
	Key, Big, Label, Value string
	Long, Longer           bool
}

var pixelNumberRe = regexp.MustCompile(`\d[\d:.,]*(?:\s?[\p{L}%]+)?`)

// pixelFactsOf is what the player card says, taken from the screen: the eyebrow (or the brand) as its title, the first price or time found
// in the items as the big score (else the first item's title), and two more items below the rule. Nothing is invented.
func pixelFactsOf(c *mockCtx) pixelFacts {
	s := c.scr
	f := pixelFacts{Key: s.Eyebrow, Big: c.spec.Brand, Label: s.Cta, Value: s.Headline}
	if f.Key == "" {
		f.Key = c.spec.Brand
	}
	items := s.Items
	if len(items) > 0 {
		f.Big = items[0].Title
		for _, it := range items {
			if m := strings.TrimSpace(it.Meta); m != "" && utf8.RuneCountInString(m) <= 12 {
				f.Big = m
				break
			}
			if m := pixelNumberRe.FindString(it.Text); m != "" && utf8.RuneCountInString(m) <= 12 {
				f.Big = strings.TrimSpace(m)
				break
			}
		}
		f.Label, f.Value = items[min(1, len(items)-1)].Title, items[min(2, len(items)-1)].Title
		if len(items) == 1 {
			f.Label, f.Value = s.Cta, items[0].Title
		}
	}
	f.Long = utf8.RuneCountInString(f.Big) > 6
	f.Longer = utf8.RuneCountInString(f.Big) > 12
	return f
}

// pixelCard is the player card: a stepped box with its title on the border, the big score, three hearts and two lines. Only the title is
// in the accessibility tree; the rest repeats the items below it.
func pixelCard(f pixelFacts, eyebrow bool) string {
	long := ""
	if f.Long {
		long = " long"
	}
	if f.Longer {
		long += " longer"
	}
	hide := ` aria-hidden="true"`
	title := hide
	if eyebrow {
		title = ""
	}
	return `<div class="px-card"><p class="t"` + title + `>` + esc(f.Key) + `</p><p class="v` + long + `"` + hide + `>` + esc(f.Big) + `</p>` + pixelHearts() +
		`<p class="k"` + hide + `>` + esc(f.Label) + `</p><p class="v2"` + hide + `>` + esc(f.Value) + `</p></div>`
}

// pixelInventory is the row of slots along the ground: the item titles, one slot each, a square coin before the word. The words repeat the
// points below, so the row is hidden from a screen reader.
func pixelInventory(c *mockCtx) string {
	items := c.scr.Items
	if len(items) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<ul class="lp-strip px-inv" data-k="strip" aria-hidden="true">`)
	for _, it := range items[:min(len(items), 5)] {
		fmt.Fprintf(&b, `<li>%s</li>`, esc(it.Title))
	}
	return b.String() + `</ul>`
}

// pixelSplit cuts a headline in two at its last space: the first part and the last word, which the opening draws in the first light.
func pixelSplit(h string) (head, last string) {
	h = strings.TrimSpace(h)
	if i := strings.LastIndex(h, " "); i > 0 && utf8.RuneCountInString(h[i+1:]) >= 3 {
		return h[:i+1], h[i+1:]
	}
	return h, ""
}

// pixelHeading is an h1 with its last word set apart in the first light.
func pixelHeading(class, h string) string {
	head, last := pixelSplit(h)
	if last == "" {
		return fmt.Sprintf(`<h1%s>%s</h1>`, class, esc(h))
	}
	return fmt.Sprintf(`<h1%s>%s<span class="hl">%s</span></h1>`, class, esc(head), esc(last))
}

func pixelLandingHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(pixelBackdrop(c, true))
	b.WriteString(`<header class="lp-hero px-hero" data-k="hero"><div class="px-copy">`)
	b.WriteString(pixelHeading(` class="display"`, s.Headline))
	if s.Tagline != "" {
		b.WriteString(`<div class="px-say">` + pText(s.Tagline, "lede") + `</div>`)
	}
	b.WriteString(c.ctaButton("lg"))
	b.WriteString(`</div><div class="px-stage">` + pixelCard(pixelFactsOf(c), s.Eyebrow != "") + `</div></header>`)
	b.WriteString(pixelInventory(c))
	return b.String()
}

// pixelPill is the small badge that carries the eyebrow where the house look shows a label above the headline.
func pixelPill(text string) string {
	if text == "" {
		return ""
	}
	return `<p class="px-badge">` + esc(text) + `</p>`
}

// pixelShopHero opens the shelf under the banner: the headline and its line, the one action as a pixel button (a link to the cart, as in
// the house look but without the arrow).
func pixelShopHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(pixelBackdrop(c, false) + `<header class="sp px-sp" data-k="header"><div class="hd">`)
	fmt.Fprintf(&b, `<div class="ttl">%s</div>`, pixelHeading("", s.Headline))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="sub">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(`</div>`)
	if s.Cta != "" {
		if cart, ok := c.screenOf(layoutCart); ok && cart != s.ID {
			b.WriteString(c.screenLink("link px-go", cart, esc(s.Cta)))
		} else {
			fmt.Fprintf(&b, `<span class="link px-go">%s</span>`, esc(s.Cta))
		}
	}
	b.WriteString(`</header>`)
	return b.String()
}

// pixelCountdownHero is the masthead: the headline and the project's lines on the night, and a player card with the four numerals, the
// date on its border. The clock keeps the data attributes the page's script ticks.
func pixelCountdownHero(c *mockCtx) string {
	s := c.scr
	l, t := c.cdLook(), c.countdownTarget()
	h1, ledes := c.cdNames()
	date := t.Format("2 January 2006")
	if place(s.Tagline) {
		date += " · " + s.Tagline
	}
	var b strings.Builder
	b.WriteString(pixelBackdrop(c, true))
	b.WriteString(`<header class="cd-mast px-cd" data-k="hero"><div class="px-copy">` + pixelPill(s.Eyebrow) + h1)
	for _, lede := range ledes {
		fmt.Fprintf(&b, `<div class="px-say"><p class="lede">%s</p></div>`, esc(lede))
	}
	if len(s.Items) > 0 {
		b.WriteString(`<a class="cd-begin px-go" href="#schedule">Begin</a>`)
	}
	b.WriteString(`</div><div class="px-stage"><div class="px-card"><p class="t cd-date">` + esc(date) + `</p>` + pixelHearts() + c.cdClock(l, t) + `</div></div></header>`)
	return b.String()
}

// pixelBlogHero is the index opening under the banner: the headline and its line, the eyebrow as a badge, and the house look's one ghost
// action when no featured post carries it. No tile glyph inside the headline.
func pixelBlogHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(pixelBackdrop(c, false) + `<header class="bh px-bh" data-k="header">` + pixelPill(s.Eyebrow))
	b.WriteString(pixelHeading("", s.Headline))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="lede">%s</p>`, esc(s.Tagline))
	}
	if featured := blogFlavour(c.spec.Mood) == flPaper && len(s.Items) >= 3; !featured && s.Cta != "" {
		fmt.Fprintf(&b, `<div class="acts-row"><button type="button" class="btn ghost chip">%s</button></div>`, esc(s.Cta))
	}
	b.WriteString(`</header>`)
	return b.String()
}

// pixelPortfolioHero is the studio opening under the banner: the badge, the headline large, and the line and the one ghost action.
func pixelPortfolioHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(pixelBackdrop(c, false) + `<header class="pfh px-pfh" data-k="header">` + pixelPill(s.Eyebrow))
	b.WriteString(pixelHeading(` class="display"`, s.Headline) + `<div class="pfd">`)
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="cnt">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(ghostIf(s.Cta) + `</div></header>`)
	return b.String()
}

// pixelGameHero is the game's opening under the banner: the level as a badge, the headline and its line. The board and the scores below
// are the template's own.
func pixelGameHero(c *mockCtx) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(pixelBackdrop(c, false) + `<header class="ph px-gh" data-k="header">` + pixelPill(s.Eyebrow))
	b.WriteString(pixelHeading("", s.Headline))
	if s.Tagline != "" {
		fmt.Fprintf(&b, `<p class="sub">%s</p>`, esc(s.Tagline))
	}
	b.WriteString(`</header>`)
	return b.String()
}

// ---------- CSS ----------

// pixelBoxCSS is the one panel declaration, after NES.css: four box-shadows draw the border, so the corners are missing a square, and a
// fifth throws a block of shadow down and to the right.
const pixelBoxCSS = `background:var(--st-surface);border:0;border-radius:0;box-shadow:0 -4px 0 0 var(--st-line),0 4px 0 0 var(--st-line),-4px 0 0 0 var(--st-line),4px 0 0 0 var(--st-line),8px 8px 0 0 rgba(0,0,0,.45)`

// pixelCoinCSS is the notched square that stands in for a coin before a panel's title.
const pixelCoinCSS = `content:"";display:block;width:1.5rem;height:1.5rem;margin-bottom:.25rem;background:var(--st-a1);clip-path:polygon(0 25%,25% 25%,25% 0,75% 0,75% 25%,100% 25%,100% 75%,75% 75%,75% 100%,25% 100%,25% 75%,0 75%)`

func pixelCSS(c *mockCtx) string {
	r := strings.NewReplacer("{{BOX}}", pixelBoxCSS, "{{COIN}}", pixelCoinCSS, "{{SANS}}", fontStacks["sans"], "{{MONO}}", fontStacks["mono"],
		"@S", "@st .app.app.shop", "@C", "@st .app.app.cd", "@A", "@st .app.app")
	return r.Replace(pixelBaseCSS + pixelSceneCSS + pixelLandingCSS + pixelShopCSS + pixelCountdownCSS + pixelContentCSS + pixelGameCSS + pixelInnerCSS)
}

const pixelBaseCSS = `
@st{--font:{{SANS}};--px-mono:{{MONO}};--line:var(--st-line);--pxu:8px;
background:var(--st-bg);color:var(--st-ink);font-family:var(--font);font-size:1.0625rem;line-height:1.6;min-height:100vh}
@media (max-width:1199px){@st{--pxu:6px}}
@media (max-width:819px){@st{--pxu:5px}}
@st .app{position:relative;isolation:isolate;overflow-x:clip;background:transparent;color:var(--st-ink)}
@st ::selection{background:var(--st-a1);color:var(--st-on-a1)}
@A h1,@A h2,@A h3{font-family:var(--px-mono);font-weight:700;color:var(--st-ink);text-transform:uppercase;text-wrap:balance;overflow-wrap:anywhere;text-shadow:4px 4px 0 #000}
@A h1{letter-spacing:.02em;line-height:1.2}
@A h2{letter-spacing:.03em;line-height:1.25}
@A h3{letter-spacing:.03em;line-height:1.3;text-shadow:3px 3px 0 #000}
@A h1 .hl{color:var(--st-a1t);background:var(--st-bg);padding:0 .12em;box-decoration-break:clone;-webkit-box-decoration-break:clone}
@A .lede,@A .sub{color:var(--st-muted)}
@st a:focus-visible,@st button:focus-visible{outline:4px solid var(--st-a3);outline-offset:4px}
@A .btn,@A .lpb,@A .px-go{display:inline-flex;align-items:center;justify-content:center;min-height:3rem;height:auto;margin:4px;padding:.6rem 1.5rem;border:0;border-radius:0;background:var(--st-action);color:var(--st-on-action);font-family:var(--px-mono);font-size:1rem;font-weight:700;letter-spacing:.04em;text-transform:uppercase;text-decoration:none;box-shadow:0 -4px 0 0 var(--st-ink),0 4px 0 0 var(--st-ink),-4px 0 0 0 var(--st-ink),4px 0 0 0 var(--st-ink),inset -4px -4px 0 0 rgba(0,0,0,.32),inset 4px 4px 0 0 rgba(255,255,255,.3)}
@A .btn:hover,@A .lpb:hover,@A .px-go:hover{filter:none;box-shadow:0 -4px 0 0 var(--st-ink),0 4px 0 0 var(--st-ink),-4px 0 0 0 var(--st-ink),4px 0 0 0 var(--st-ink),inset -4px -4px 0 0 rgba(0,0,0,.2),inset 4px 4px 0 0 rgba(255,255,255,.5)}
@A .btn:active,@A .lpb:active,@A .px-go:active{transform:translateY(4px);box-shadow:0 -4px 0 0 var(--st-ink),0 4px 0 0 var(--st-ink),-4px 0 0 0 var(--st-ink),4px 0 0 0 var(--st-ink),inset 4px 4px 0 0 rgba(0,0,0,.32)}
@A .btn.ghost{background:transparent;color:var(--st-ink);box-shadow:0 -4px 0 0 var(--st-a2),0 4px 0 0 var(--st-a2),-4px 0 0 0 var(--st-a2),4px 0 0 0 var(--st-a2)}
@A .btn.ghost:hover{background:color-mix(in oklab,var(--st-a2) 22%,transparent)}
@A .btn.lg{min-height:3.5rem;padding:.65rem 1.75rem}
@A .brand i{border-radius:0;background:var(--st-a1);color:var(--st-on-a1);font-family:var(--px-mono);box-shadow:0 -3px 0 0 var(--st-ink),0 3px 0 0 var(--st-ink),-3px 0 0 0 var(--st-ink),3px 0 0 0 var(--st-ink)}
@A .brand span{font-family:var(--px-mono);font-weight:700;letter-spacing:.03em;text-transform:uppercase;text-shadow:2px 2px 0 #000}
@A .lp-tb,@A>.tb,@S .sh,@C .cd-ebar{background:var(--st-bg);border-bottom:4px solid var(--st-ink);border-radius:0;box-shadow:0 4px 0 0 #000}
@A .lp-tb nav a,@A>.tb nav a,@S .sh nav a,@C .cd-elinks a{border-radius:0;color:var(--st-muted);font-family:var(--px-mono);font-size:.9375rem;font-weight:700;letter-spacing:.04em;text-transform:uppercase;text-decoration:none}
@A .lp-tb nav a:hover,@A>.tb nav a:hover,@S .sh nav a:hover,@C .cd-elinks a:hover{color:var(--st-ink);background:color-mix(in oklab,var(--st-a2) 18%,transparent);box-shadow:none}
@A .lp-tb nav a.on,@A>.tb nav a.on,@S .sh nav a[aria-current],@C .cd-elinks a[aria-current]{color:var(--st-a1t);background:transparent;box-shadow:inset 0 -4px 0 var(--st-a1)}
@A>.tb nav a.on::after{display:none}
@media (forced-colors:active){@A .btn,@A .lpb,@A .px-go{border:2px solid ButtonText}@A .px-card,@A .pt,@A .plan,@A .product,@A .tile{border:2px solid CanvasText}}
`

const pixelSceneCSS = `
@A{--px-h:max(100svh,40rem)}
@A .px-scene{position:absolute;z-index:-1;top:0;left:0;right:0;height:var(--px-h);overflow:hidden;pointer-events:none;background:var(--st-sky1)}
@A .px-scene.s{top:auto;height:calc(40 * var(--pxu))}
@A .px-svg{position:absolute;left:50%;max-width:none;transform:translateX(-50%)}
@A .px-svg.big{bottom:0;width:calc(160 * var(--pxu));height:calc(100 * var(--pxu))}
@A .px-svg.sml{top:0;display:none;width:calc(160 * var(--pxu));height:calc(40 * var(--pxu))}
@A .px-scene.s .px-svg.sml{display:block}
@A .px-svg .s1{fill:var(--st-sky1)}@A .px-svg .s2{fill:var(--st-sky2)}@A .px-svg .s3{fill:var(--st-sky3)}@A .px-svg .s4{fill:var(--st-sky4)}
@A .px-svg .d1{fill:var(--st-sky2)}@A .px-svg .d2{fill:var(--st-sky3)}@A .px-svg .d3{fill:var(--st-sky4)}
@A .px-svg .st{fill:var(--st-ink)}@A .px-svg .mo{fill:var(--st-moon)}@A .px-svg .ms{fill:var(--st-shade)}@A .px-svg .cl{fill:var(--st-cloud)}
@A .px-svg .h1{fill:var(--st-hill1)}@A .px-svg .h2{fill:var(--st-hill2)}@A .px-svg .pn{fill:var(--st-pine)}@A .px-svg .bt{fill:var(--st-boot)}
@A .px-svg .g1{fill:var(--st-dirt1)}@A .px-svg .g2{fill:var(--st-grass)}@A .px-svg .dd{fill:var(--st-dirt2)}
@A .px-svg .a1{fill:var(--st-a1)}@A .px-svg .a3{fill:var(--st-a3)}@A .px-svg .sk{fill:var(--st-skin)}@A .px-svg .ou{fill:#000}@A .px-svg .ml{fill:var(--st-moon)}
@media (prefers-reduced-motion:no-preference){
@A .px-svg.big .st{animation:px-twinkle 2.4s steps(2) infinite}
@keyframes px-twinkle{50%{opacity:.25}}
}
@media (max-width:819px){
@A .px-scene{background:var(--st-dirt2)}
@A .px-scene:not(.s){top:5rem}
@A .px-scene .px-svg.big{display:none}
@A .px-scene .px-svg.sml{display:block;left:calc(50% - 106 * var(--pxu));transform:none}
}
`

const pixelLandingCSS = `
@A .lp-tb{position:relative;z-index:2;margin:0;padding:.75rem var(--gutter);min-height:4.5rem}
@A .lp-tb .tbr .lp-next{border-radius:0;color:var(--st-ink);font-family:var(--px-mono);font-size:.9375rem;font-weight:700;letter-spacing:.04em;text-transform:uppercase;background:transparent;box-shadow:0 -4px 0 0 var(--st-a2),0 4px 0 0 var(--st-a2),-4px 0 0 0 var(--st-a2),4px 0 0 0 var(--st-a2)}
@A .lp-mn{padding-top:0}
@A .px-hero{display:grid;grid-template-columns:minmax(0,1.15fr) minmax(0,1fr);gap:2rem;align-items:center;min-height:calc(var(--px-h) - 4.5rem - 5.75rem);padding:0}
@A .px-copy{display:flex;flex-direction:column;align-items:flex-start;gap:1.5rem}
@A .px-copy h1{margin:0;max-width:16ch;font-size:clamp(1.875rem,4.4vw,4rem)}
@A .px-say{position:relative;max-width:30rem;padding:1rem 1.25rem;{{BOX}}}
@A .px-say .lede{margin:0;color:var(--st-ink);font-size:1.0625rem;line-height:1.55}
@A .px-copy .btn{margin-top:.75rem}
@A .px-stage{position:relative;display:flex;justify-content:flex-start;align-self:start;padding-top:5rem}
@A .px-card{position:relative;width:min(100%,22rem);padding:1.75rem 1.5rem 1.5rem;{{BOX}}}
@A .px-card .t{position:absolute;top:-1.1rem;left:1rem;max-width:calc(100% - 2rem);margin:0;padding:0 .5rem;overflow:hidden;background:var(--st-surface);color:var(--st-a1t);font-family:var(--px-mono);font-size:.9375rem;font-weight:700;letter-spacing:.04em;line-height:1.5;text-overflow:ellipsis;text-transform:uppercase;white-space:nowrap}
@A .px-card .v{margin:0;font-family:var(--px-mono);font-size:2.75rem;font-weight:700;line-height:1.1;overflow-wrap:anywhere;text-shadow:3px 3px 0 #000}
@A .px-card .v.long{font-size:2rem}
@A .px-card .v.longer{font-size:1.5rem;line-height:1.2}
@A .px-hearts{display:flex;gap:.5rem;margin:1rem 0}
@A .px-hearts svg{width:1.75rem;height:1.5rem}
@A .px-hearts .a3{fill:var(--st-a3)}
@A .px-card .k{margin:0;color:var(--st-muted);font-family:var(--px-mono);font-size:.9375rem;line-height:1.4}
@A .px-card .v2{margin:.25rem 0 0;font-weight:700;line-height:1.3}
@A .px-inv{position:absolute;top:calc(var(--px-h) - 5.25rem);left:0;right:0;display:flex;flex-wrap:nowrap;justify-content:center;gap:1rem;margin:0;padding:.5rem var(--gutter);overflow:hidden;list-style:none}
@A .px-inv li{flex:1 1 0;min-width:0;max-width:18rem;overflow:hidden;padding:.6rem 1rem .6rem 2.4rem;position:relative;background:var(--st-surface);box-shadow:0 -4px 0 0 var(--st-line),0 4px 0 0 var(--st-line),-4px 0 0 0 var(--st-line),4px 0 0 0 var(--st-line);color:var(--st-ink);font-family:var(--px-mono);font-size:.9375rem;font-weight:700;letter-spacing:.03em;line-height:1.3;text-overflow:ellipsis;text-transform:uppercase;white-space:nowrap}
@A .px-inv li::before{content:"";position:absolute;left:.7rem;top:50%;width:1.1rem;height:1.1rem;margin-top:-.55rem;background:var(--st-a3);clip-path:polygon(0 25%,25% 25%,25% 0,75% 0,75% 25%,100% 25%,100% 75%,75% 75%,75% 100%,25% 100%,25% 75%,0 75%)}
@A .px-inv li:nth-child(3n+2)::before{background:var(--st-a2)}
@A .px-inv li:nth-child(3n+3)::before{background:var(--st-a1)}
@A .points,@A .plans{gap:2rem}
@A .points .pt,@A .plans .plan{position:relative;min-height:0;padding:1.5rem 1.25rem;gap:.75rem;color:var(--st-ink);{{BOX}}}
@A .points .pt::before,@A .plans .plan::before{{{COIN}}}
@A .points .pt:nth-child(3n+2)::before,@A .plans .plan:nth-child(3n+2)::before{background:var(--st-a2)}
@A .points .pt:nth-child(3n+3)::before,@A .plans .plan:nth-child(3n+3)::before{background:var(--st-a3)}
@A .points .pt .idx{display:none}
@A .points .pt h3{font-size:1.25rem}
@A .points .pt p{margin:0;padding-top:0;color:var(--st-muted);font-size:1rem}
@A .plans .plan h3{color:var(--st-muted);font-size:1rem;text-shadow:none}
@A .plans .plan .price{font-family:var(--px-mono);font-size:2.75rem;font-weight:700;line-height:1.1;letter-spacing:0;text-shadow:3px 3px 0 #000}
@A .per{color:var(--st-muted);font-size:.9375rem}
@A .plans .plan p{margin-bottom:auto;color:var(--st-muted)}
@A .plans .plan .btn.ghost{margin-top:1rem}
@A .lp-head{position:relative;padding-top:clamp(3rem,6vw,5rem)}
@A .lp-head h1{font-size:clamp(1.875rem,1rem + 3.6vw,3.5rem)}
@A .lp-head .lede{font-size:1.125rem}
@A .lp-head .btn{margin-top:.5rem}
@A .lp-end{gap:1.5rem;align-items:stretch}
@A .lp-big{padding:clamp(1.5rem,4vw,2.5rem) 0;background:transparent;border-top:4px solid var(--st-line)}
@A .lp-big h2{font-size:clamp(1.75rem,1rem + 2.8vw,3rem)}
@A .lp-cta{background:transparent;padding:0}
@A .lp-cta .lpb{position:static;height:auto;padding:.65rem 1.75rem;background:var(--st-action);color:var(--st-on-action);font-size:1rem;text-align:center}
@A .lp-cta .lpb::after{display:none}
@A .lp-cta .ic{display:none}
@A .lp-art{display:none}
@A .lp-links{padding:1.25rem 0;background:transparent;border-top:4px solid var(--st-line)}
@A .lp-links nav a,@st .lp-foot nav a{color:var(--st-muted);font-family:var(--px-mono);font-size:.9375rem;font-weight:700;letter-spacing:.04em;text-transform:uppercase}
@A .lp-links nav a.on,@st .lp-foot nav a.on{color:var(--st-a1t)}
@A .lp-fine{color:var(--st-muted);font-family:var(--px-mono);font-size:.9375rem}
@media (max-width:819px){
@A{--px-h:62rem}
@A .px-hero{grid-template-columns:minmax(0,1fr);gap:2.5rem;min-height:0;padding:calc(40 * var(--pxu) + 1.5rem) 0 2.5rem}
@A .px-stage{padding-top:0}
@A .px-copy h1{max-width:none;font-size:clamp(1.75rem,8.4vw,2.5rem)}
@A .px-card{width:100%}
@A .px-inv{position:relative;top:auto;left:auto;right:auto;flex-wrap:wrap;margin:0 calc(var(--gutter) * -1);justify-content:flex-start}
}
`

const pixelShopCSS = `
@S>*{--rule:var(--st-line);--fm:var(--st-muted);--bn:transparent}
@S .ann{min-height:0;background:var(--st-a2);color:var(--st-on-a2)}
@S .ann p{font-family:var(--px-mono);font-size:.9375rem;font-weight:700;letter-spacing:.04em;text-transform:uppercase}
@S .sh{position:relative;z-index:2;background:var(--st-bg)}
@S .wm{font-family:var(--px-mono);font-size:1.0625rem;font-weight:700;letter-spacing:.03em;text-transform:uppercase;text-shadow:2px 2px 0 #000}
@S .bag b{background:var(--st-a1);color:var(--st-on-a1);border-radius:0}
@S .sp{padding:clamp(2.5rem,5vw,4rem) 0 2.5rem;align-items:flex-end;text-align:left}
@S .sp h1{font-size:clamp(1.875rem,1rem + 3.6vw,3.5rem)}
@S .sp .hd{max-width:calc(50% + 6rem)}
@S .sp .sub{max-width:32rem;margin-top:1rem;color:var(--st-muted);font-size:1.125rem;line-height:1.5}
@S .tbar{margin-bottom:1.5rem;min-height:0;gap:.75rem 1.5rem}
@S .tf{padding:.4rem .9rem;border:0;border-radius:0;background:var(--st-surface);box-shadow:0 -3px 0 0 var(--st-line),0 3px 0 0 var(--st-line),-3px 0 0 0 var(--st-line),3px 0 0 0 var(--st-line);font-family:var(--px-mono);font-size:.9375rem;letter-spacing:.03em;text-transform:uppercase}
@S .lb,@S .cnt{color:var(--st-muted);font-family:var(--px-mono);font-size:.9375rem}
@S .shelf{gap:2rem}
@S .product{justify-self:stretch;padding:1.25rem;overflow:visible;text-align:left;{{BOX}}}
@S .product>.plate{margin:0;aspect-ratio:16/10;border:0;border-radius:0;box-shadow:0 -4px 0 0 var(--st-line),0 4px 0 0 var(--st-line),-4px 0 0 0 var(--st-line),4px 0 0 0 var(--st-line);background:linear-gradient(180deg,var(--st-sky3) 0 62%,var(--st-grass) 62% 68%,var(--st-dirt1) 68%)}
@S .product:nth-child(3n+2)>.plate{background:linear-gradient(180deg,var(--st-sky2) 0 62%,var(--st-grass) 62% 68%,var(--st-dirt1) 68%)}
@S .product:nth-child(3n+3)>.plate{background:linear-gradient(180deg,var(--st-sky4) 0 62%,var(--st-grass) 62% 68%,var(--st-dirt1) 68%)}
@S .plate.pa svg{inset:4%;width:92%;height:92%}
@S .product>h3{margin:1.25rem 0 0;font-size:1.125rem;max-width:none}
@S .product>.t{display:block;margin:.35rem 0 0;color:var(--st-muted);font-size:1rem}
@S .product>.cost{margin:.75rem 0 0;font-family:var(--px-mono);font-size:1.5rem;font-weight:700;font-variant-numeric:tabular-nums;text-shadow:2px 2px 0 #000}
@S .product>footer{margin:1rem 0 0}
@S .product>footer .btn{width:auto;min-height:2.75rem;padding:.5rem 1.25rem}
@S .badge{background:var(--st-a3);color:var(--st-on-a3);border-radius:0;font-family:var(--px-mono);font-weight:700;letter-spacing:.04em;text-transform:uppercase}
@S .qa{background:var(--st-surface);color:var(--st-ink);border-radius:0;box-shadow:inset 0 0 0 3px var(--st-line)}
@S .pdx{gap:2.5rem;align-items:start;border:0;grid-template-columns:minmax(0,1.1fr) minmax(0,1fr);padding-top:2rem}
@S .gal{padding:0;border:0;gap:1rem}
@S .gal .plate.pa{border:0;border-radius:0;box-shadow:0 -4px 0 0 var(--st-line),0 4px 0 0 var(--st-line),-4px 0 0 0 var(--st-line),4px 0 0 0 var(--st-line);background:linear-gradient(180deg,var(--st-sky3) 0 62%,var(--st-grass) 62% 68%,var(--st-dirt1) 68%)}
@S .gal .main{border-radius:0;aspect-ratio:4/3}
@S .info{padding:0 0 0 2rem;border:0;border-left:4px solid var(--st-a2);gap:1rem;background:transparent}
@S .info h1{font-size:clamp(1.75rem,1rem + 2.6vw,3rem);line-height:1.15}
@S .info .eyb{color:var(--st-muted);font-family:var(--px-mono);font-size:.9375rem;letter-spacing:.03em;text-transform:none}
@S .pdx .cost{font-family:var(--px-mono);font-size:2rem;font-weight:700;font-variant-numeric:tabular-nums;text-shadow:2px 2px 0 #000}
@S .pill span{border:0;border-radius:0;box-shadow:inset 0 0 0 3px var(--st-line);color:var(--st-ink);font-family:var(--px-mono);font-size:.9375rem}
@S .pill:has(input:checked) span{background:var(--st-a1);color:var(--st-on-a1);box-shadow:inset 0 0 0 3px var(--st-ink)}
@S .qty,@S .lq{border:0;border-radius:0;background:transparent;box-shadow:inset 0 0 0 3px var(--st-line)}
@S .buyrow .btn{min-height:3.25rem}
@S .btn.now{background:var(--st-action);color:var(--st-on-action)}
@S .dv,@S .accs,@S .acc{border-color:var(--st-line)}
@S .acc p{color:var(--st-muted)}
@S .cartx{gap:1.5rem}
@S .lines{border-top:4px solid var(--st-a2);padding:0}
@S .th{border-bottom-color:var(--st-line);color:var(--st-muted);font-family:var(--px-mono);font-size:.9375rem;letter-spacing:.03em;text-transform:uppercase}
@S .line{border-color:var(--st-line)}
@S .line .plate{border-radius:0;background:linear-gradient(180deg,var(--st-sky3) 0 62%,var(--st-grass) 62% 68%,var(--st-dirt1) 68%)}
@S .sumpanel{position:static;align-self:start;justify-self:stretch;width:auto;padding:1.5rem;border:0;border-top:4px solid var(--st-a1);background:var(--st-surface);text-align:left}
@S .sumtot{justify-content:space-between}
@S .sumtot span,@S .sumtot b{font-family:var(--px-mono);font-size:1.375rem;font-weight:700}
@S .note{color:var(--st-muted)}
@S .rel h2{font-size:1.5rem}
@S .rc .plate{border-radius:0;background:linear-gradient(180deg,var(--st-sky2) 0 62%,var(--st-grass) 62% 68%,var(--st-dirt1) 68%)}
@S .sf{width:calc(100% - 2*var(--gutter));max-width:75rem;margin:4rem auto 0;padding:0 0 2rem;background:transparent;color:var(--st-ink)}
@S .fg{border-top:4px solid var(--st-line);padding:2rem 0;gap:2rem}
@S .fh{font-family:var(--px-mono);font-size:.9375rem;font-weight:700;letter-spacing:.04em;text-transform:uppercase}
@S .fc,@S .fs,@S .fsub{color:var(--st-muted)}
@S .fs{border-top-color:var(--st-line)}
@S .nlf{border:0;border-radius:0;color:var(--st-muted);background:transparent;box-shadow:inset 0 0 0 3px var(--st-line)}
@S .nl,@S .nlf{letter-spacing:0;text-transform:none}
@media (max-width:819px){@S .sp{padding-top:calc(40 * var(--pxu) + 1.5rem)}@S .sp .hd{max-width:none}}
@media (max-width:640px){@S .pdx{grid-template-columns:minmax(0,1fr)}@S .info{padding-left:0;border-left:0}}
`

const pixelCountdownCSS = `
@C{--cd-pad:clamp(1.25rem,4vw,2rem)}
@C .cd-dots{display:none}
@C .cd-ebar{position:relative;z-index:2;margin:0;padding:.75rem var(--cd-pad)}
@C .cd-mono span{color:var(--st-ink);font-family:var(--px-mono);font-size:1.0625rem;font-weight:700;letter-spacing:.03em;text-transform:uppercase;text-shadow:2px 2px 0 #000}
@C .cd-ebar .btn,@C .btn.lg{min-height:2.75rem;padding:.5rem 1.25rem;font-size:.9375rem}
@C .px-cd{position:relative;display:grid;grid-template-columns:minmax(0,1.1fr) minmax(0,1fr);gap:2rem;align-items:center;max-width:75rem;min-height:calc(var(--px-h) - 4.5rem - 1rem);margin:0 auto;padding:0 var(--cd-pad) 3rem}
@C .px-cd .px-copy{display:flex;flex-direction:column;align-items:flex-start;gap:1.5rem}
@C .px-cd h1.display,@C .px-cd h1.display.plain{max-width:100%;margin:0;font-size:clamp(2rem,4.6vw,4rem);font-weight:700;letter-spacing:.02em;line-height:1.2;text-transform:uppercase}
@C .px-cd h1 .nm.j{margin:0;font-size:.5em;font-style:normal;font-weight:700}
@C .px-cd .lede,@C .lede{margin:0;color:var(--st-ink);font-size:1.0625rem;font-style:normal;line-height:1.55}
@C .px-badge,@A .px-badge{display:inline-flex;align-items:center;margin:0;padding:.3rem .75rem;background:var(--st-a1);color:var(--st-on-a1);font-family:var(--px-mono);font-size:.9375rem;font-weight:700;line-height:1.4;letter-spacing:.03em;text-transform:none;box-shadow:0 -3px 0 0 var(--st-ink),0 3px 0 0 var(--st-ink),-3px 0 0 0 var(--st-ink),3px 0 0 0 var(--st-ink);margin:3px}
@C .cd-begin{min-height:3rem;padding:.6rem 1.5rem}
@C .px-stage{align-self:start;padding-top:3rem}
@C .px-card{width:min(100%,27rem)}
@C .px-card .cd-date{margin:0}
@C .px-card .clk{gap:1rem}
@C .clock{max-width:none;padding:0;border:0;gap:0}
@C .clock>div{padding:0 .6rem}
@C .clock>div:first-child{padding-left:0}
@C .clock>div+div::before{top:.25rem;bottom:.25rem;height:auto;width:4px;background:var(--st-line)}
@C .clock b{font-family:var(--px-mono);font-size:clamp(1.75rem,3.4vw,2.75rem);font-weight:700;letter-spacing:0;text-shadow:3px 3px 0 #000}
@C .clock span{margin-top:.5rem;color:var(--st-muted);font-family:var(--px-mono);font-size:.875rem;letter-spacing:.03em;text-transform:uppercase}
@C .when{color:var(--st-muted);font-family:var(--px-mono);font-size:.9375rem;font-style:normal}
@C .cd-ch{display:grid;grid-template-columns:minmax(0,15rem) minmax(0,1fr);gap:1.5rem 3rem;width:calc(100% - 2*var(--cd-pad));max-width:75rem;margin:2rem auto 0;padding:2.5rem 0;border:0;border-top:4px solid var(--st-line);background:transparent}
@C .cd-side .lbl{display:none}
@C .cd-side h2,@C .cd h1.cd-t{font-size:clamp(1.5rem,3vw,2.25rem);line-height:1.2;text-transform:uppercase}
@C .cd-side .lbl:last-child{display:block;color:var(--st-muted);font-family:var(--px-mono);font-size:.9375rem;letter-spacing:.03em;text-transform:none}
@C .sched .t{color:var(--st-a2t);font-family:var(--px-mono);font-size:1.0625rem;font-weight:700;letter-spacing:.03em;text-transform:none}
@C .sched .rt b{font-family:var(--px-mono);font-size:1.125rem;font-weight:700}
@C .sched .rt small{color:var(--st-muted);font-size:1rem;font-style:normal}
@C .sched .meta{color:var(--st-muted);font-size:.9375rem;letter-spacing:0;text-transform:none}
@C .row{border-color:var(--st-line)}
@C .cd-sign{margin-top:3rem;border-top:4px solid var(--st-line)}
@C .cd-sign b{font-family:var(--px-mono);font-size:1.5rem;font-style:normal;font-weight:700;letter-spacing:.02em;text-transform:uppercase}
@C .cd-sign span,@C .cd-foot{color:var(--st-muted);font-family:var(--px-mono);font-size:.9375rem;letter-spacing:.03em;text-transform:none}
@C .cd-foot{width:calc(100% - 2*var(--cd-pad));max-width:75rem}
@C .inp{border:0;border-radius:0;background:var(--st-bg);color:var(--st-ink);box-shadow:inset 0 0 0 3px var(--st-line)}
@C .fld .lbl{color:var(--st-ink);font-family:var(--px-mono);font-size:.9375rem;letter-spacing:.04em;text-transform:uppercase}
@C .cd-choice{border:0;border-radius:0;background:transparent;box-shadow:inset 0 0 0 3px var(--st-line)}
@C .cd-choice[aria-pressed=true]{box-shadow:inset 0 0 0 3px var(--st-a1),4px 4px 0 0 var(--st-a1)}
@media (max-width:819px){
@C .px-scene:not(.s){top:7rem}
@C .px-cd{grid-template-columns:minmax(0,1fr);min-height:0;padding-top:calc(40 * var(--pxu) + 1.5rem)}
@C .px-cd h1.display,@C .px-cd h1.display.plain{font-size:clamp(1.75rem,8vw,2.5rem)}
@C .cd-ch{grid-template-columns:minmax(0,1fr);padding:1.5rem 0}
@C .clock>div{padding:0 .35rem}
}
`

const pixelContentCSS = `
@A>.tb{position:relative;z-index:2;margin:0;padding:.75rem var(--gutter);border-radius:0;height:auto;mask:none;animation:none}
@A .sq,@A .ctl.srch,@A .idx .ctl{border:0;border-radius:0;background:transparent;color:var(--st-ink);font-family:var(--px-mono);font-size:.9375rem;box-shadow:inset 0 0 0 3px var(--st-line)}
@A .px-bh,@A .px-pfh,@A .px-gh{display:flex;flex-direction:column;align-items:flex-start;gap:1.25rem;padding:clamp(2.5rem,5vw,4rem) 0 2.5rem}
@A .px-bh>*,@A .px-pfh>*,@A .px-gh>*{max-width:calc(50% + 6rem)}
@A .px-gh h1{margin:0;font-size:clamp(1.875rem,1rem + 3.6vw,3.5rem)}
@A .px-gh .sub{margin:0;max-width:34rem;font-size:1.125rem}
@A .bp .bh h1,@A .bp .bh .lede{display:block;margin:0;font-family:var(--px-mono)}
@A .bp .bh h1{font-size:clamp(1.875rem,1rem + 3.6vw,3.5rem)}
@A .bp .bh .lede{max-width:34rem;color:var(--st-muted);font-family:var(--font);font-size:1.125rem;font-weight:400;line-height:1.6;text-transform:none;text-shadow:none}
@A .bp .acts-row .btn{border-radius:0}
@A .bp .fr{margin-top:2rem;padding:1.5rem 0;gap:1.5rem;border:0;border-block:4px solid var(--st-line);background:transparent}
@A .bp .fr .pl,@A .bp .cards .pl,@A .bp .ar>.pl{border:0;border-radius:0;box-shadow:0 -4px 0 0 var(--st-line),0 4px 0 0 var(--st-line),-4px 0 0 0 var(--st-line),4px 0 0 0 var(--st-line)}
@A .bp .fr .ft{padding-top:1rem;border-top:0;font-family:var(--font)}
@A .bp .fr h2{max-width:none;font-size:clamp(1.25rem,2.2vw,1.75rem)}
@A .bp .fr .deck{max-width:24rem;color:var(--st-muted);font-size:1.0625rem}
@A .mr{color:var(--st-muted);font-family:var(--px-mono);font-size:.9375rem}
@A .bp .stat{border-bottom-color:var(--st-line);color:var(--st-muted);font-family:var(--px-mono);font-size:.9375rem;letter-spacing:.03em;text-transform:none}
@A .bp .stat b{color:var(--st-ink);font-weight:700}
@A .bp .idx{margin-top:3rem}
@A .bp .cards{margin-top:1.5rem;gap:2rem}
@A .bp .story{padding:0 0 1rem;border:0;border-bottom:4px solid var(--st-line);background:transparent}
@A .bp .story :is(h2,h3){max-width:none;margin-top:1rem;font-family:var(--px-mono);font-size:1.125rem}
@A .bp .story .deck{color:var(--st-muted)}
@A .bp .pl,@A .tile .pl,@A .hero-plate{background:linear-gradient(180deg,var(--st-sky3) 0 62%,var(--st-grass) 62% 68%,var(--st-dirt1) 68%)}
@A .bp .story:nth-child(3n+2) .pl,@A .tile:nth-child(3n+2) .pl{background:linear-gradient(180deg,var(--st-sky2) 0 62%,var(--st-grass) 62% 68%,var(--st-dirt1) 68%)}
@A .bp .story:nth-child(3n+3) .pl,@A .tile:nth-child(3n+3) .pl{background:linear-gradient(180deg,var(--st-sky4) 0 62%,var(--st-grass) 62% 68%,var(--st-dirt1) 68%)}
@A .pl>*,@A .pl svg{mix-blend-mode:soft-light}
@A .bp .bf{margin:4rem 0 0;padding:2rem 0 0;border-top:4px solid var(--st-line);background:transparent;color:var(--st-muted)}
@A .bp .bf>span{color:var(--st-ink);font-weight:700}
@A .bp .toc{height:auto;margin:1.5rem 0 0;padding:.5rem 1rem;border:0;border-radius:0;background:transparent;font-family:var(--px-mono);font-size:.9375rem;color:var(--st-muted);box-shadow:inset 0 0 0 3px var(--st-line)}
@A .bp .ar{padding:2rem 0;margin-top:1.5rem;border:0;border-top:4px solid var(--st-line);background:transparent}
@A .bp .ah{align-items:flex-start;text-align:left}
@A .bp .ah h1{font-family:var(--px-mono);font-size:clamp(1.75rem,1rem + 2.8vw,3rem);line-height:1.2}
@A .bp .copy,@A .bp .thr{font-family:var(--font)}
@A .bp .copy p{color:var(--st-ink);font-size:1.125rem;line-height:1.65}
@A .copy .note{font-style:normal;color:var(--st-muted)}
@A .bp .copy h2{font-family:var(--px-mono)}
@A .copy .eyb{color:var(--st-muted);font-family:var(--px-mono);font-size:.9375rem;letter-spacing:.03em;text-transform:none}
@A .bp .side dt{font-weight:700}
@A .bp .side dd{color:var(--st-muted)}
@A .bp .side>div,@A .thread.thr{border-color:var(--st-line)}
@A .bp .acts-row.thr{margin-top:1.5rem}
@A .ps h1.display{font-size:clamp(1.875rem,1rem + 3.6vw,3.5rem);line-height:1.2}
@A .ps .pfd{display:flex;flex-wrap:wrap;align-items:center;justify-content:flex-start;gap:1.5rem 2rem;margin-top:0}
@A .ps .cnt{max-width:34rem;color:var(--st-muted);font-size:1.125rem;line-height:1.5}
@A .ps .work{margin-top:2.5rem;gap:2rem}
@A .ps .tile{padding:1.25rem;{{BOX}}}
@A .ps .tile .pl{border:0;border-radius:0;box-shadow:0 -4px 0 0 var(--st-line),0 4px 0 0 var(--st-line),-4px 0 0 0 var(--st-line),4px 0 0 0 var(--st-line)}
@A .ps .tile h2{margin-top:1.25rem;font-size:1.125rem}
@A .ps .tile p{max-width:none;color:var(--st-muted)}
@A .ps .tile .stamp{margin-top:.5rem;color:var(--st-a1t);font-family:var(--px-mono);font-weight:700;font-variant-numeric:tabular-nums}
@A .ps[data-dark] .pl{border-color:var(--st-line)}
@A .tags li{border-radius:0;border:0;background:transparent;color:var(--st-muted);padding:.15rem .7rem;font-family:var(--px-mono);font-size:.9375rem;box-shadow:inset 0 0 0 3px var(--st-line)}
@A .facts{padding:1.5rem 0;border:0;border-top:4px solid var(--st-line);background:transparent}
@A .facts>div{border-bottom:3px solid var(--st-line)}
@A .facts dt{color:var(--st-muted)}
@A .pff{margin:4rem 0 0;padding:2rem 0 0;border-top:4px solid var(--st-line);background:transparent;color:var(--st-ink)}
@A .pff .fw text{fill:var(--st-muted);font-family:var(--px-mono);opacity:.22}
@A .pff a,@A .pff .fl span{color:var(--st-muted)}
@A .pff a:hover{color:var(--st-ink)}
@A .wd{border:0;border-radius:0;background:var(--st-bg);color:var(--st-ink);box-shadow:0 -4px 0 0 var(--st-line),0 4px 0 0 var(--st-line),-4px 0 0 0 var(--st-line),4px 0 0 0 var(--st-line)}
@media (max-width:819px){
@A .px-bh,@A .px-pfh,@A .px-gh{padding-top:calc(40 * var(--pxu) + 1.5rem)}
@A .px-bh>*,@A .px-pfh>*,@A .px-gh>*{max-width:none}
}
`

const pixelGameCSS = `
@A .gm{gap:2rem}
@A .board{padding:0;gap:.75rem}
@A .cell{border:0;border-radius:0;background:var(--st-surface);box-shadow:inset 0 0 0 4px var(--st-line)}
@A .cell.lit{background:var(--st-a3);box-shadow:inset 0 0 0 4px var(--st-ink),inset -8px -8px 0 0 rgba(0,0,0,.3)}
@A .gm .ctl{padding:1.25rem 0 0;border:0;border-top:4px solid var(--st-line);background:transparent}
@A .hud .big{font-family:var(--px-mono);font-size:1.75rem;font-weight:700;letter-spacing:0;text-shadow:3px 3px 0 #000}
@A .rank{color:var(--st-a1t);font-family:var(--px-mono)}
@A .bar{height:1rem;border:0;border-radius:0;background:transparent;box-shadow:inset 0 0 0 4px var(--st-line)}
@A .bar i{border-radius:0;background:var(--st-a2)}
@A .gcard p{color:var(--st-muted)}
@A .ph h1{font-size:clamp(1.875rem,1rem + 3.6vw,3.5rem)}
@A .ph .eyb,@A .ph .sub{color:var(--st-muted)}
`

// pixelInnerCSS is the night a page without an opening banner keeps: four steps of sky behind its heading, a moon, a strip of grass at the
// horizon. The pages that draw a banner of their own (every opening) are left alone.
const pixelInnerCSS = `
@A:not(:has(.px-scene))::before{content:"";position:absolute;z-index:-1;top:0;left:0;right:0;height:calc(28 * var(--pxu));border-bottom:calc(2 * var(--pxu)) solid var(--st-grass);background:linear-gradient(180deg,var(--st-sky1) 0 30%,var(--st-sky2) 30% 55%,var(--st-sky3) 55% 78%,var(--st-sky4) 78%);pointer-events:none}
@A:not(:has(.px-scene))::after{content:"";position:absolute;z-index:-1;top:calc(3 * var(--pxu));left:calc(50% + 24rem);width:calc(10 * var(--pxu));height:calc(10 * var(--pxu));background:var(--st-moon);clip-path:polygon(30% 0,70% 0,70% 10%,90% 10%,90% 30%,100% 30%,100% 70%,90% 70%,90% 90%,70% 90%,70% 100%,30% 100%,30% 90%,10% 90%,10% 70%,0 70%,0 30%,10% 30%,10% 10%,30% 10%);opacity:.9;pointer-events:none}
@media (max-width:819px){
@A:not(:has(.px-scene))::after{left:auto;right:1rem}
}
`
