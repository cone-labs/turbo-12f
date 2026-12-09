package ui

import (
	"fmt"
	"strings"
)

// A plate is the stand-in for a photograph or an illustration: one SVG that is itself the media region of its card.
// Every plate draws on a 100 x 100 square (a wide plate repeats the square), in the colours the page hands down as
// custom properties: --q0..--q4 are primary, secondary, accent, text and background; --f0..--f4 are flat fills.

type shape struct{ tag, attrs, cls string }

// motifs are the geometric compositions of the paper and studio plates. Each has one to three shapes (the scattered
// dots and the bars are the two with more), in the classes a, b, c (the plate's accents), k (ink) and p (paper).
var motifs = [][]shape{
	{{"circle", `cx="26" cy="28" r="11"`, "a"}, {"circle", `cx="72" cy="22" r="9"`, "b"}, {"circle", `cx="48" cy="52" r="12"`, "c"}, {"circle", `cx="24" cy="78" r="9"`, "k"}, {"circle", `cx="76" cy="74" r="11"`, "a"}},
	{{"rect", `x="18" y="14" width="56" height="66" transform="rotate(-5 46 47)"`, "a"}, {"rect", `x="32" y="24" width="52" height="62" transform="rotate(4 58 55)"`, "k"}},
	{{"path", `d="M52 14a36 36 0 0 0 0 72z"`, "a"}, {"path", `d="M56 22a36 36 0 0 1 0 72z"`, "b"}},
	{{"circle", `cx="46" cy="50" r="36"`, "a"}, {"rect", `x="80" y="42" width="14" height="16"`, "k"}, {"rect", `x="76" y="42" width="5" height="16"`, "c"}},
	{{"circle", `cx="38" cy="40" r="24" opacity=".86"`, "a"}, {"circle", `cx="62" cy="40" r="24" opacity=".86"`, "b"}, {"circle", `cx="50" cy="62" r="24" opacity=".86"`, "c"}},
	{{"rect", `x="12" y="20" width="62" height="12"`, "a"}, {"rect", `x="26" y="38" width="62" height="12"`, "b"}, {"rect", `x="12" y="56" width="44" height="12"`, "k"}, {"rect", `x="40" y="74" width="48" height="12"`, "c"}},
	{{"path", `d="M22 86V50a28 28 0 0 1 56 0v36z"`, "a"}, {"circle", `cx="50" cy="42" r="12"`, "p"}},
}

// accents names, for a plate whose fill is one of the five, the colours of its shapes a, b, c and k.
type accents struct{ fill, a, b, c, k string }

var tintAccents = [5]accents{
	{"var(--f0)", "var(--q1)", "var(--q2)", "var(--q4)", "var(--q3)"},
	{"var(--f1)", "var(--q0)", "var(--q1)", "var(--q4)", "var(--q3)"},
	{"var(--f2)", "var(--q2)", "var(--q0)", "var(--q4)", "var(--q3)"},
	{"var(--f3)", "var(--q1)", "var(--q0)", "var(--q2)", "var(--q3)"},
	{"var(--f4)", "var(--q0)", "var(--q1)", "var(--q2)", "var(--q3)"},
}

// solidAccents are the Pentagram tiles: the project's primary, a dark tile, the accent, the secondary and paper.
// --ql and --qd are the light and the dark of the page, so a dark tile stays dark, and its shapes light, in every design.
var solidAccents = [5]accents{
	{"var(--q0)", "var(--ql)", "var(--qd)", "var(--q2)", "var(--qd)"},
	{"var(--qd)", "var(--ql)", "var(--q2)", "var(--q0)", "var(--ql)"},
	{"var(--q2)", "var(--qd)", "var(--ql)", "var(--q0)", "var(--qd)"},
	{"var(--q1)", "var(--ql)", "var(--q2)", "var(--qd)", "var(--qd)"},
	{"var(--f4)", "var(--q0)", "var(--q1)", "var(--q2)", "var(--q3)"},
}

// hatchDefs holds the grid hatch of the paper plates, the only texture a plate has: hairlines at an 8px pitch on the
// plate's own scale. It is drawn once per page and every plate refers to it.
const hatchDefs = `<svg class="defs" width="0" height="0" aria-hidden="true" focusable="false"><defs><pattern id="hx" width="3" height="3" patternUnits="userSpaceOnUse"><path d="M3 0H0V3" fill="none" style="stroke:var(--q3);stroke-opacity:.5" stroke-width=".4"/></pattern></defs></svg>`

func plateSVG(style, body string, copies int) string {
	fit := "meet"
	if copies > 1 {
		fit = "slice"
	}
	return fmt.Sprintf(`<svg class="pl" viewBox="0 0 %d 100" preserveAspectRatio="xMidYMid %s" style="%s" aria-hidden="true" focusable="false">%s</svg>`, copies*100, fit, style, body)
}

func drawMotif(b *strings.Builder, m []shape, dx int, hatch bool) {
	fmt.Fprintf(b, `<g transform="translate(%d 0)">`, dx)
	for _, s := range m {
		fmt.Fprintf(b, `<%s class="%s" %s/>`, s.tag, s.cls, s.attrs)
		if hatch {
			fmt.Fprintf(b, `<%s fill="url(#hx)" %s/>`, s.tag, s.attrs)
		}
	}
	b.WriteString(`</g>`)
}

func accentStyle(a accents, ground string) string {
	return fmt.Sprintf(`%s--ca:%s;--cb:%s;--cc:%s;--ck:%s`, ground, a.a, a.b, a.c, a.k)
}

// tintPlate is the Anthropic plate: a flat tint of the project's colours with hatched geometric shapes. A loud page
// (festive, playful, bold) swaps the tint of every fourth plate for the saturated primary.
func tintPlate(i, copies int, loud bool) string {
	var b strings.Builder
	for k := range copies {
		drawMotif(&b, motifs[(i+k*3)%len(motifs)], k*100, true)
	}
	a := tintAccents[i%len(tintAccents)]
	if loud && i%4 == 3 {
		a = solidAccents[0]
	}
	return plateSVG(accentStyle(a, "background:"+a.fill+";"), b.String(), copies)
}

// flatPlate is the Pentagram tile: one solid field of the project's colours with the same shapes, no texture.
func flatPlate(i, copies int) string {
	var b strings.Builder
	for k := range copies {
		drawMotif(&b, motifs[(i+k*3)%len(motifs)], k*100, false)
	}
	a := solidAccents[i%len(solidAccents)]
	return plateSVG(accentStyle(a, "background:"+a.fill+";"), b.String(), copies)
}

// cardPlate is the Maggie Appleton illustration: the shapes sit straight on the card's own paper.
func cardPlate(i int) string {
	var b strings.Builder
	drawMotif(&b, motifs[i%len(motifs)], 0, false)
	a := accents{"", "var(--q0)", "var(--q2)", "var(--q1)", "var(--q3)"}
	return plateSVG(accentStyle(a, ""), b.String(), 1)
}

// linePlate is the Linear thumbnail: hairline outlines on a lifted surface, one dot of the project's primary.
func linePlate(i int) string {
	var b strings.Builder
	switch i % 4 {
	case 0:
		b.WriteString(`<rect class="o" x="14" y="30" width="20" height="40" rx="2"/><rect class="o" x="40" y="26" width="20" height="44" rx="2"/><rect class="o" x="66" y="30" width="20" height="40" rx="2"/>` +
			`<rect class="o" x="18" y="34" width="5" height="5" rx="1"/><rect class="o" x="44" y="30" width="5" height="5" rx="1"/><rect class="o" x="70" y="34" width="5" height="5" rx="1"/><circle class="a" cx="50" cy="62" r="2.4"/>`)
	case 1:
		b.WriteString(`<circle class="o" cx="50" cy="50" r="12"/><circle class="o" cx="50" cy="50" r="24"/><circle class="o" cx="50" cy="50" r="36"/><path class="o" d="M10 50h80"/><circle class="a" cx="74" cy="50" r="2.6"/>`)
	case 2:
		for y := range 4 {
			for x := range 7 {
				fmt.Fprintf(&b, `<circle class="d" cx="%d" cy="%d" r=".9"/>`, 20+x*10, 28+y*14)
			}
		}
		b.WriteString(`<path class="o" d="M50 20v60"/><rect class="a" x="53" y="42" width="5" height="5" rx="1"/>`)
	default:
		b.WriteString(`<rect class="o" x="22" y="22" width="56" height="56" rx="2"/><rect class="o" x="32" y="32" width="36" height="36" rx="2"/><rect class="o" x="42" y="42" width="16" height="16" rx="2"/><path class="o" d="M22 78 78 22"/><circle class="a" cx="50" cy="50" r="2.4"/>`)
	}
	return plateSVG("--ca:var(--primary)", b.String(), 1)
}

// iconPlate is the Samuel Kraft picture: a dark ground and one app icon in the project's primary.
func iconPlate(i int) string {
	var b strings.Builder
	switch i % 3 {
	case 0:
		b.WriteString(`<rect class="a" x="30" y="30" width="40" height="40" rx="10"/><circle class="p" cx="50" cy="50" r="9"/>`)
	case 1:
		b.WriteString(`<rect class="a" x="30" y="30" width="40" height="40" rx="10"/><rect class="p" x="38" y="41" width="24" height="4" rx="2"/><rect class="p" x="38" y="53" width="15" height="4" rx="2"/>`)
	default:
		b.WriteString(`<polygon class="a" points="50,24 73,37 73,63 50,76 27,63 27,37"/><circle class="p" cx="50" cy="50" r="8"/>`)
	}
	return plateSVG("--ca:var(--ic)", b.String(), 1)
}

// screenPlate is a case-study picture: the project's own colours drawn as an app window on a light ground.
func screenPlate() string {
	return plateSVG("--ca:var(--primary)", `<rect class="w" x="6" y="14" width="88" height="72" rx="3"/><path class="s" d="M9 14h20v72H9a3 3 0 0 1-3-3V17a3 3 0 0 1 3-3z"/>`+
		`<rect class="a" x="11" y="22" width="12" height="2" rx="1"/><rect class="m" x="11" y="29" width="12" height="2" rx="1"/><rect class="m" x="11" y="36" width="12" height="2" rx="1"/>`+
		`<circle class="o" cx="37" cy="24" r="2"/><rect class="m" x="42" y="22.5" width="34" height="3" rx="1.5"/>`+
		`<rect class="x" x="34" y="32" width="54" height="11" rx="3"/><circle class="a" cx="39" cy="37.5" r="2"/><rect class="a" x="44" y="36" width="26" height="3" rx="1.5" opacity=".6"/>`+
		`<circle class="o" cx="37" cy="52" r="2"/><rect class="m" x="42" y="50.5" width="30" height="3" rx="1.5"/><circle class="o" cx="37" cy="62" r="2"/><rect class="m" x="42" y="60.5" width="36" height="3" rx="1.5"/>`+
		`<rect class="a" x="70" y="72" width="18" height="6" rx="3"/>`, 1)
}

const plateArtCSS = `
.pl{display:block;width:100%;height:auto;max-width:none}
.defs{position:absolute}
.pl .a{fill:var(--ca)}.pl .b{fill:var(--cb)}.pl .c{fill:var(--cc)}.pl .k{fill:var(--ck)}.pl .p{fill:var(--q4)}
.pl .o{fill:none;stroke:var(--muted);stroke-opacity:.7;stroke-width:.6}
.pl .d{fill:var(--muted)}
.pl .w{fill:var(--q4);stroke:var(--line);stroke-width:.4}
.pl .s{fill:var(--q3);fill-opacity:.06}
.pl .m{fill:var(--q3);fill-opacity:.14}
.pl .x{fill:var(--ca);fill-opacity:.14}
`
