package scoreboard

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
)

type Concept struct {
	Label   string   `json:"label"`
	Journey string   `json:"core_journey"`
	Genres  []string `json:"genres"`
}

type Pair struct {
	A       string   `json:"a"`
	B       string   `json:"b"`
	Overlap float64  `json:"overlap"`
	Shared  []string `json:"shared_genres"`
	Same    bool     `json:"same_idea"`
}

type Diversity struct {
	Concepts []Concept `json:"concepts"`
	Pairs    []Pair    `json:"pairs"`
	Distinct int       `json:"distinct_ideas"`
}

const sameIdeaOverlap = 0.5

var genres = map[string][]string{
	"snowball-fight": {"snowball", "snowballs", "throw", "throws", "pelt", "pelting"},
	"sleigh-chase":   {"sleigh", "reindeer", "chase", "chased", "deliver", "delivery", "rooftop", "rooftops"},
	"catch-falling":  {"catch", "catching", "falling", "falls", "collect", "collecting"},
	"runner":         {"run", "running", "runner", "jump", "jumping", "obstacles", "endless"},
	"puzzle":         {"puzzle", "puzzles", "match", "matching", "memory", "solve", "riddle", "riddles", "rearrange"},
	"quiz":           {"quiz", "trivia", "questions"},
	"builder":        {"decorate", "decorating", "build", "building", "craft", "crafting", "bake", "baking"},
	"board":          {"board", "cards", "bingo", "dice"},
	"rhythm":         {"rhythm", "beat", "beats", "music", "melody"},
	"shooter":        {"shoot", "shooting", "aim", "aiming", "target", "targets"},
}

var wordRe = regexp.MustCompile(`[a-z0-9]+`)

var stop = map[string]bool{
	"the": true, "and": true, "for": true, "with": true, "then": true, "that": true, "this": true, "from": true,
	"you": true, "your": true, "can": true, "are": true, "will": true, "into": true, "out": true, "all": true,
	"see": true, "has": true, "have": true, "their": true, "they": true, "each": true, "his": true, "her": true,
	"its": true, "one": true, "per": true, "off": true, "who": true, "get": true, "gets": true, "back": true,
}

func words(text string) map[string]bool {
	out := map[string]bool{}
	for _, w := range wordRe.FindAllString(strings.ToLower(text), -1) {
		if len(w) >= 3 && !stop[w] {
			out[w] = true
		}
	}
	return out
}

func Overlap(a, b string) float64 {
	wa, wb := words(a), words(b)
	if len(wa) == 0 || len(wb) == 0 {
		return 0
	}
	shared := 0
	for w := range wa {
		if wb[w] {
			shared++
		}
	}
	return float64(shared) / float64(len(wa)+len(wb)-shared)
}

func GenresOf(text string) []string {
	ws := words(text)
	var out []string
	for g, keys := range genres {
		for _, k := range keys {
			if ws[k] {
				out = append(out, g)
				break
			}
		}
	}
	sort.Strings(out)
	return out
}

func Diverse(cs []Concept) Diversity {
	d := Diversity{Concepts: cs}
	for i := range cs {
		cs[i].Genres = GenresOf(cs[i].Journey)
	}
	parent := make([]int, len(cs))
	for i := range parent {
		parent[i] = i
	}
	find := func(i int) int {
		for parent[i] != i {
			i = parent[i]
		}
		return i
	}
	for i := range cs {
		for j := i + 1; j < len(cs); j++ {
			p := Pair{A: cs[i].Label, B: cs[j].Label, Overlap: Overlap(cs[i].Journey, cs[j].Journey)}
			for _, g := range cs[i].Genres {
				if slices.Contains(cs[j].Genres, g) {
					p.Shared = append(p.Shared, g)
				}
			}
			p.Same = len(p.Shared) > 0 || p.Overlap >= sameIdeaOverlap
			if p.Same {
				parent[find(j)] = find(i)
			}
			d.Pairs = append(d.Pairs, p)
		}
	}
	for i := range cs {
		if find(i) == i {
			d.Distinct++
		}
	}
	return d
}

func (d Diversity) String() string {
	var b strings.Builder
	for _, c := range d.Concepts {
		fmt.Fprintf(&b, "%s  genres: %s\n  %s\n", c.Label, listOrNone(c.Genres), c.Journey)
	}
	b.WriteString("\n")
	for _, p := range d.Pairs {
		verdict := "different idea"
		if p.Same {
			verdict = "same idea"
		}
		fmt.Fprintf(&b, "%s vs %s: word overlap %.0f%%, shared genres: %s => %s\n", p.A, p.B, p.Overlap*100, listOrNone(p.Shared), verdict)
	}
	fmt.Fprintf(&b, "\n%d distinct idea(s) in %d run(s)\n", d.Distinct, len(d.Concepts))
	return b.String()
}

func DiverseDirs(dirs []string) (Diversity, error) {
	var cs []Concept
	for _, dir := range dirs {
		c, label, err := LoadDir(dir)
		if err != nil {
			return Diversity{}, err
		}
		cs = append(cs, Concept{Label: label, Journey: c.MustHaves.CoreJourney.Text})
	}
	return Diverse(cs), nil
}
