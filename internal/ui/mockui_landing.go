package ui

import (
	"fmt"
	"math"
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

type landingFlavour string

const (
	flavourSmooth  landingFlavour = "smooth"
	flavourNeon    landingFlavour = "neon"
	flavourMinimal landingFlavour = "minimal"
	flavourCute    landingFlavour = "cute"
)

func hslSaturation(hex string) float64 {
	r, g, b := rgb(hex)
	hi, lo := max(r, g, b)/255, min(r, g, b)/255
	if hi == lo {
		return 0
	}
	l := (hi + lo) / 2
	if l > .5 {
		return (hi - lo) / (2 - hi - lo)
	}
	return (hi - lo) / (hi + lo)
}

// landingFlavourOf picks which real site the page borrows from: the mood decides, the page's own
// brightness and the primary's saturation break the ties. Only spec fields are read.
func landingFlavourOf(spec rolecontext.MockUISpec) landingFlavour {
	th := safeTheme(spec.Theme)
	dark := readableOn(th.Background) == "#ffffff"
	sat := hslSaturation(th.Primary)
	mood := strings.ToLower(strings.TrimSpace(spec.Mood))
	loud := mood == "techy" || mood == "bold" || mood == "festive" || mood == "playful"
	if dark {
		if loud && sat >= .70 {
			return flavourNeon
		}
		return flavourMinimal
	}
	switch mood {
	case "techy", "dark":
		return flavourMinimal
	case "bold":
		if sat >= .60 {
			return flavourNeon
		}
		return flavourMinimal
	case "playful", "festive":
		return flavourCute
	case "warm":
		if sat >= .45 {
			return flavourCute
		}
	}
	return flavourSmooth
}

// fitOn moves fg toward `toward` until it reads at `ratio`:1 on ground.
func fitOn(fg, ground, toward string, ratio float64) string {
	for i := 0; i <= 20; i++ {
		if c := mix(fg, toward, float64(i)/20); rolecontext.Contrast(c, ground) >= ratio {
			return c
		}
	}
	return toward
}

// tintFor returns a flat tint that still carries text at 4.5:1.
func tintFor(tint, text, bg string) string {
	for i := 0; i <= 20; i++ {
		if c := mix(tint, bg, float64(i)/20); rolecontext.Contrast(text, c) >= 4.5 {
			return c
		}
	}
	return bg
}

func hslOf(hex string) (h, s, l float64) {
	r, g, b := rgb(hex)
	r, g, b = r/255, g/255, b/255
	hi, lo := max(r, g, b), min(r, g, b)
	l = (hi + lo) / 2
	if hi == lo {
		return 0, 0, l
	}
	d := hi - lo
	if l > .5 {
		s = d / (2 - hi - lo)
	} else {
		s = d / (hi + lo)
	}
	switch hi {
	case r:
		h = (g - b) / d
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	return h / 6, s, l
}

func hexOfHSL(h, s, l float64) string {
	q := l * (1 + s)
	if l >= .5 {
		q = l + s - l*s
	}
	p := 2*l - q
	channel := func(t float64) int {
		t = t - math.Floor(t)
		v := p
		switch {
		case t < 1.0/6:
			v = p + (q-p)*6*t
		case t < .5:
			v = q
		case t < 2.0/3:
			v = p + (q-p)*(2.0/3-t)*6
		}
		return int(math.Round(v * 255))
	}
	return fmt.Sprintf("#%02x%02x%02x", channel(h+1.0/3), channel(h), channel(h-1.0/3))
}

// rampTint is the flat tile colour of a hue: its own hue at a capped saturation, `step` of lightness away from the page,
// which is how the reference's three mint tiles step (92, 86 and 77% lightness on a 99% page).
func rampTint(hue, bg string, step, satCap float64) string {
	h, s, _ := hslOf(hue)
	_, _, lb := hslOf(bg)
	l := lb - step
	if lb < .5 {
		l = lb + step*1.1
	}
	return hexOfHSL(h, min(s, satCap), min(max(l, 0), 1))
}

// landingVars are the calm landing's own tokens: contrast-safe text colours, a ramp of tints of the primary and a plate colour.
func (c *mockCtx) landingVars() string {
	th := c.th
	v := fmt.Sprintf(`--lm:%s;--lp:%s;--lg:%s`,
		fitOn(th.Muted, th.Background, th.Text, 4.5), fitOn(th.Primary, th.Background, th.Text, 4.5), fitOn(th.Primary, th.Background, th.Text, 3))
	v += fmt.Sprintf(`;--t1:%s;--t2:%s;--t3:%s;--plate:%s`,
		tintFor(rampTint(th.Primary, th.Background, .06, .5), th.Text, th.Background),
		tintFor(rampTint(th.Primary, th.Background, .12, .45), th.Text, th.Background),
		tintFor(rampTint(th.Primary, th.Background, .21, .4), th.Text, th.Background),
		tintFor(rampTint(th.Secondary, th.Background, .22, .3), th.Text, th.Background))
	if c.design.Brand && c.spec.Font == "serif" {
		v += `;--fb:` + fontStacks["sans"]
	} else {
		v += `;--fb:var(--font)`
	}
	return v
}

// landingPage draws the calm landing: the one landing flavour that no website template stands in for.
func (c *mockCtx) landingPage() (css, body string) {
	fl := flavourSmooth
	css = plateCSS + landingBaseCSS + strings.ReplaceAll(landingSmoothCSS, "@fl", `.app[data-fl="`+string(fl)+`"]`) +
		`.app[data-fl="` + string(fl) + `"]{` + c.landingVars() + `}`
	body = fmt.Sprintf(`<div class="app" data-fl="%s"><header class="tb lp-tb" data-k="topbar">%s<nav aria-label="Screens">%s</nav>%s</header><main class="mn lp-mn">%s</main><footer class="mn lp-fw" data-k="footer"><div class="page lp-foot">%s</div></footer></div>`,
		fl, c.brandMark(), c.nav(""), c.landingNext(), c.landingMain(), c.landingFoot())
	return css, body
}

// landingNext is the nav's action: a quiet link to the next screen, never the screen's primary action.
func (c *mockCtx) landingNext() string {
	if !c.hasNext() {
		return ""
	}
	return `<div class="tbr">` + c.nextTo("link lp-next", false) + `</div>`
}

func (c *mockCtx) nextTo(class string, arrow bool) string {
	if !c.hasNext() {
		return ""
	}
	n := c.spec.Screens[c.idx+1]
	icon := ""
	if arrow {
		icon = iconArrow
	}
	return fmt.Sprintf(`<a class="%s" href="%s" data-screen="%s">%s%s</a>`, class, esc(c.screenURL(n.ID)), esc(n.ID), esc(n.Name), icon)
}

func (c *mockCtx) hasNext() bool { return c.idx+1 < len(c.spec.Screens) }

// closingBand reports whether the page ends in the headline and action again: only on the first
// screen and only when there are at least three things to have scrolled past.
func (c *mockCtx) closingBand() bool { return c.idx == 0 && len(c.scr.Items) >= 3 }

func (c *mockCtx) landingMain() string {
	s := c.scr
	plans := pricedCount(s.Items) >= 2
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="page lp" data-layout="landing" data-flavour="%s">`, flavourSmooth)
	if c.idx == 0 {
		b.WriteString(c.smoothHero())
		if len(s.Items) > 0 {
			b.WriteString(lpStrip(s.Items))
		}
	} else {
		b.WriteString(c.landingHead(!plans))
	}
	switch {
	case plans:
		fmt.Fprintf(&b, `<div class="plans" data-k="plans" style="%s">`, gridStyle(len(s.Items), 1))
		for _, it := range s.Items {
			fmt.Fprintf(&b, `<article class="plan row-toggle"><h3>%s</h3>%s%s%s</article>`, esc(it.Title), priceTag(it, ""), pText(it.Text, ""), ghostIf(s.Cta))
		}
		b.WriteString(`</div>`)
	case len(s.Items) > 0:
		b.WriteString(c.landingPoints())
	}
	b.WriteString(`</div>`)
	return b.String()
}

func (c *mockCtx) eyebrowTag() string {
	if c.scr.Eyebrow == "" {
		return ""
	}
	return `<span class="lp-tag">` + esc(c.scr.Eyebrow) + `</span>`
}

// landingHead opens every screen after the first: a heading, its line and, when it is not a
// price list, the one action.
func (c *mockCtx) landingHead(withCta bool) string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="lp-head" data-k="header">` + c.eyebrowTag())
	fmt.Fprintf(&b, `<h1>%s</h1>`, esc(s.Headline))
	b.WriteString(pText(s.Tagline, "lede"))
	if withCta {
		b.WriteString(c.ctaButton("lg"))
	}
	b.WriteString(`</header>`)
	return b.String()
}

func lpStrip(items []rolecontext.MockItem) string {
	var b strings.Builder
	b.WriteString(`<ul class="lp-strip" data-k="strip">`)
	for _, it := range items[:min(len(items), 8)] {
		fmt.Fprintf(&b, `<li>%s</li>`, esc(it.Title))
	}
	b.WriteString(`</ul>`)
	return b.String()
}

func (c *mockCtx) landingPoints() string {
	s := c.scr
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="points" data-k="points" style="%s">`, gridStyle(len(s.Items), 1))
	for i, it := range s.Items {
		fmt.Fprintf(&b, `<article class="pt row-toggle"><span class="idx num">%02d</span><h3>%s</h3>%s</article>`, i+1, esc(it.Title), pText(it.Text, ""))
	}
	b.WriteString(`</div>`)
	return b.String()
}

func (c *mockCtx) landingFoot() string {
	nav := `<nav aria-label="All screens">` + c.nav("") + `</nav>`
	fine := ""
	if c.spec.Brand != "" {
		fine = `<p class="lp-fine">© ` + esc(c.spec.Brand) + `</p>`
	}
	if c.closingBand() {
		return c.smoothEnd(nav, fine)
	}
	return `<div class="lp-links">` + c.brandMark() + nav + `</div>` + fine
}

// closingCta is the first screen's action said again at the foot of the page. It is not a .btn:
// the screen still has exactly one primary button, the one in the hero.
func (c *mockCtx) closingCta() string {
	if c.scr.Cta == "" {
		return ""
	}
	return fmt.Sprintf(`<button type="button" class="lpb">%s</button>`, esc(c.scr.Cta))
}
