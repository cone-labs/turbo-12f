package ui

import (
	"fmt"
	"strings"
)

func svgBox(vb, body string) string {
	return `<svg viewBox="` + vb + `" preserveAspectRatio="xMidYMid meet" aria-hidden="true">` + body + `</svg>`
}

func lpMark(i int) string {
	var shape string
	switch i % 4 {
	case 0:
		shape = `<circle cx="14" cy="14" r="10"/><circle cx="14" cy="14" r="4"/>`
	case 1:
		shape = `<rect x="4" y="4" width="20" height="20" rx="4"/><path d="M4 12h20"/>`
	case 2:
		shape = `<path d="M14 4l11 20H3z"/>`
	default:
		shape = `<path d="M14 3l10 6v10l-10 6-10-6V9z"/>`
	}
	return `<svg viewBox="0 0 28 28" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round" aria-hidden="true">` + shape + `</svg>`
}

// lpInvertedWindow is the black app window on the light page (white on a dark one); three layouts so a row of them does not repeat.
func lpInvertedWindow(variant int) string {
	dim := `style="fill:var(--bg);opacity:.16"`
	faint := `style="fill:var(--bg);opacity:.08"`
	body := `<rect x="22" y="14" width="196" height="120" rx="8" style="fill:var(--text)"/>`
	switch variant % 3 {
	case 0:
		body += `<rect x="22" y="14" width="40" height="120" ` + faint + `/>` +
			`<rect x="32" y="30" width="22" height="5" rx="2.5" style="fill:var(--primary)"/><rect x="32" y="42" width="22" height="5" rx="2.5" ` + dim + `/><rect x="32" y="54" width="22" height="5" rx="2.5" ` + dim + `/>` +
			`<circle cx="80" cy="34" r="6" ` + dim + `/><rect x="92" y="31" width="90" height="6" rx="3" ` + dim + `/>` +
			`<rect x="74" y="50" width="130" height="22" rx="6" ` + faint + `/><rect x="84" y="58" width="60" height="6" rx="3" ` + dim + `/>` +
			`<rect x="164" y="92" width="40" height="12" rx="6" style="fill:var(--primary)"/>`
	case 1:
		body += `<rect x="22" y="14" width="196" height="22" ` + faint + `/><circle cx="36" cy="25" r="4" style="fill:var(--primary)"/><rect x="48" y="23" width="54" height="4" rx="2" ` + dim + `/>`
		for i := range 4 {
			y := 48 + i*18
			body += fmt.Sprintf(`<circle cx="38" cy="%d" r="4" `+dim+`/><rect x="52" y="%d" width="%d" height="5" rx="2.5" `+dim+`/><rect x="170" y="%d" width="34" height="8" rx="4" `+faint+`/>`, y+3, y, 90+(i%2)*30, y)
		}
	default:
		body += `<rect x="36" y="26" width="64" height="10" rx="5" ` + dim + `/>`
		for i := range 3 {
			x := 36 + i*62
			body += fmt.Sprintf(`<rect x="%d" y="48" width="54" height="70" rx="6" `+faint+`/><rect x="%d" y="56" width="30" height="5" rx="2.5" `+dim+`/><rect x="%d" y="68" width="38" height="4" rx="2" `+dim+`/><rect x="%d" y="100" width="22" height="8" rx="4" style="fill:var(--primary);opacity:%s"/>`, x, x+8, x+8, x+8, []string{"1", ".6", ".35"}[i])
		}
	}
	return svgBox("0 0 240 120", body)
}

// ---------- smooth ----------

func (c *mockCtx) smoothHero() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="lp-hero" data-k="hero"><div class="lp-hl"><div class="lp-tile">` + c.eyebrowTag())
	fmt.Fprintf(&b, `<h1 class="display">%s</h1>%s</div>`, esc(s.Headline), pText(s.Tagline, "lede"))
	if s.Cta != "" {
		b.WriteString(`<div class="lp-cta">` + c.ctaButton("lg") + iconArrow + `</div>`)
	}
	b.WriteString(`</div>` + smoothPlate() + `</header>`)
	return b.String()
}

func smoothPlate() string {
	card := func(body string) string {
		return svgBox("0 0 90 110", `<rect width="90" height="110" rx="6" style="fill:var(--surface)"/>`+body)
	}
	cards := []string{
		card(`<circle cx="45" cy="40" r="12" style="fill:var(--text);opacity:.14"/><rect x="25" y="60" width="40" height="5" rx="2.5" style="fill:var(--text);opacity:.7"/>` +
			`<rect x="19" y="74" width="52" height="11" rx="5.5" style="fill:var(--primary);opacity:.3"/><rect x="29" y="78" width="32" height="3" rx="1.5" style="fill:var(--text);opacity:.6"/>`),
		card(`<rect x="10" y="14" width="42" height="5" rx="2.5" style="fill:var(--text);opacity:.7"/><rect x="10" y="26" width="28" height="8" rx="4" style="fill:var(--text);opacity:.08"/><rect x="42" y="26" width="24" height="8" rx="4" style="fill:var(--text);opacity:.08"/>` +
			`<rect x="10" y="42" width="70" height="13" rx="3" style="fill:none;stroke:var(--line)"/><rect x="10" y="60" width="70" height="13" rx="3" style="fill:none;stroke:var(--line)"/><rect x="46" y="86" width="34" height="11" rx="3" style="fill:var(--text);opacity:.16"/>`),
		card(`<rect x="10" y="14" width="40" height="8" rx="4" style="fill:var(--text);opacity:.7"/><rect x="56" y="15" width="22" height="6" rx="3" style="fill:var(--primary);opacity:.3"/>` +
			`<path d="M10 70C24 64 32 76 46 64S66 54 80 48" style="fill:none;stroke:var(--primary);stroke-width:1.5;stroke-linecap:round"/><path d="M10 88C26 84 38 92 52 82S68 76 80 72" style="fill:none;stroke:var(--secondary);stroke-width:1.5;stroke-linecap:round"/><path d="M10 100h70" style="fill:none;stroke:var(--line)"/>`),
	}
	var b strings.Builder
	b.WriteString(`<div class="lp-plate" aria-hidden="true"><div class="lp-cards">`)
	for _, svg := range cards {
		fmt.Fprintf(&b, `<div class="lp-card">%s</div>`, svg)
	}
	b.WriteString(`</div></div>`)
	return b.String()
}

func (c *mockCtx) smoothEnd(nav, fine string) string {
	s := c.scr
	var lines strings.Builder
	for i := range 6 {
		y := 62 + i*6
		fmt.Fprintf(&lines, `<path d="M0 %d C50 %d 70 %d 160 %d" style="fill:none;stroke:var(--text);stroke-width:1.2"/>`, y, y, y-48, y-48)
	}
	cta := ""
	if s.Cta != "" {
		cta = `<div class="lp-cta">` + c.closingCta() + iconArrow + `</div>`
	}
	return `<div class="lp-end" data-k="closing"><div class="lp-el"><div class="lp-big"><h2>` + esc(s.Headline) + `</h2></div>` + cta + `</div>` +
		`<div class="lp-er"><div class="lp-art" aria-hidden="true">` + strings.Replace(svgBox("0 0 160 80", lines.String()), "meet", "slice", 1) + `</div><div class="lp-links">` + c.brandMark() + nav + `</div></div></div>` + fine
}

// ---------- neon ----------

func (c *mockCtx) neonHero() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="lp-plate lp-hero" data-k="hero">` + c.eyebrowTag())
	fmt.Fprintf(&b, `<h1 class="display">%s</h1>%s`, esc(s.Headline), pText(s.Tagline, "lede"))
	if s.Cta != "" {
		b.WriteString(`<div class="acts-row">` + c.ctaButton("lg") + `</div>`)
	}
	b.WriteString(`</header>`)
	return b.String()
}

func (c *mockCtx) neonClosing() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<section class="lp-plate lp-close" data-k="closing"><div class="lp-ct">`)
	fmt.Fprintf(&b, `<h2>%s</h2>%s<div class="acts-row">%s%s</div></div>`, esc(s.Headline), pText(s.Tagline, "lede"), c.closingCta(), c.nextTo("link lp-ring", false))
	b.WriteString(`<ul class="lp-fs">`)
	for _, it := range s.Items[:min(len(s.Items), 4)] {
		fmt.Fprintf(&b, `<li>%s</li>`, esc(it.Title))
	}
	b.WriteString(`</ul></section>`)
	return b.String()
}

// ---------- minimal ----------

func (c *mockCtx) minimalHero() string {
	s := c.scr
	shapes := []string{
		`<path d="M50 22l30 52H20z" style="fill:var(--primary)"/>`,
		`<circle cx="50" cy="50" r="28" style="fill:var(--primary)"/>`,
		`<rect x="24" y="24" width="52" height="52" style="fill:var(--primary)"/>`,
	}
	var b strings.Builder
	b.WriteString(`<header class="lp-hero" data-k="hero"><div class="lp-hc">` + c.eyebrowTag())
	fmt.Fprintf(&b, `<h1 class="display">%s</h1>%s`, esc(s.Headline), pText(s.Tagline, "lede"))
	if s.Cta != "" || c.hasNext() {
		b.WriteString(`<div class="acts-row">` + c.ctaButton("lg") + c.nextTo("link lp-ring", false) + `</div>`)
	}
	b.WriteString(`</div><div class="lp-frame" aria-hidden="true">` + svgBox("0 0 100 100", shapes[len(s.Items)%3]) + `</div>`)
	if len(s.Items) > 0 {
		b.WriteString(`<ul class="lp-lines" data-k="lines">`)
		for _, it := range s.Items[:min(len(s.Items), 3)] {
			fmt.Fprintf(&b, `<li>%s</li>`, esc(it.Title))
		}
		b.WriteString(`</ul>`)
	}
	b.WriteString(`</header>`)
	return b.String()
}

func (c *mockCtx) minimalStories() string {
	s := c.scr
	var b strings.Builder
	fmt.Fprintf(&b, `<div class="points story" data-k="points" style="%s">`, gridStyle(len(s.Items), 1))
	for i, it := range s.Items {
		meta := ""
		if it.Meta != "" {
			meta = `<p class="lp-meta">` + esc(it.Meta) + `</p>`
		}
		fmt.Fprintf(&b, `<article class="pt st row-toggle"><h2>%s</h2><div class="lp-pic" aria-hidden="true">%s</div><aside>%s%s</aside></article>`, esc(it.Title), lpInvertedWindow(i), pText(it.Text, "lead"), meta)
	}
	b.WriteString(`</div>`)
	return b.String()
}

// ---------- cute ----------

func (c *mockCtx) cuteHero() string {
	s := c.scr
	var b strings.Builder
	b.WriteString(`<header class="lp-hero" data-k="hero">` + c.eyebrowTag())
	fmt.Fprintf(&b, `<h1 class="display">%s</h1>%s`, esc(s.Headline), pText(s.Tagline, "lede"))
	if len(s.Items) > 0 {
		b.WriteString(lpStrip(s.Items))
	}
	if s.Cta != "" || c.hasNext() {
		b.WriteString(`<div class="acts-row">` + c.ctaButton("lg") + c.nextTo("link lp-ring", false) + `</div>`)
	}
	b.WriteString(`<div class="lp-bed" aria-hidden="true">` + lpBed() + `</div></header>`)
	return b.String()
}

func lpBed() string {
	var b strings.Builder
	b.WriteString(`<svg viewBox="0 0 600 300" preserveAspectRatio="xMidYMax meet" aria-hidden="true">`)
	b.WriteString(`<defs><clipPath id="lp-canvas"><rect x="196" y="34" width="376" height="154" rx="12"/></clipPath></defs>`)
	b.WriteString(`<rect x="22" y="18" width="556" height="320" rx="14" style="fill:var(--surface);stroke:var(--line)"/>`)
	b.WriteString(`<rect x="36" y="32" width="148" height="30" rx="15" style="fill:var(--field)"/><rect x="42" y="37" width="70" height="20" rx="10" style="fill:var(--surface)"/><rect x="54" y="45" width="46" height="4" rx="2" style="fill:var(--primary)"/>`)
	for i, w := range []int{70, 52, 88, 60, 76} {
		y := 88 + i*28
		fmt.Fprintf(&b, `<circle cx="52" cy="%d" r="6" style="fill:none;stroke:var(--muted)"/><rect x="68" y="%d" width="%d" height="5" rx="2.5" style="fill:var(--text);opacity:.2"/>`, y+3, y, w)
	}
	b.WriteString(`<rect x="196" y="34" width="376" height="154" rx="12" style="fill:var(--panel)"/><g clip-path="url(#lp-canvas)">`)
	for _, c := range []struct {
		x, y, r int
		fill    string
	}{{232, 198, 46, "--accent"}, {300, 208, 40, "--secondary"}, {372, 192, 52, "--primary"}, {446, 206, 40, "--accent"}, {516, 196, 46, "--secondary"}} {
		fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="%d" style="fill:var(%s)"/>`, c.x, c.y, c.r, c.fill)
	}
	b.WriteString(`</g>`)
	b.WriteString(`<rect x="236" y="56" width="296" height="96" rx="10" style="fill:var(--surface);stroke:var(--line)"/>`)
	b.WriteString(`<circle cx="254" cy="75" r="7" style="fill:var(--text);opacity:.75"/><rect x="268" y="72" width="110" height="6" rx="3" style="fill:var(--text);opacity:.2"/><rect x="462" y="68" width="56" height="14" rx="7" style="fill:var(--field)"/>`)
	b.WriteString(`<rect x="252" y="96" width="220" height="5" rx="2.5" style="fill:var(--text);opacity:.14"/><rect x="252" y="108" width="160" height="5" rx="2.5" style="fill:var(--text);opacity:.14"/>`)
	b.WriteString(`<rect x="250" y="127" width="44" height="14" rx="7" style="fill:var(--field)"/><circle cx="512" cy="134" r="8" style="fill:var(--primary)"/>`)
	b.WriteString(`<rect x="212" y="204" width="76" height="22" rx="11" style="fill:var(--field)"/><rect x="224" y="213" width="52" height="4" rx="2" style="fill:var(--text);opacity:.3"/><rect x="296" y="204" width="52" height="22" rx="11" style="fill:var(--field)"/><rect x="306" y="213" width="32" height="4" rx="2" style="fill:var(--text);opacity:.3"/>`)
	b.WriteString(`<rect x="212" y="238" width="344" height="1" style="fill:var(--line)"/>`)
	for i := range 3 {
		y := 252 + i*28
		fmt.Fprintf(&b, `<circle cx="224" cy="%d" r="6" style="fill:var(--primary);opacity:.25"/><rect x="240" y="%d" width="150" height="6" rx="3" style="fill:var(--text);opacity:.16"/><rect x="470" y="%d" width="70" height="12" rx="6" style="fill:var(--primary);opacity:.25"/>`, y+3, y, y)
	}
	b.WriteString(`</svg>`)
	return b.String()
}
