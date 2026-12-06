package rolecontext

import (
	"regexp"
	"strings"

	"github.com/huyle-gradion/turbo-12f/internal/spec"
)

// The quoted words start and end with a non-space character, so an inch mark (a 27" screen) cannot pair with the next
// real quote and capture the text between them.
var quotedCopy = regexp.MustCompile(`"([^"\s][^"\n]{2,198}[^"\s])"|“([^”\s][^”\n]{2,198}[^”\s])”`)

// copyFixer puts back the person's exact characters wherever the draft repeats words they quoted with a different dash,
// apostrophe or spacing. The model writing the spec turned "+10 coins — all tasks done today!" into
// "+10 coins - all tasks done today!"; the builders copied the spec, so the client's own message never reached the screen.
func copyFixer(said []string) func(string) string {
	type variant struct {
		re    *regexp.Regexp
		exact string
	}
	var vs []variant
	seen := map[string]bool{}
	for _, text := range said {
		for _, m := range quotedCopy.FindAllStringSubmatch(text, -1) {
			q := m[1] + m[2]
			if seen[q] || !strings.ContainsAny(q, "—–-'’ ") {
				continue
			}
			seen[q] = true
			var b strings.Builder
			for _, r := range q {
				switch r {
				case '—', '–', '-':
					b.WriteString(`[-–—]`)
				case '\'', '’':
					b.WriteString(`['’]`)
				case ' ':
					b.WriteString(`\s+`)
				default:
					b.WriteString(regexp.QuoteMeta(string(r)))
				}
			}
			vs = append(vs, variant{regexp.MustCompile(b.String()), q})
		}
	}
	return func(s string) string {
		for _, v := range vs {
			s = v.re.ReplaceAllLiteralString(s, v.exact)
		}
		return s
	}
}

func restoreQuotedCopy(c *spec.Change, mh *spec.MustHaves, said []string) {
	fix := copyFixer(said)
	fixAll := func(lines []string) {
		for i := range lines {
			lines[i] = fix(lines[i])
		}
	}
	for _, m := range []*spec.MustHaves{&c.MustHaves, mh} {
		for _, f := range []*spec.MustHave{&m.Goal, &m.Users, &m.Pages, &m.CoreJourney, &m.Look, &m.OutOfScope} {
			f.Text = fix(f.Text)
		}
	}
	c.Design = fix(c.Design)
	for ci := range c.Capabilities {
		for ri := range c.Capabilities[ci].Requirements {
			r := &c.Capabilities[ci].Requirements[ri]
			r.Text = fix(r.Text)
			for si := range r.Scenarios {
				s := &r.Scenarios[si]
				fixAll(s.Given)
				fixAll(s.When)
				fixAll(s.Then)
			}
		}
	}
}
