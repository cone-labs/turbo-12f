package rolecontext

import (
	"regexp"
	"slices"
	"strings"

	"github.com/huyle-gradion/turbo-12f/internal/spec"
)

var quotedCopy = regexp.MustCompile(`"([^"\s][^"\n]{2,198}[^"\s])"|“([^”\s][^”\n]{2,198}[^”\s])”`)

var roledCopy = regexp.MustCompile(`(?i)\b(placeholder|label(?:led)?|button|link|heading|badge|message|footer|title)\W+(?:\w+\W+){0,2}?$`)

var foldSpace = regexp.MustCompile(`\s+`)

func foldCopy(s string) string {
	s = strings.NewReplacer("—", "-", "–", "-", "’", "'", "“", `"`, "”", `"`).Replace(strings.ToLower(s))
	return foldSpace.ReplaceAllString(s, " ")
}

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
			kind := strings.ToLower(role[1])
			strict := kind == "placeholder" || kind == "label"
			if !carries(text, key, kind, strict) {
				missing = append(missing, kind+` "`+q+`"`)
			}
		}
	}
	return missing
}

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
