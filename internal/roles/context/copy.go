package rolecontext

import (
	"regexp"
	"slices"
	"strings"

	"github.com/huyle-gradion/turbo-12f/internal/spec"
)

// The quoted words start and end with a non-space character, so an inch mark (a 27" screen) cannot pair with the next
// real quote and capture the text between them.
var quotedCopy = regexp.MustCompile(`"([^"\s][^"\n]{2,198}[^"\s])"|“([^”\s][^”\n]{2,198}[^”\s])”`)

// roledCopy is a quote the person gave a screen role ("a field with the placeholder "Add a task for today"").
var roledCopy = regexp.MustCompile(`(?i)\b(placeholder|label(?:led)?|button|link|heading|badge|message|footer|title)\W+(?:\w+\W+){0,2}?$`)

var foldSpace = regexp.MustCompile(`\s+`)

func foldCopy(s string) string {
	s = strings.NewReplacer("—", "-", "–", "-", "’", "'", "“", `"`, "”", `"`).Replace(strings.ToLower(s))
	return foldSpace.ReplaceAllString(s, " ")
}

// missingRoledCopy lists the words the person quoted for a screen role that no requirement or scenario carries, and
// for a placeholder or a label, carries without that role in front of it. A business-mode spec turned the person's
// placeholder "Add a task for today" into the field's label and dropped the quote from every requirement; the builders
// followed the spec and the client's own field was never on screen.
func missingRoledCopy(c spec.Change, said []string) []string {
	var corpus strings.Builder
	for _, cp := range c.Capabilities {
		for _, r := range cp.Requirements {
			corpus.WriteString(r.Text + "\n")
			for _, s := range r.Scenarios {
				for _, clause := range slices.Concat(s.Given, s.When, s.Then) {
					corpus.WriteString(clause + "\n")
				}
			}
		}
	}
	text := foldCopy(corpus.String())
	var missing []string
	seen := map[string]bool{}
	for _, t := range said {
		for _, at := range quotedCopy.FindAllStringSubmatchIndex(t, -1) {
			role := roledCopy.FindStringSubmatch(t[max(0, at[0]-40):at[0]])
			if role == nil {
				continue
			}
			q := ""
			if at[2] >= 0 {
				q = t[at[2]:at[3]]
			} else {
				q = t[at[4]:at[5]]
			}
			key := foldCopy(q)
			if seen[key] {
				continue
			}
			seen[key] = true
			// A placeholder and a label are both words in a field; only the role tells the builder which one it is.
			kind := strings.ToLower(role[1])
			strict := kind == "placeholder" || kind == "label"
			if !carries(text, key, kind, strict) {
				missing = append(missing, kind+` "`+q+`"`)
			}
		}
	}
	return missing
}

// carries reports whether text holds q, and when strict, holds it with the role word in the 40 characters before it.
func carries(text, q, role string, strict bool) bool {
	for i := strings.Index(text, q); i >= 0; {
		if !strict || strings.Contains(text[max(0, i-40):i], role) {
			return true
		}
		next := strings.Index(text[i+1:], q)
		if next < 0 {
			break
		}
		i += next + 1
	}
	return false
}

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
