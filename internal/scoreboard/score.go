package scoreboard

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/cone-labs/turbo-12f/internal/spec"
)

type Ratio struct {
	Have int `json:"have"`
	Of   int `json:"of"`
}

func (r Ratio) NA() bool { return r.Of == 0 }

func (r Ratio) String() string {
	if r.NA() {
		return "n/a"
	}
	return fmt.Sprintf("%d/%d", r.Have, r.Of)
}

type Metrics struct {
	Label    string   `json:"label"`
	Change   string   `json:"change"`
	Legacy   bool     `json:"legacy"`
	Weighed  Ratio    `json:"weighed"`
	Detail   []Pick   `json:"product_defining"`
	Alts     int      `json:"alternatives"`
	Measured Ratio    `json:"outcomes_measurable"`
	Traced   Ratio    `json:"traced"`
	Untested int      `json:"untested_outcomes"`
	Outcomes int      `json:"outcomes"`
	Vibe     int      `json:"vibe"`
	Failed   []string `json:"failed"`
}

type Pick struct {
	Key          string     `json:"key"`
	Basis        spec.Basis `json:"basis"`
	Inferred     bool       `json:"inferred,omitempty"`
	Alternatives int        `json:"alternatives"`
}

func LoadDir(dir string) (spec.Change, string, error) {
	dir = filepath.Clean(dir)
	c, err := spec.LoadDir(dir, filepath.Base(dir))
	return c, Label(dir), err
}

func Label(dir string) string {
	dir = filepath.Clean(dir)
	parent := filepath.Dir(dir)
	if filepath.Base(parent) == "changes" && filepath.Base(filepath.Dir(parent)) == "openspec" {
		if repo := filepath.Base(filepath.Dir(filepath.Dir(parent))); repo != "." && repo != string(filepath.Separator) {
			return repo
		}
	}
	return filepath.Base(dir)
}

func ScoreDir(dir string) (Metrics, error) {
	c, label, err := LoadDir(dir)
	if err != nil {
		return Metrics{}, err
	}
	m := Score(c)
	m.Label = label
	return m, nil
}

func Score(c spec.Change) Metrics {
	legacy := !anyBasis(c.MustHaves)
	m := Metrics{Change: c.ID, Legacy: legacy, Outcomes: len(c.Outcomes)}
	m.Weighed.Of = len(spec.ProductDefiningKeys)
	for _, key := range spec.ProductDefiningKeys {
		mh := c.MustHaves.Get(key)
		p := Pick{Key: key, Basis: mh.Basis}
		if legacy && mh.Given() {
			p.Basis, p.Inferred = InferBasis(mh.Quote), true
		}
		if p.Basis == spec.BasisSaid || p.Basis == spec.BasisChose {
			m.Weighed.Have++
		}
		if !legacy {
			p.Alternatives = len(weighedAlternatives(mh.Alternatives))
			if p.Alternatives >= 2 {
				m.Alts++
			}
		}
		m.Detail = append(m.Detail, p)
	}

	m.Measured.Of = len(c.Outcomes)
	for _, o := range c.Outcomes {
		if Measurable(o.Measure) {
			m.Measured.Have++
		}
	}

	ids := map[string]bool{}
	for _, o := range c.Outcomes {
		ids[o.ID] = true
	}
	tested := map[string]bool{}
	for _, l := range c.Requirements() {
		r := l.Requirement
		served := false
		for _, id := range r.Serves {
			if ids[id] {
				served = true
				if len(r.Scenarios) > 0 {
					tested[id] = true
				}
			}
		}
		if r.Priority != spec.Must && r.Priority != spec.Should || r.Keeps || l.Capability == spec.QualityCapability {
			continue
		}
		if len(c.Outcomes) > 0 {
			m.Traced.Of++
			if served {
				m.Traced.Have++
			}
		}
	}
	for _, o := range c.Outcomes {
		if !tested[o.ID] {
			m.Untested++
		}
	}

	m.Failed = rubric(m)
	m.Vibe = len(m.Failed)
	return m
}

func anyBasis(m spec.MustHaves) bool {
	for _, k := range spec.MustHaveKeys {
		if m.Get(k).Basis != "" {
			return true
		}
	}
	return false
}

func weighedAlternatives(alts []spec.Alternative) []spec.Alternative {
	seen := map[string]bool{}
	var out []spec.Alternative
	for _, a := range alts {
		label := strings.ToLower(strings.Join(strings.Fields(a.Label), " "))
		if label == "" || strings.TrimSpace(a.Tradeoff) == "" || seen[label] {
			continue
		}
		seen[label] = true
		out = append(out, a)
	}
	return out
}

func rubric(m Metrics) []string {
	var failed []string
	for _, p := range m.Detail {
		if p.Basis != spec.BasisSaid && p.Basis != spec.BasisChose {
			failed = append(failed, p.Key+"-not-weighed")
		}
	}
	for _, p := range m.Detail {
		if p.Basis == spec.BasisChose && p.Alternatives < 2 {
			failed = append(failed, p.Key+"-no-alternatives")
		}
	}
	if m.Outcomes == 0 {
		return append(failed, "no-outcomes", "outcomes-not-measurable", "requirements-not-traced", "outcomes-not-tested")
	}
	if m.Measured.Have < m.Measured.Of {
		failed = append(failed, "outcomes-not-measurable")
	}
	if m.Traced.Have < m.Traced.Of {
		failed = append(failed, "requirements-not-traced")
	}
	if m.Untested > 0 {
		failed = append(failed, "outcomes-not-tested")
	}
	return failed
}

var bareAgreement = regexp.MustCompile(`^(?:(?:yes|y|yep|yeah|yup|ok|okay|sure|fine|agreed|go ahead|sounds (?:good|great)|looks (?:good|great)|that works|that is fine|use (?:your|the) suggestions?|accept(?: all)?(?: suggestions?)?|you decide|up to you|your call|not sure|pick (?:the )?best(?: default)?|please|thanks|thank you|perfect|great|good)\b[\s,.!;:-]*)+$`)

func InferBasis(quote string) spec.Basis {
	q := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(quote, "’", "'")))
	q = strings.ReplaceAll(q, "that's", "that is")
	if q == "" || bareAgreement.MatchString(q) {
		return spec.BasisDefaulted
	}
	return spec.BasisSaid
}

var (
	numberRe = regexp.MustCompile(`\d`)
	eventRe  = regexp.MustCompile(`(?i)\b(clicks?|clicked|taps?|tapped|completes?|completed|submits?|submitted|signs? ?up|signed up|reach(?:es|ed)?|opens?|opened|shares?|shared|finish(?:es|ed)?|returns?|returned|plays?|played|buys?|bought|purchases?|orders?|ordered|books?|booked|adds?|added|saves?|saved|sends?|sent|downloads?|downloaded|starts?|started|installs?|installed|log(?:s|ged)? ?in|subscribes?|subscribed|checks? out|calls?)\b`)
)

func Measurable(measure string) bool {
	return numberRe.MatchString(measure) || eventRe.MatchString(measure)
}
