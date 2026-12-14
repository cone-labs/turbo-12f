package ui

import (
	"regexp"
	"strings"
)

type sitePool struct {
	own  []string
	more []string
	used map[string]bool
	next int
}

type siteWords struct {
	pools map[string]*sitePool
}

var siteFigure = regexp.MustCompile(`\d`)

func (c *mockCtx) siteWords() *siteWords {
	s, spec := c.scr, c.spec
	titles := make([]string, 0, len(s.Items))
	var texts, metas, figures []string
	for _, it := range s.Items {
		titles = append(titles, it.Title)
		if it.Text != "" {
			texts = append(texts, it.Text)
		}
		if it.Meta != "" {
			if siteFigure.MatchString(it.Meta) {
				figures = append(figures, it.Meta)
			} else {
				metas = append(metas, it.Meta)
			}
		}
	}
	names := make([]string, 0, len(spec.Screens))
	for _, sc := range spec.Screens {
		names = append(names, sc.Name)
	}
	var cp struct{ headings, lines, labels, actions, names, values []string }
	if s.Copy != nil {
		cp.headings, cp.lines, cp.labels = s.Copy.Headings, s.Copy.Lines, s.Copy.Labels
		cp.actions, cp.names, cp.values = s.Copy.Actions, s.Copy.Names, s.Copy.Values
	}
	next := ""
	if c.idx+1 < len(spec.Screens) {
		next = spec.Screens[c.idx+1].Name
	}
	lede := []string{s.Tagline}
	if strings.TrimSpace(s.Tagline) == "" {
		lede = texts
		if len(lede) > 0 {
			lede = lede[:1]
		}
	}
	marks := cp.names
	if len(marks) == 0 {
		seen := map[string]bool{}
		for _, w := range append(append([]string{}, titles...), names...) {
			if f := strings.Fields(w); len(f) > 0 && !seen[strings.ToLower(f[0])] && len(f[0]) <= 14 {
				seen[strings.ToLower(f[0])] = true
				marks = append(marks, f[0])
			}
		}
	}
	p := map[string]*sitePool{
		"brand":    {own: []string{spec.Brand}},
		"title":    {own: []string{s.Headline, s.Name}},
		"lede":     {own: lede, more: cp.lines},
		"display":  {own: titles, more: append([]string{s.Headline}, cp.headings...)},
		"heading":  {own: titles, more: cp.headings},
		"para":     {own: texts, more: cp.lines},
		"cta":      {own: []string{s.Cta, next}, more: cp.actions},
		"eyebrow":  {own: []string{s.Eyebrow, s.Name}, more: cp.labels},
		"nav":      {own: names, more: cp.labels},
		"footer":   {own: append(append([]string{}, names...), spec.Brand), more: cp.labels},
		"wordmark": {more: marks},
		"text":     {own: metas, more: append(append([]string{}, cp.labels...), titles...)},
		"value":    {own: figures, more: cp.values},
	}
	for role, pool := range p {
		pool.own = nonEmpty(pool.own)
		pool.more = nonEmpty(pool.more)
		pool.used = map[string]bool{}
		if len(pool.own)+len(pool.more) == 0 {
			p[role] = nil
		}
	}
	fallback := nonEmpty([]string{s.Headline, spec.Brand, s.Name, s.ID})
	for role, pool := range p {
		if pool == nil {
			p[role] = &sitePool{own: fallback, used: map[string]bool{}}
		}
	}
	return &siteWords{pools: p}
}

func nonEmpty(in []string) []string {
	var out []string
	for _, s := range in {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func (w *siteWords) pick(role string, want int) string {
	pool := w.pools[role]
	if pool == nil {
		pool = w.pools["text"]
	}
	if role == "nav" || role == "wordmark" || role == "brand" {
		all := append(append([]string{}, pool.own...), pool.more...)
		if len(all) == 0 {
			return ""
		}
		s := all[pool.next%len(all)]
		pool.next++
		return s
	}
	for _, s := range pool.own {
		if !pool.used[s] && fits(s, want) {
			pool.used[s] = true
			return clipWords(s, max(want*2+12, 24))
		}
	}
	best, bestAt := "", -1
	for i, s := range pool.more {
		if pool.used[s] {
			continue
		}
		if bestAt < 0 || absInt(len(s)-want) < absInt(len(best)-want) {
			best, bestAt = s, i
		}
	}
	if bestAt < 0 {
		pool.used = map[string]bool{}
		all := append(append([]string{}, pool.own...), pool.more...)
		for _, s := range all {
			if bestAt < 0 || absInt(len(s)-want) < absInt(len(best)-want) {
				best, bestAt = s, 0
			}
		}
	}
	pool.used[best] = true
	return clipWords(best, max(want*2+12, 24))
}

func fits(s string, want int) bool {
	return len(s) <= want*3+16 && len(s)*3+16 >= want
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func clipWords(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	cut := strings.LastIndex(s[:limit], " ")
	if cut < limit/2 {
		cut = limit
	}
	return strings.TrimRight(s[:cut], " ,;:-")
}

func (t *siteTemplate) fill(c *mockCtx) []string {
	k := c.siteWords()
	out := make([]string, len(t.slots))
	for _, g := range t.groups {
		first := t.slots[g[0]]
		total := 0
		for _, i := range g {
			total += t.slots[i].Len
		}
		if first.Role == "nav" && first.Nav != nil {
			if pool := k.pools["nav"]; pool != nil {
				all := append(append([]string{}, pool.own...), pool.more...)
				out[g[0]] = all[*first.Nav%len(all)]
				continue
			}
		}
		text := k.pick(first.Role, total)
		if len(g) == 1 {
			out[g[0]] = text
			continue
		}
		words := strings.Fields(text)
		at := 0
		for n, i := range g {
			share := len(words) - at
			if n < len(g)-1 {
				share = max(1, (t.slots[i].Len*len(words)+total/2)/max(total, 1))
				share = min(share, len(words)-at)
			}
			out[i] = strings.Join(words[at:at+share], " ")
			at += share
		}
	}
	return out
}
