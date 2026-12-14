package ui

import (
	"fmt"
	"hash/fnv"
	"math"
	"strings"
	"unicode"
)

// Pixel type for the bold countdown stage: the Config 2027 page sets its name in chunky block letters over a colour field.
// A 5x7 grid per glyph, drawn as one path per line, so the wordmark comes from the spec's own brand with no font or image.
var pixelGlyphs = map[rune][7]string{
	'A': {"01110", "10001", "10001", "11111", "10001", "10001", "10001"},
	'B': {"11110", "10001", "10001", "11110", "10001", "10001", "11110"},
	'C': {"01110", "10001", "10000", "10000", "10000", "10001", "01110"},
	'D': {"11110", "10001", "10001", "10001", "10001", "10001", "11110"},
	'E': {"11111", "10000", "10000", "11110", "10000", "10000", "11111"},
	'F': {"11111", "10000", "10000", "11110", "10000", "10000", "10000"},
	'G': {"01110", "10001", "10000", "10111", "10001", "10001", "01111"},
	'H': {"10001", "10001", "10001", "11111", "10001", "10001", "10001"},
	'I': {"01110", "00100", "00100", "00100", "00100", "00100", "01110"},
	'J': {"00111", "00010", "00010", "00010", "00010", "10010", "01100"},
	'K': {"10001", "10010", "10100", "11000", "10100", "10010", "10001"},
	'L': {"10000", "10000", "10000", "10000", "10000", "10000", "11111"},
	'M': {"10001", "11011", "10101", "10101", "10001", "10001", "10001"},
	'N': {"10001", "11001", "10101", "10011", "10001", "10001", "10001"},
	'O': {"01110", "10001", "10001", "10001", "10001", "10001", "01110"},
	'P': {"11110", "10001", "10001", "11110", "10000", "10000", "10000"},
	'Q': {"01110", "10001", "10001", "10001", "10101", "10010", "01101"},
	'R': {"11110", "10001", "10001", "11110", "10100", "10010", "10001"},
	'S': {"01111", "10000", "10000", "01110", "00001", "00001", "11110"},
	'T': {"11111", "00100", "00100", "00100", "00100", "00100", "00100"},
	'U': {"10001", "10001", "10001", "10001", "10001", "10001", "01110"},
	'V': {"10001", "10001", "10001", "10001", "10001", "01010", "00100"},
	'W': {"10001", "10001", "10001", "10101", "10101", "11011", "10001"},
	'X': {"10001", "10001", "01010", "00100", "01010", "10001", "10001"},
	'Y': {"10001", "10001", "01010", "00100", "00100", "00100", "00100"},
	'Z': {"11111", "00001", "00010", "00100", "01000", "10000", "11111"},
	'0': {"01110", "10001", "10011", "10101", "11001", "10001", "01110"},
	'1': {"00100", "01100", "00100", "00100", "00100", "00100", "01110"},
	'2': {"01110", "10001", "00001", "00010", "00100", "01000", "11111"},
	'3': {"11110", "00001", "00001", "01110", "00001", "00001", "11110"},
	'4': {"00010", "00110", "01010", "10010", "11111", "00010", "00010"},
	'5': {"11111", "10000", "11110", "00001", "00001", "10001", "01110"},
	'6': {"00110", "01000", "10000", "11110", "10001", "10001", "01110"},
	'7': {"11111", "00001", "00010", "00100", "01000", "01000", "01000"},
	'8': {"01110", "10001", "10001", "01110", "10001", "10001", "01110"},
	'9': {"01110", "10001", "10001", "01111", "00001", "00010", "01100"},
	':': {"0", "0", "1", "0", "1", "0", "0"},
	'.': {"0", "0", "0", "0", "0", "0", "1"},
	'-': {"000", "000", "000", "111", "000", "000", "000"},
	' ': {"000", "000", "000", "000", "000", "000", "000"},
}

// pixelLine draws one line of text on the grid starting at column x0, row y0, and returns its path data and its width in cells.
func pixelLine(text string, x0, y0 int) (string, int) {
	var d strings.Builder
	x := x0
	for _, r := range strings.ToUpper(text) {
		g, ok := pixelGlyphs[r]
		if !ok {
			continue
		}
		for row, bits := range g {
			for col := 0; col < len(bits); {
				if bits[col] != '1' {
					col++
					continue
				}
				end := col
				for end < len(bits) && bits[end] == '1' {
					end++
				}
				fmt.Fprintf(&d, "M%d %dh%dv1h-%dz", x+col, y0+row, end-col, end-col)
				col = end
			}
		}
		x += len(g[0]) + 1
	}
	return d.String(), x - x0 - 1
}

func pixelWidth(text string) int {
	n := 0
	for _, r := range strings.ToUpper(text) {
		if g, ok := pixelGlyphs[r]; ok {
			n += len(g[0]) + 1
		}
	}
	return max(n-1, 0)
}

// pixelWords breaks a name into at most two lines of at most nine letters, by words, dropping what does not fit.
func pixelWords(name string) []string {
	var keep []rune
	for _, r := range strings.ToUpper(name) {
		if _, ok := pixelGlyphs[r]; ok || unicode.IsSpace(r) {
			keep = append(keep, r)
		}
	}
	var lines []string
	for _, w := range strings.Fields(string(keep)) {
		w = firstRunes(w, 9)
		switch n := len(lines); {
		case n > 0 && len([]rune(lines[n-1]))+1+len([]rune(w)) <= 9:
			lines[n-1] += " " + w
		case n < 2:
			lines = append(lines, w)
		}
	}
	return lines
}

func firstRunes(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		r = r[:n]
	}
	return string(r)
}

// seeded is a small deterministic stream, so a brand always gets the same artwork.
type seeded uint32

func seedOf(s string) seeded {
	h := fnv.New32a()
	h.Write([]byte(s))
	return seeded(h.Sum32() | 1)
}

func (s *seeded) next(n int) int {
	*s ^= *s << 13
	*s ^= *s >> 17
	*s ^= *s << 5
	return int(uint32(*s) % uint32(n))
}

// cdShapes scatters the loose shapes of the Config art: tilted blocks and rosettes of ellipses in the margins either side of the wordmark.
func cdShapes(seed string, w, h, x0, x1 float64) string {
	rnd := seedOf(seed)
	var b strings.Builder
	block := func(x, y, size float64) {
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" transform="rotate(%d %.1f %.1f)"/>`, x, y, size, size*(.75+float64(rnd.next(4))/10), rnd.next(60)-30, x+size/2, y+size/2)
	}
	rosette := func(cx, cy float64) {
		for k := range 7 {
			ex, ey := cx+4.8*cosd(k*51), cy+4.8*sind(k*51)
			fmt.Fprintf(&b, `<ellipse cx="%.1f" cy="%.1f" rx="6" ry="3.2" transform="rotate(%d %.1f %.1f)"/>`, ex, ey, k*51+rnd.next(20), ex, ey)
		}
	}
	lm, rm := x0-2, w-x1-2
	if lm > 8 {
		block(2+float64(rnd.next(int(lm-8))), h*.55+float64(rnd.next(int(h*.25))), 7+float64(rnd.next(5)))
		block(2+float64(rnd.next(int(lm-8))), h*.12+float64(rnd.next(int(h*.2))), 5+float64(rnd.next(4)))
	}
	if rm > 18 {
		rosette(x1+2+rm*.38, h*.62)
		block(x1+2+rm*.6, h*.12+float64(rnd.next(int(h*.2))), 11+float64(rnd.next(5)))
		block(x1+2+rm*.12, h*.1, 6+float64(rnd.next(4)))
		rosette(x1+2+rm*.7, h*.36)
	}
	return b.String()
}

// cdStageArt is the colour field of the first screen: the wordmark in block letters with the loose shapes around it.
func cdStageArt(name, seed string) string {
	const w, h = 160.0, 60.0
	lines := pixelWords(name)
	if len(lines) == 0 {
		lines = []string{"T12"}
	}
	cols := 0
	for _, l := range lines {
		cols = max(cols, pixelWidth(l))
	}
	rows := 7*len(lines) + len(lines) - 1
	cell := min(108/float64(cols), 42/float64(rows), 3.9)
	tw, th := float64(cols)*cell, float64(rows)*cell
	ox, oy := 7.0, (h-th)/2+3
	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="cd-art" viewBox="0 0 %.0f %.0f" preserveAspectRatio="xMidYMax meet" aria-hidden="true" focusable="false">`, w, h)
	b.WriteString(cdShapes(seed, w, h, ox, ox+tw))
	fmt.Fprintf(&b, `<g class="wm" transform="translate(%.2f %.2f) scale(%.3f)">`, ox, oy, cell)
	for i, l := range lines {
		d, _ := pixelLine(l, 0, i*8)
		fmt.Fprintf(&b, `<path d="%s"/>`, d)
	}
	b.WriteString(`</g></svg>`)
	return b.String()
}

// cdPlateArt is a schedule card's picture: the slot in block type on one of the theme's colours, with a loose shape or two.
func cdPlateArt(text, seed string) string {
	const w, h = 160.0, 90.0
	text = firstRunes(strings.ToUpper(strings.TrimSpace(text)), 8)
	if pixelWidth(text) == 0 {
		text = "-"
	}
	cols := pixelWidth(text)
	cell := min(104/float64(cols), 5.2)
	tw, th := float64(cols)*cell, 7*cell
	ox, oy := (w-tw)/2, (h-th)/2
	d, _ := pixelLine(text, 0, 0)
	rnd := seedOf(seed)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="cd-art" viewBox="0 0 %.0f %.0f" preserveAspectRatio="xMidYMid slice" aria-hidden="true" focusable="false">`, w, h)
	for range 3 {
		x, y, s := 6+float64(rnd.next(int(w-30))), 4+float64(rnd.next(int(h-24))), 7+float64(rnd.next(9))
		if x+s > ox-2 && x < ox+tw+2 && y+s > oy-2 && y < oy+th+2 {
			continue
		}
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" transform="rotate(%d %.1f %.1f)"/>`, x, y, s, s, rnd.next(50)-25, x+s/2, y+s/2)
	}
	fmt.Fprintf(&b, `<g class="wm" transform="translate(%.2f %.2f) scale(%.3f)"><path d="%s"/></g></svg>`, ox, oy, cell, d)
	return b.String()
}

func cosd(deg int) float64 { return math.Cos(float64(deg) * math.Pi / 180) }
func sind(deg int) float64 { return math.Sin(float64(deg) * math.Pi / 180) }
