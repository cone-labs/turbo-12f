package ui

import (
	"fmt"
	"strings"
)

func svgBox(vb, body string) string {
	return `<svg viewBox="` + vb + `" preserveAspectRatio="xMidYMid meet" aria-hidden="true">` + body + `</svg>`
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
