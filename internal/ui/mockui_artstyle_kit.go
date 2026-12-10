package ui

import (
	"fmt"
	"hash/fnv"
	"math"
	"strings"
)

// The kit: the small pieces several styles share, each returning a CSS value or a string of SVG, never reading the page. A style file
// calls them with its own tokens; nothing here knows a colour. Every colour argument is a hex string and every function is pure, so the
// same spec renders the same bytes.

// ---------- the slop lint's vocabulary ----------

// slopRule names one pattern from the Contra Labs "AI slop" list (design/mock-references/art-styles.md, section 1). The lint in
// mockui_artstyle_test.go fails a style that shows the pattern, unless the style lists the rule in artStyle.Allow with the reason.
type slopRule string

const (
	slopEyebrow  slopRule = "eyebrow"           // a tiny tracked capital label above every heading
	slopItalic   slopRule = "italic-headline"   // an italic or serif word inside a headline
	slopGlow     slopRule = "glow"              // a blurred glow behind the hero
	slopArrows   slopRule = "arrows"            // an arrow on every button
	slopNumbered slopRule = "numbered-sections" // 01 02 03 on section titles
	slopCards    slopRule = "cards"             // everything in a bordered or filled card
	slopTilt     slopRule = "tilt"              // tilted cards, phones and stickers
	slopCentred  slopRule = "centred-headings"  // centred section headings everywhere
)

var slopRules = []slopRule{slopEyebrow, slopItalic, slopGlow, slopArrows, slopNumbered, slopCards, slopTilt, slopCentred}

// ---------- the CSS every styled page gets ----------

// styleKitCSS is emitted before the style's own CSS. @st is the style's scope. It defines the helper variables (hard shadows, a dot
// screen, hatching) in the style's own line colour and stops a decorative element that sits off the page from adding a scroll bar.
const styleKitCSS = `
@st{--st-hard-sm:3px 3px 0 var(--st-line);--st-hard:5px 5px 0 var(--st-line);--st-hard-lg:8px 8px 0 var(--st-line);--st-dots:radial-gradient(circle,var(--st-line) 0 34%,transparent 36%) 0 0/9px 9px;--st-hatch:repeating-linear-gradient(135deg,var(--st-line) 0 1px,transparent 1px 7px);--line:var(--st-line)}
html{overflow-x:clip}
@st{overflow-x:clip}
` + styleKitEnd

// styleKitEnd marks where the shared helpers stop and the style's own CSS starts.
const styleKitEnd = "/*st-kit-end*/"

// ---------- the shared filters ----------

// styleDefs is the hidden <svg> that carries the filters a style may reference as url(#id): st-grain and st-grain-light (noise as
// dark or light specks), st-rough (a small wobble for hand-inked edges), st-torn (a large wobble for torn paper) and st-duotone (the
// picture's light and dark mapped to the style's Bg and Ink). A page with no style has no such block.
func styleDefs(t styleTokens) string {
	return `<svg width="0" height="0" aria-hidden="true" focusable="false" style="position:absolute"><defs>` +
		`<filter id="st-grain" x="0" y="0" width="100%" height="100%"><feTurbulence type="fractalNoise" baseFrequency=".8" numOctaves="3" stitchTiles="stitch"/><feColorMatrix type="matrix" values="0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 .6 0"/></filter>` +
		`<filter id="st-grain-light" x="0" y="0" width="100%" height="100%"><feTurbulence type="fractalNoise" baseFrequency=".8" numOctaves="3" stitchTiles="stitch"/><feColorMatrix type="matrix" values="0 0 0 0 1 0 0 0 0 1 0 0 0 0 1 0 0 0 .6 0"/></filter>` +
		`<filter id="st-rough"><feTurbulence type="fractalNoise" baseFrequency=".02" numOctaves="2" result="t"/><feDisplacementMap in="SourceGraphic" in2="t" scale="3" xChannelSelector="R" yChannelSelector="G"/></filter>` +
		`<filter id="st-torn"><feTurbulence type="fractalNoise" baseFrequency=".012 .11" numOctaves="3" result="t"/><feDisplacementMap in="SourceGraphic" in2="t" scale="19" xChannelSelector="R" yChannelSelector="G"/></filter>` +
		duotoneFilter("st-duotone", t.Ink, t.Bg) +
		`</defs></svg>`
}

// duotoneFilter maps a picture's dark to dark and its light to light.
func duotoneFilter(id, dark, light string) string {
	dr, dg, db := rgb(dark)
	lr, lg, lb := rgb(light)
	return fmt.Sprintf(`<filter id="%s" color-interpolation-filters="sRGB"><feColorMatrix type="matrix" values=".33 .33 .33 0 0 .33 .33 .33 0 0 .33 .33 .33 0 0 0 0 0 1 0"/><feComponentTransfer><feFuncR type="table" tableValues="%.3f %.3f"/><feFuncG type="table" tableValues="%.3f %.3f"/><feFuncB type="table" tableValues="%.3f %.3f"/></feComponentTransfer></filter>`,
		id, dr/255, lr/255, dg/255, lg/255, db/255, lb/255)
}

// ---------- texture ----------

// dataURI wraps an SVG in a CSS url() that is safe in an inline style: quotes single, angle brackets and # escaped.
func dataURI(svg string) string {
	r := strings.NewReplacer("<", "%3C", ">", "%3E", "#", "%23", `"`, "'", "\n", "")
	return `url("data:image/svg+xml,` + r.Replace(svg) + `")`
}

func rgb01(hex string) (r, g, b float64) {
	r, g, b = rgb(hex)
	return r / 255, g / 255, b / 255
}

// grainURI is a tile of noise as a CSS url(): freq is feTurbulence's baseFrequency (.7 to .9 is paper), octaves 1 to 4, alpha the
// strongest speck (about half of it shows on average), rgb the speck colour.
func grainURI(freq float64, octaves int, alpha float64, color string) string {
	r, g, b := rgb01(color)
	return dataURI(fmt.Sprintf(`<svg xmlns='http://www.w3.org/2000/svg' width='160' height='160'><filter id='n'><feTurbulence type='fractalNoise' baseFrequency='%.2f' numOctaves='%d' stitchTiles='stitch'/><feColorMatrix type='matrix' values='0 0 0 0 %.3f 0 0 0 0 %.3f 0 0 0 0 %.3f 0 0 0 %.2f 0'/></filter><rect width='160' height='160' filter='url(%%23n)'/></svg>`,
		freq, octaves, r, g, b, alpha))
}

// grainLayer is a rule that lays the grain over the whole page without catching a click: a fixed layer under the page's own content
// order, blended with mode (multiply on paper, screen or overlay on a dark ground).
func grainLayer(selector string, freq float64, octaves int, alpha float64, color, mode string) string {
	return fmt.Sprintf(`%s{content:"";position:fixed;inset:0;z-index:2;pointer-events:none;background:%s;mix-blend-mode:%s}`, selector, grainURI(freq, octaves, alpha, color), mode)
}

// hardShadow is an offset shadow with no blur; hardShadowPressed is the same shadow shrunk for a pressed control (move the control by
// the same amount so it looks pushed in).
func hardShadow(n int, color string) string { return fmt.Sprintf("%dpx %dpx 0 %s", n, n, color) }

func hardShadowPressed(n int, color string) string {
	return fmt.Sprintf("%dpx %dpx 0 %s", max(n/2, 1), max(n/2, 1), color)
}

// halftone is a dot screen as a background shorthand: dots of color on a size-pixel grid, stop the dot radius as a percent of the cell.
func halftone(color string, size int, stop float64) string {
	return fmt.Sprintf("radial-gradient(circle at center,%s 0 %.0f%%,transparent %.0f%%) 0 0/%dpx %dpx", color, stop, stop+2, size, size)
}

// hatch is parallel lines as a background-image: line px wide every gap px, at angle degrees.
func hatch(color string, angle, gap, line int) string {
	return fmt.Sprintf("repeating-linear-gradient(%ddeg,%s 0 %dpx,transparent %dpx %dpx)", angle, color, line, line, gap)
}

// checker is a two-colour checkerboard as a background shorthand with size-pixel squares.
func checker(a, b string, size int) string {
	return fmt.Sprintf("repeating-conic-gradient(%s 0 25%%,%s 0 50%%) 0 0/%dpx %dpx", a, b, size*2, size*2)
}

// zigzag is a row of triangles in color as a background shorthand, size px tall: put it on a strip of the same height.
func zigzag(color string, size int) string {
	return fmt.Sprintf("linear-gradient(135deg,%s 25%%,transparent 25%%) -%dpx 0/%dpx %dpx,linear-gradient(225deg,%s 25%%,transparent 25%%) -%dpx 0/%dpx %dpx",
		color, size, size*2, size*2, color, size, size*2, size*2)
}

// squigglePath is the d attribute of a wave w units wide with n half-waves of amplitude amp, centred on y = amp.
func squigglePath(w, amp float64, n int) string {
	if n < 1 {
		n = 1
	}
	step := w / float64(n)
	var b strings.Builder
	fmt.Fprintf(&b, "M0 %.1f", amp)
	for i := range n {
		dir := -amp
		if i%2 == 1 {
			dir = amp
		}
		fmt.Fprintf(&b, " q%.1f %.1f %.1f 0", step/2, dir*2, step)
	}
	return b.String()
}

// squiggleURI is a repeating squiggle line as a url(): use it with repeat-x on a strip 2*amp+stroke high.
func squiggleURI(color string, stroke float64) string {
	const w, amp = 40.0, 4.0
	return dataURI(fmt.Sprintf(`<svg xmlns='http://www.w3.org/2000/svg' width='%.0f' height='%.0f' viewBox='0 -%.1f %.0f %.1f'><path d='%s' fill='none' stroke='%s' stroke-width='%.1f' stroke-linecap='round'/></svg>`,
		w, amp*2+stroke, stroke/2, w, amp*2+stroke, squigglePath(w, amp, 4), color, stroke))
}

// sunburst is rays of color radiating from the centre as a background-image: a ray every deg degrees, ray one degree wide.
func sunburst(color string, deg float64) string {
	return fmt.Sprintf("repeating-conic-gradient(from -90deg at 50%% 50%%,%s 0 1deg,transparent 1deg %.1fdeg)", color, deg)
}

// scanlines is a CRT screen as a background-image: a dark line every third pixel and a vignette. alpha .25 or less keeps text readable.
func scanlines(alpha float64) string {
	return fmt.Sprintf("repeating-linear-gradient(180deg,rgba(0,0,0,%.2f) 0 1px,transparent 1px 3px),radial-gradient(ellipse at center,transparent 55%%,rgba(0,0,0,%.2f) 100%%)", alpha, alpha*2.2)
}

// ---------- clip paths ----------

// tornClip is a clip-path polygon with a ragged bottom edge: steps points along it, each between 94% and 100% of the height, chosen
// from seed so the same page tears the same way.
func tornClip(seed uint32, steps int) string {
	steps = max(steps, 4)
	pts := []string{"0 0", "100% 0", "100% 100%"}
	for i := steps - 1; i >= 0; i-- {
		x := float64(i) * 100 / float64(steps-1)
		y := 94 + float64(seedPick(seed, fmt.Sprintf("torn%d", i), 7))
		pts = append(pts, fmt.Sprintf("%.1f%% %.0f%%", x, y))
	}
	return "polygon(" + strings.Join(pts, ",") + ")"
}

// starClip is a twenty-point sticker star.
func starClip() string {
	return "polygon(50% 0,61% 16%,79% 9%,81% 29%,100% 35%,88% 50%,100% 65%,81% 71%,79% 91%,61% 84%,50% 100%,39% 84%,21% 91%,19% 71%,0 65%,12% 50%,0 35%,19% 29%,21% 9%,39% 16%)"
}

// notchClip cuts the four corners of a box by n pixels.
func notchClip(n int) string {
	return fmt.Sprintf("polygon(0 %dpx,%dpx 0,calc(100%% - %dpx) 0,100%% %dpx,100%% calc(100%% - %dpx),calc(100%% - %dpx) 100%%,%dpx 100%%,0 calc(100%% - %dpx))", n, n, n, n, n, n, n, n)
}

// stepClip steps the top corners in two stairs of n pixels.
func stepClip(n int) string {
	return fmt.Sprintf("polygon(0 %[2]dpx,%[1]dpx %[2]dpx,%[1]dpx %[1]dpx,%[2]dpx %[1]dpx,%[2]dpx 0,calc(100%% - %[2]dpx) 0,calc(100%% - %[2]dpx) %[1]dpx,calc(100%% - %[1]dpx) %[1]dpx,calc(100%% - %[1]dpx) %[2]dpx,100%% %[2]dpx,100%% 100%%,0 100%%)", n, n*2)
}

// ---------- variation without chance ----------

// rotationBank is the fixed list of angles a tilted element may take, in degrees. Pick by position, never at random, so a page is the
// same every time it is drawn.
var rotationBank = [8]float64{-3, -1.5, 0, 2, -2, 3, 1, -1}

// rotation is the transform for the i-th tilted element.
func rotation(i int) string { return fmt.Sprintf("rotate(%gdeg)", rotationBank[((i%8)+8)%8]) }

// brandSeed is a number derived from the project's name: the same name always gives the same value, a different name another.
func brandSeed(brand string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(strings.ToLower(strings.TrimSpace(brand))))
	return h.Sum32()
}

// seedPick is a number in [0, n) from the seed and a label: a style asks for its own picks by label ("hill", "sun") and each is stable.
func seedPick(seed uint32, label string, n int) int {
	if n <= 1 {
		return 0
	}
	h := fnv.New32a()
	fmt.Fprintf(h, "%d/%s", seed, label)
	return int(h.Sum32() % uint32(n))
}

// seedFloat is a number in [lo, hi] from the seed and a label, at two decimals.
func seedFloat(seed uint32, label string, lo, hi float64) float64 {
	v := float64(seedPick(seed, label, 1000)) / 999
	return math.Round((lo+(hi-lo)*v)*100) / 100
}
