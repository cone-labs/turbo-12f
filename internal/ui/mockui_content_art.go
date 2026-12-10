package ui

import (
	"fmt"
	"strings"
	"unicode"
)

// The plate art library. Every generator is deterministic: the same item index (and title) always draws the same
// picture, and neighbouring indexes draw different ones. Pictures are inline SVG built from shapes and gradients, in
// the colours the page hands down as custom properties (see contentVars); nothing is fetched.
//
//	paperArt   Anthropic Engineering: flat shapes in a fixed print palette, each filled with a dark hatch grid
//	coverArt   Pentagram: project covers (a wordmark, a type specimen, a layout fragment, a poster, a mark)
//	lineArt    Linear Now: hairline diagrams on a lifted surface
//	iconArt    Samuel Kraft: a glossy app icon on a dark ground

// hv is a small deterministic hash: the k-th value, below n, that item i draws.
func hv(i, k, n int) int {
	x := uint32(i*7919+k*104729) + 12345
	x ^= x << 13
	x ^= x >> 17
	x ^= x << 5
	return int(x % uint32(n))
}

// printGrounds and printInks are the fixed palette of the Anthropic plates (sampled from anthropic.com/engineering):
// nine muted grounds and eleven saturated shape colours. contentVars hands them down as --gr0..8 and --sh0..10, each
// nudged a little toward the project's primary so the pictures belong to the page.
var printGrounds = [9]string{"#7db09a", "#7a8f60", "#72ade8", "#b0687f", "#8a82c2", "#c5665f", "#d8d1bf", "#7093b9", "#d9a65a"}
var printInks = [11]string{"#2db35d", "#1f80d8", "#d9534f", "#e8a540", "#e69cab", "#8279bd", "#77766b", "#36b4de", "#f2df8c", "#dcb6e2", "#e6e0cf"}

// artDefs holds what every paper plate shares, drawn once per page: the hatch grid at three pitches (a square plate, a
// wide plate that is one composition cropped, and a wide plate that is two side by side all cover about 12 pixels per
// cell) and the filters that roughen an edge like a print.
const artDefs = `<svg class="defs" width="0" height="0" aria-hidden="true" focusable="false"><defs>` +
	`<pattern id="hx" width="4.4" height="4.4" patternUnits="userSpaceOnUse"><path d="M0 0H4.4M0 0V4.4" fill="none" stroke="#141413" stroke-opacity=".85" stroke-width=".5"/></pattern>` +
	`<pattern id="hc" width="1.7" height="1.7" patternUnits="userSpaceOnUse"><path d="M0 0H1.7M0 0V1.7" fill="none" stroke="#141413" stroke-opacity=".85" stroke-width=".2"/></pattern>` +
	`<pattern id="hw" width="2.4" height="2.4" patternUnits="userSpaceOnUse"><path d="M0 0H2.4M0 0V2.4" fill="none" stroke="#141413" stroke-opacity=".85" stroke-width=".28"/></pattern>` +
	`<filter id="grx" x="0" y="0" width="100%" height="100%"><feTurbulence type="fractalNoise" baseFrequency=".5" numOctaves="2" seed="4" result="n"/><feDisplacementMap in="SourceGraphic" in2="n" scale=".5"/></filter>` +
	`<filter id="grc" x="0" y="0" width="100%" height="100%"><feTurbulence type="fractalNoise" baseFrequency=".5" numOctaves="2" seed="4" result="n"/><feDisplacementMap in="SourceGraphic" in2="n" scale=".26"/></filter>` +
	`<filter id="grw" x="0" y="0" width="100%" height="100%"><feTurbulence type="fractalNoise" baseFrequency=".5" numOctaves="2" seed="4" result="n"/><feDisplacementMap in="SourceGraphic" in2="n" scale=".34"/></filter>` +
	`</defs></svg>`

// artMode is how a paper plate sits in its box.
type artMode int

const (
	artSquare artMode = iota // one composition in a square
	artCrop                  // one composition scaled to cover a wide box, so its top and bottom run off
	artDouble                // two compositions side by side in a wide box
)

type canvas struct {
	b  strings.Builder
	hx string
	i  int
}

// add draws one shape in ink col (an index into printInks), hatched; mul lets the colours underneath show through it.
func (c *canvas) add(tag, attrs string, col int, mul bool) {
	cls := fmt.Sprintf("s%d", col%len(printInks))
	if mul {
		cls += " mu"
	}
	fmt.Fprintf(&c.b, `<%s class="%s" %s/><%s fill="url(#%s)" %s/>`, tag, cls, attrs, tag, c.hx, attrs)
}

func (c *canvas) circle(cx, cy, r, col int, mul bool) {
	c.add("circle", fmt.Sprintf(`cx="%d" cy="%d" r="%d"`, cx, cy, r), col, mul)
}

func (c *canvas) rect(x, y, w, h, col int, rot int, mul bool) {
	a := fmt.Sprintf(`x="%d" y="%d" width="%d" height="%d"`, x, y, w, h)
	if rot != 0 {
		a += fmt.Sprintf(` transform="rotate(%d %d %d)"`, rot, x+w/2, y+h/2)
	}
	c.add("rect", a, col, mul)
}

func (c *canvas) path(d string, col int, mul bool) { c.add("path", `d="`+d+`"`, col, mul) }

// pick is the k-th colour of this plate: a different run of the palette for every plate, never repeated within one.
func (c *canvas) pick(k int) int { return (c.i*3 + k*4 + c.i/11) % len(printInks) }

type composition func(c *canvas)

var compositions = []composition{
	// scattered discs
	func(c *canvas) {
		for k, p := range [][2]int{{24, 26}, {64, 18}, {42, 50}, {80, 44}, {18, 74}, {82, 80}, {52, 78}} {
			c.circle(p[0]+hv(c.i, k, 5)-2, p[1]+hv(c.i, k+9, 5)-2, 7+hv(c.i, k+3, 3), c.pick(k), false)
		}
	},
	// two tilted slabs that darken where they cross
	func(c *canvas) {
		c.rect(14, 24, 62, 64, 1, -4, true)
		c.rect(24, 10, 64, 66, 2, 4, true)
	},
	// two half discs side by side
	func(c *canvas) {
		c.path("M52 10A40 40 0 0 0 52 90Z", c.pick(0), false)
		c.path("M58 22A34 34 0 0 1 58 90Z", c.pick(2), false)
	},
	// one big disc and a two-colour stub at the edge
	func(c *canvas) {
		c.circle(46, 50, 37, 1, false)
		c.rect(80, 42, 14, 16, 0, 0, true)
		c.rect(86, 42, 8, 16, 3, 0, false)
	},
	// five discs that overlap into darker lenses
	func(c *canvas) {
		for k, p := range [][3]int{{34, 38, 25}, {60, 34, 25}, {46, 62, 25}, {70, 62, 20}, {26, 66, 18}} {
			c.circle(p[0], p[1], p[2], c.pick(k), true)
		}
	},
	// a U of blocks with two dots on its rim
	func(c *canvas) {
		c.rect(26, 6, 52, 72, 7, 0, false)
		c.rect(40, 0, 22, 50, 2, 0, false)
		c.circle(32, 14, 5, 0, false)
		c.circle(70, 14, 5, 0, false)
		c.circle(51, 62, 5, 2, false)
		c.rect(6, 42, 22, 44, 2, 0, false)
		c.rect(76, 42, 22, 44, 2, 0, false)
	},
	// a horizontal and a vertical band that cross in a dark square
	func(c *canvas) {
		c.rect(-4, 26, 108, 46, 0, 0, false)
		c.rect(38, -4, 24, 108, 1, 0, true)
	},
	// a grid of small discs with gaps
	func(c *canvas) {
		for y := range 4 {
			for x := range 4 {
				if hv(c.i, x+y*4, 7) == 0 {
					continue
				}
				c.circle(18+x*21, 18+y*21, 6, c.pick(y), false)
			}
		}
	},
	// bars laid one under the other, offset, running off the plate
	func(c *canvas) {
		for k, bar := range [][2]int{{12, 66}, {-4, 46}, {30, 44}, {10, 62}, {-6, 52}} {
			c.rect(bar[0], 10+k*17, bar[1], 12, c.pick(k+1), 0, false)
		}
	},
	// columns of different heights
	func(c *canvas) {
		for k, h := range []int{36, 60, 52, 26, 46} {
			c.rect(6+k*19, 90-h, 15, h, c.pick(k+2), 0, false)
		}
	},
	// a row of discs that run off both sides and darken where they overlap
	func(c *canvas) {
		for k := range 6 {
			c.circle(-4+k*21, 50, 23, c.pick(k), true)
		}
	},
	// squares stacked into a corner
	func(c *canvas) {
		c.rect(30, 10, 58, 72, 0, 0, false)
		c.rect(14, 36, 52, 46, 7, 0, false)
		c.rect(12, 62, 26, 24, 9, 0, false)
	},
	// two panels of squares dotted with a second colour
	func(c *canvas) {
		c.rect(6, 22, 42, 56, 0, 0, false)
		c.rect(52, 22, 48, 56, 0, 0, false)
		for _, p := range [][2]int{{12, 28}, {26, 38}, {16, 56}, {34, 66}, {56, 30}, {72, 44}, {62, 60}, {86, 68}} {
			c.rect(p[0], p[1], 6, 6, 3, 0, false)
		}
	},
	// a field of small squares with two solid blocks
	func(c *canvas) {
		for y := range 6 {
			for x := range 6 {
				c.rect(8+x*15, 8+y*15, 7, 7, 6, 0, false)
			}
		}
		c.rect(23, 23, 31, 31, 0, 0, false)
		c.rect(68, 68, 32, 32, 2, 0, false)
	},
	// two pale discs, each with a coloured segment
	func(c *canvas) {
		for k, cx := range []int{28, 84} {
			c.circle(cx, 44, 24, 10, false)
			c.path(fmt.Sprintf("M%d 48A24 24 0 0 0 %d 48Z", cx+24, cx-24), c.pick(k+3), false)
		}
	},
	// arches
	func(c *canvas) {
		for k, x := range []int{10, 40, 70} {
			h := 58 + hv(c.i, k, 20)
			c.path(fmt.Sprintf("M%d 94V%dA13 13 0 0 1 %d %dV94Z", x, 94-h+13, x+26, 94-h+13), c.pick(k), false)
		}
	},
	// concentric discs
	func(c *canvas) {
		c.circle(50, 50, 40, 1, false)
		c.circle(50, 50, 30, 0, true)
		c.circle(50, 50, 20, 3, true)
		c.circle(50, 50, 9, 2, false)
	},
	// diagonal ribbons
	func(c *canvas) {
		for k := range 5 {
			c.add("path", fmt.Sprintf(`d="M%d 100L%d 0H%d L%d 100Z"`, -30+k*26, 10+k*26, 28+k*26, -12+k*26), c.pick(k), k%2 == 1)
		}
	},
	// a field of squares that thins out like dithering (no hatch: the cells are the texture)
	func(c *canvas) {
		for y := range 10 {
			for x := range 10 {
				if hv(c.i, x+y*10, 10) < 10-y-x/3 && hv(c.i, x*3+y, 4) > 0 {
					fmt.Fprintf(&c.b, `<rect class="s%d" x="%d" y="%d" width="7" height="7"/>`, c.pick(x%3), 5+x*9, 5+y*9)
				}
			}
		}
	},
}

// paperArt is one Anthropic plate: a ground, then one composition, drawn as the mode says.
func paperArt(i int, mode artMode) string {
	c := &canvas{hx: "hx", i: i}
	copies, fit, flt := 1, "meet", "grx"
	switch mode {
	case artCrop:
		c.hx, fit, flt = "hc", "slice", "grc"
	case artDouble:
		c.hx, copies, fit, flt = "hw", 2, "slice", "grw"
	}
	fmt.Fprintf(&c.b, `<rect class="g%d" width="%d" height="100"/><g filter="url(#%s)">`, (i*4+i/9)%len(printGrounds), copies*100, flt)
	pick := (i*5 + i/len(compositions)) % len(compositions)
	for k := range copies {
		if k > 0 {
			fmt.Fprintf(&c.b, `<g transform="translate(%d 0)">`, k*100)
		}
		compositions[pick](c)
		if k > 0 {
			c.b.WriteString(`</g>`)
		}
	}
	c.b.WriteString(`</g>`)
	return fmt.Sprintf(`<svg class="pl" viewBox="0 0 %d 100" preserveAspectRatio="xMidYMid %s" aria-hidden="true" focusable="false">%s</svg>`, copies*100, fit, c.b.String())
}

// titleWords splits a title into its words.
func titleWords(t string) []string {
	return strings.FieldsFunc(t, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '\'' && r != '&' })
}

// fitText draws one line of bold type across width w: the glyphs are stretched or squeezed to fill it, so a short word
// and a long one both read as a mark of the same width. The size comes from the width so a long line gets smaller type.
func fitText(txt string, x, y, w, maxSize int, cls string) string {
	n := len([]rune(txt))
	if n == 0 {
		return ""
	}
	size := min(maxSize, max(10, int(float64(w)/(float64(n)*.6))))
	return fmt.Sprintf(`<text class="%s" x="%d" y="%d" font-size="%d" textLength="%d" lengthAdjust="spacingAndGlyphs">%s</text>`, cls, x, y, size, min(w, int(float64(n)*float64(size)*.6)), esc(txt))
}

type cover func(i int, title string) string

// A cover is drawn on 300 x 200 (a 3:2 tile). Keep what matters between y=20 and y=180: the wide hero crops to 16:9.
// Field classes: k0 primary, k1 secondary, k2 accent, k3 the dark ground, k4 the light ground, kf a tint of the paper;
// x0..x4 is the colour that reads on each.
var covers = []cover{
	// a wordmark on a dark field: the first word at full strength, the rest dimmed
	func(i int, title string) string {
		w := titleWords(strings.ToUpper(title))
		if len(w) == 0 {
			w = []string{"STUDIO"}
		}
		first, rest := w[0], strings.Join(w[1:], " ")
		out := `<rect class="k3" width="300" height="200"/>`
		if rest == "" {
			return out + fitText(first, 150, 118, 250, 74, "wm x3 c")
		}
		return out + fitText(first, 150, 96, 250, 64, "wm x3 c") + fitText(rest, 150, 146, 250, 64, "wm x3 c dim")
	},
	// a word broken into stacked chunks
	func(i int, title string) string {
		w := titleWords(title)
		word := "Studio"
		if len(w) > 0 {
			word = w[0]
		}
		r := []rune(word)
		step := 3
		if len(r) > 8 {
			step = 4
		}
		var parts []string
		for len(r) > 0 {
			n := min(step, len(r))
			if len(r)-n == 1 {
				n++
			}
			parts = append(parts, string(r[:n]))
			r = r[n:]
		}
		parts = parts[:min(len(parts), 4)]
		field := []string{"k3", "k0"}[i%2]
		out := `<rect class="` + field + `" width="300" height="200"/>`
		lh := 150 / len(parts)
		for k, p := range parts {
			out += fitText(p, 150, 34+lh*k+lh*7/10, 190, 56, "wm c x"+field[1:])
		}
		return out
	},
	// loose sheets on a dark table: a letterhead, a card, a slip
	func(i int, title string) string {
		head := strings.ToUpper(strings.Join(titleWords(title)[:min(len(titleWords(title)), 3)], " "))
		out := `<rect class="k3" width="300" height="200"/>`
		sheet := func(x, y, w, h, rot int, fill string) string {
			s := fmt.Sprintf(`<g transform="rotate(%d %d %d)"><rect class="%s" x="%d" y="%d" width="%d" height="%d"/>`, rot, x+w/2, y+h/2, fill, x, y, w, h)
			for l := range (h - 34) / 7 {
				lw := w - 28 - hv(i+x, l, 40)
				s += fmt.Sprintf(`<rect class="sl" x="%d" y="%d" width="%d" height="1.2"/>`, x+14, y+30+l*7, max(lw, 24))
			}
			s += fmt.Sprintf(`<text class="sp" x="%d" y="%d" font-size="9" textLength="%d" lengthAdjust="spacing">%s</text></g>`, x+14, y+18, min(w-28, len([]rune(head))*8), esc(head))
			return s
		}
		return out + sheet(24, 36, 150, 120, -8, "kf") + sheet(120, 24, 150, 124, 6, "k0t") + sheet(70, 92, 120, 80, -3, "k2t")
	},
	// a mark on a colour field with the name under it
	func(i int, title string) string {
		w := titleWords(title)
		name := "studio"
		if len(w) > 0 {
			name = strings.ToLower(w[0])
		}
		field := []string{"k0", "k2", "k1"}[i%3]
		x := field[1:]
		out := `<rect class="` + field + `" width="300" height="200"/><g class="mk f` + x + `">`
		switch hv(i, 5, 4) {
		case 0:
			out += `<circle cx="150" cy="86" r="42" fill="none" stroke-width="10"/><circle cx="150" cy="86" r="16"/>`
		case 1:
			for k := range 8 {
				out += fmt.Sprintf(`<rect x="146" y="40" width="8" height="42" rx="4" transform="rotate(%d 150 86)"/>`, k*45)
			}
		case 2:
			out += `<path d="M104 130V84a46 46 0 0 1 92 0v46z"/><path class="cut" d="M128 130V92a22 22 0 0 1 44 0v38z"/>`
		default:
			out += `<rect x="108" y="44" width="84" height="84" rx="42"/><rect class="cut" x="108" y="86" width="84" height="42"/><circle class="cut" cx="150" cy="86" r="14"/>`
		}
		return out + `</g>` + fitText(name, 150, 158, 90, 22, "wm c x"+x)
	},
	// a gradient poster: two of the page's colours bleeding into each other under a bold line
	func(i int, title string) string {
		id := fmt.Sprintf("gp%d", i)
		w := titleWords(strings.ToUpper(title))
		first := "WORK"
		if len(w) > 0 {
			first = w[0]
		}
		return fmt.Sprintf(`<defs><linearGradient id="%s" x1="0" y1="0" x2="1" y2="1"><stop offset="0" style="stop-color:var(--q2)"/><stop offset=".55" style="stop-color:var(--q1)"/><stop offset="1" style="stop-color:var(--q0)"/></linearGradient></defs>`+
			`<rect width="300" height="200" fill="url(#%s)"/><rect x="170" y="0" width="70" height="200" fill="#fff" fill-opacity=".14"/><rect x="0" y="120" width="300" height="46" fill="#000" fill-opacity=".12"/>`+
			`<text class="wm xw" x="26" y="104" font-size="40" textLength="%d" lengthAdjust="spacingAndGlyphs">%s</text><rect x="26" y="116" width="52" height="3" fill="#fff"/>`,
			id, id, min(250, len([]rune(first))*24), esc(first))
	},
	// a lit dome on a dark floor
	func(i int, title string) string {
		id := fmt.Sprintf("gd%d", i)
		return fmt.Sprintf(`<defs><radialGradient id="%s" cx=".5" cy="1" r="1"><stop offset="0" style="stop-color:var(--q2)"/><stop offset=".45" style="stop-color:var(--q0)"/><stop offset="1" style="stop-color:var(--q0);stop-opacity:0"/></radialGradient></defs>`+
			`<rect class="k3" width="300" height="200"/><path d="M96 150A54 62 0 0 1 204 150Z" fill="url(#%s)"/><ellipse cx="150" cy="152" rx="86" ry="7" style="fill:var(--q0);fill-opacity:.35"/><ellipse cx="150" cy="150" rx="56" ry="3" style="fill:var(--q2)"/>`, id, id)
	},
	// a type specimen: the big letters, the alphabet, the rules and the swatches
	func(i int, title string) string {
		w := titleWords(title)
		pair := "Aa"
		if len(w) > 0 {
			r := []rune(w[0])
			pair = strings.ToUpper(string(r[0]))
			if len(r) > 1 {
				pair += strings.ToLower(string(r[1]))
			}
		}
		out := `<rect class="kf" width="300" height="200"/><rect class="k3t" x="20" y="30" width="260" height="1.2"/><rect class="k3t" x="20" y="172" width="260" height="1.2"/>`
		out += fmt.Sprintf(`<text class="sx" x="24" y="140" font-size="104" textLength="%d" lengthAdjust="spacingAndGlyphs">%s</text>`, 60*len([]rune(pair)), esc(pair))
		for l := range 5 {
			out += fmt.Sprintf(`<rect class="k3t" x="196" y="%d" width="%d" height="1.6"/>`, 62+l*12, 70-hv(i, l, 26))
		}
		return out + `<rect class="k0" x="196" y="132" width="24" height="24"/><rect class="k2" x="224" y="132" width="24" height="24"/><rect class="k3" x="252" y="132" width="24" height="24"/>`
	},
	// two pages of a layout: a picture block and a headline, columns and a folio
	func(i int, title string) string {
		out := `<rect class="k3" width="300" height="200"/><rect class="kf" x="26" y="28" width="118" height="144"/><rect class="kf" x="150" y="28" width="124" height="144"/>`
		out += `<rect class="k0" x="36" y="38" width="98" height="70"/><circle class="k2" cx="96" cy="72" r="20"/>`
		for l := range 6 {
			out += fmt.Sprintf(`<rect class="k3t" x="36" y="%d" width="%d" height="1.8"/>`, 120+l*7, 98-hv(i, l, 40))
		}
		out += `<rect class="k3t" x="162" y="40" width="80" height="10"/><rect class="k3t" x="162" y="56" width="52" height="10"/>`
		for c := range 2 {
			for l := range 9 {
				out += fmt.Sprintf(`<rect class="k3t" x="%d" y="%d" width="%d" height="1.8" style="opacity:.55"/>`, 162+c*58, 84+l*7, 48-hv(i+c, l, 18))
			}
		}
		return out + `<text class="sx" x="244" y="164" font-size="14">24</text>`
	},
	// an engraved disc lying on grey stone
	func(i int, title string) string {
		out := `<rect class="kf" width="300" height="200"/><g transform="rotate(-12 150 100)"><rect class="k3" x="52" y="22" width="196" height="156"/>`
		for r := 8; r <= 66; r += 4 {
			out += fmt.Sprintf(`<circle cx="150" cy="100" r="%d" fill="none" stroke-width="1" style="stroke:var(--q2);stroke-opacity:.8"/>`, r)
		}
		return out + `</g>`
	},
	// three discs outlined on a colour field, each carrying a letter of the name
	func(i int, title string) string {
		w := titleWords(strings.ToUpper(title))
		out := `<rect class="k1" width="300" height="200"/>`
		for k := range 3 {
			ch := "·"
			if len(w) > 0 {
				r := []rune(w[k%len(w)])
				ch = string(r[0])
			}
			x := 66 + k*84
			out += fmt.Sprintf(`<circle cx="%d" cy="100" r="36" fill="none" stroke-width="3" class="st1"/><text class="wm x1 c" x="%d" y="112" font-size="34">%s</text>`, x, x, esc(ch))
		}
		return out
	},
}

// coverArt is one Pentagram tile: the cover that item i draws, whatever the project.
func coverArt(i int, title string) string {
	return coverOfKind((i*3+i/len(covers))%len(covers), i, title)
}

// the kinds of cover, for the pictures of a case study that choose theirs.
const (
	coverSheets = 2
	coverDome   = 5
	coverSpread = 7
)

func coverOfKind(kind, i int, title string) string {
	return fmt.Sprintf(`<svg class="pl" data-art="cv" viewBox="0 0 300 200" preserveAspectRatio="xMidYMid slice" aria-hidden="true" focusable="false">%s</svg>`, covers[kind](i, title))
}

// lineArt is one Linear thumbnail, drawn on 160 x 90: hairlines on a lifted surface, a single dot of the primary.
func lineArt(i int, title string) string {
	var b strings.Builder
	switch i % 8 {
	case 0:
		b.WriteString(`<rect class="o" x="26" y="16" width="34" height="58" rx="3"/><rect class="o" x="63" y="14" width="34" height="62" rx="3" transform="rotate(1 80 45)"/><rect class="o" x="100" y="16" width="34" height="58" rx="3"/>`)
		for k := range 3 {
			fmt.Fprintf(&b, `<rect class="o" x="%d" y="%d" width="6" height="6" rx="1.2"/>`, 30+k*37, 20-btoi(k == 1)*2)
		}
		b.WriteString(`<circle class="a" cx="80" cy="64" r="2"/>`)
	case 1:
		r := []rune(strings.TrimSpace(title))
		mark := "Aa"
		if len(r) > 0 {
			mark = string(r[0])
			if len(r) > 1 {
				mark += strings.ToLower(string(r[1]))
			}
		}
		fmt.Fprintf(&b, `<rect class="o t" x="56" y="17" width="48" height="56" rx="12"/><text class="lt" x="80" y="53" font-size="22" text-anchor="middle">%s</text>`, esc(mark))
	case 2:
		for y := range 7 {
			for x := range 28 {
				switch {
				case x == 17:
					continue
				case hv(i, x+y*28, 9) == 0:
					fmt.Fprintf(&b, `<path class="o" d="M%d %dh2.4"/>`, 14+x*4, 18+y*9)
				case hv(i, x+y*28, 9) == 1 && y%2 == 0:
					fmt.Fprintf(&b, `<path class="o" d="M%d %dh2.4M%.1f %.1fv2.4"/>`, 14+x*4, 18+y*9, 15.2+float64(x)*4, 16.8+float64(y)*9)
				default:
					fmt.Fprintf(&b, `<circle class="d" cx="%d" cy="%d" r=".55"/>`, 14+x*4, 18+y*9)
				}
			}
		}
		b.WriteString(`<path class="o" d="M82 14v64"/>`)
	case 3:
		b.WriteString(`<path class="o" d="M16 45h128"/>`)
		for k := range 6 {
			cx := 34 + k*17
			fmt.Fprintf(&b, `<g transform="rotate(-6 %d 45)"><path class="o" d="M%d 10A9 35 0 0 0 %d 80"/><path class="o dsh" d="M%d 10A9 35 0 0 1 %d 80"/></g><circle class="d" cx="%d" cy="45" r="1"/>`, cx, cx, cx, cx, cx, cx)
		}
		b.WriteString(`<circle class="a" cx="136" cy="45" r="2"/>`)
	case 4:
		for k := range 29 {
			d := abs(k - 14)
			h := 56 - d*2
			fmt.Fprintf(&b, `<path class="o" d="M%d %dv%d" style="stroke-opacity:%.2f"/>`, 18+k*4, 45-h/2, h, 1-float64(d)*.03)
		}
	case 5:
		for y := range 2 {
			for x := range 8 {
				cell := 12
				for py := range 3 {
					for px := range 3 {
						if hv(i, x*9+y*72+py*3+px, 9) < 9-x {
							fmt.Fprintf(&b, `<rect class="w" x="%d" y="%d" width="3.6" height="3.6"/>`, 20+x*16+px*4, 22+y*26+py*4)
						}
					}
				}
				_ = cell
			}
		}
		b.WriteString(`<circle class="a" cx="140" cy="68" r="2"/>`)
	case 6:
		b.WriteString(`<rect class="o" x="22" y="16" width="52" height="40"/><rect class="o" x="66" y="30" width="72" height="44"/><rect class="o" x="30" y="48" width="32" height="26"/>`)
		for k, p := range [][2]int{{98, 40}, {88, 52}, {110, 52}, {80, 64}, {96, 64}, {114, 64}, {128, 64}} {
			fmt.Fprintf(&b, `<circle class="d" cx="%d" cy="%d" r="1.3"/>`, p[0], p[1])
			if k > 0 {
				fmt.Fprintf(&b, `<path class="o" d="M%d %dL%d %d"/>`, p[0], p[1], 98+(k%3)*4-4, 40+(k/3)*10)
			}
		}
	default:
		b.WriteString(`<path class="o" d="M32 76V14M32 76H132"/><path class="o" d="M32 76 132 14M32 76 132 30M32 76 132 48M32 76 132 64"/>`)
		for k := range 5 {
			fmt.Fprintf(&b, `<path class="o" d="M%d 76V%d" style="stroke-opacity:.35"/>`, 52+k*20, 28+k*4)
		}
		b.WriteString(`<circle class="a" cx="132" cy="14" r="2"/>`)
	}
	return fmt.Sprintf(`<svg class="pl" data-art="ln" viewBox="0 0 160 90" preserveAspectRatio="xMidYMid meet" aria-hidden="true" focusable="false">%s</svg>`, b.String())
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// iconArt is one Samuel Kraft picture, drawn on 210 x 100: a dark ground and a glossy app icon (or a row of them) in the
// page's colours.
func iconArt(i int) string {
	id := fmt.Sprintf("ic%d", i)
	var b strings.Builder
	defs := fmt.Sprintf(`<defs><linearGradient id="%s" x1="0" y1="0" x2="0" y2="1"><stop offset="0" style="stop-color:var(--ic)"/><stop offset="1" style="stop-color:var(--ic2)"/></linearGradient>`+
		`<linearGradient id="%sd" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#2c2c2c"/><stop offset="1" stop-color="#0c0c0c"/></linearGradient></defs>`, id, id)
	switch i % 4 {
	case 0:
		fmt.Fprintf(&b, `<rect x="80" y="20" width="50" height="50" rx="12" fill="url(#%sd)" stroke="#3a3a3a" stroke-width=".8"/><polygon points="105,29 121,38 121,52 105,61 89,52 89,38" fill="url(#%s)"/>`, id, id)
	case 1:
		fmt.Fprintf(&b, `<rect x="82" y="22" width="46" height="46" rx="11" fill="url(#%s)"/><circle cx="105" cy="45" r="11" fill="none" stroke="#fff" stroke-opacity=".9" stroke-width="4"/><path d="M84 28a20 20 0 0 1 20-4" fill="none" stroke="#fff" stroke-opacity=".4" stroke-width="1.2"/>`, id)
	case 2:
		for k := range 7 {
			x := 46 + k*17
			fmt.Fprintf(&b, `<rect x="%d" y="35" width="14" height="14" rx="3.4" fill="url(#%sd)" stroke="#333" stroke-width=".4"/>`, x, id)
			switch k % 3 {
			case 0:
				fmt.Fprintf(&b, `<path d="M%d 40l-3 2 3 2M%d 40l3 2-3 2" fill="none" stroke="var(--ic)" stroke-width="1.1" stroke-linecap="round"/>`, x+5, x+9)
			case 1:
				fmt.Fprintf(&b, `<circle cx="%d" cy="42" r="3.4" fill="none" stroke="var(--ic)" stroke-width="1.2"/>`, x+7)
			default:
				fmt.Fprintf(&b, `<rect x="%.1f" y="38.5" width="7" height="7" rx="1.6" fill="none" stroke="var(--ic)" stroke-width="1.2"/>`, float64(x)+3.5)
			}
		}
	default:
		fmt.Fprintf(&b, `<rect x="82" y="22" width="46" height="46" rx="11" fill="url(#%sd)" stroke="#3a3a3a" stroke-width=".8"/><circle cx="105" cy="45" r="14" fill="url(#%s)"/><circle cx="105" cy="45" r="6" fill="#0c0c0c" fill-opacity=".55"/>`, id, id)
	}
	return fmt.Sprintf(`<svg class="pl" data-art="ic" viewBox="0 0 210 100" preserveAspectRatio="xMidYMid meet" aria-hidden="true" focusable="false">%s%s</svg>`, defs, b.String())
}

// deviceArt is the case-study picture: the project's colours drawn as a tablet and a phone on a pale panel.
func deviceArt(variant int) string {
	hero := `<rect x="0" y="22" width="130" height="40" style="fill:var(--q0)"/><path d="M130 22v18C100 36 84 58 52 62H130Z" style="fill:var(--q2)"/><rect x="26" y="34" width="52" height="5" rx="1.5" fill="#fff"/><rect x="34" y="43" width="36" height="3" rx="1.5" fill="#fff" fill-opacity=".7"/><rect x="38" y="51" width="12" height="5" rx="2.5" fill="#fff"/><rect x="53" y="51" width="12" height="5" rx="2.5" fill="#fff"/>`
	body := `<rect x="12" y="70" width="40" height="3" rx="1.5" style="fill:var(--q3)"/><rect x="12" y="77" width="24" height="2" rx="1" style="fill:var(--q3);fill-opacity:.4"/>`
	if variant%2 == 1 {
		hero = `<rect x="0" y="22" width="130" height="30" style="fill:var(--q3)"/><circle cx="96" cy="37" r="20" style="fill:var(--q0)"/><rect x="14" y="31" width="40" height="5" rx="1.5" fill="#fff"/><rect x="14" y="40" width="26" height="3" rx="1.5" fill="#fff" fill-opacity=".6"/>`
		body = `<rect x="12" y="62" width="34" height="16" rx="2" class="m"/><rect x="50" y="62" width="34" height="16" rx="2" class="m"/><rect x="88" y="62" width="30" height="16" rx="2" class="m"/>`
	}
	return `<svg class="pl" data-art="dv" viewBox="0 0 200 125" preserveAspectRatio="xMidYMid slice" aria-hidden="true" focusable="false">` +
		`<rect class="pn" width="200" height="125"/>` +
		`<g transform="translate(30 24)"><rect width="130" height="100" rx="7" style="fill:var(--qd)"/><svg x="3" y="3" width="124" height="94" viewBox="0 0 130 100" overflow="hidden"><rect width="130" height="100" rx="4" style="fill:var(--q4)"/>` +
		`<rect x="8" y="8" width="42" height="6" rx="3" class="m"/><rect x="92" y="8" width="26" height="6" rx="3" class="m"/><rect x="8" y="16" width="14" height="2" rx="1" class="m"/><rect x="26" y="16" width="14" height="2" rx="1" class="m"/>` + hero + body + `</svg></g>` +
		`<g transform="translate(142 62)"><rect width="30" height="62" rx="6" style="fill:var(--qd)"/><rect x="2" y="2" width="26" height="58" rx="4.5" style="fill:var(--q4)"/><rect x="2" y="12" width="26" height="22" style="fill:var(--q0)"/><path d="M28 18v8C20 24 14 32 8 34H28Z" style="fill:var(--q2)"/><rect x="6" y="40" width="14" height="2" rx="1" class="m"/><rect x="6" y="46" width="10" height="2" rx="1" class="m"/></g></svg>`
}
