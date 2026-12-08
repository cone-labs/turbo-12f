package access

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
)

type Axis struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Low   string `json:"low"`
	High  string `json:"high"`
}

var Axes = []Axis{
	{"risk", "Risk", "Careful", "Bold"},
	{"pace", "Pace", "Polish first", "Ship fast"},
	{"basis", "Basis", "Gut feel", "Evidence"},
	{"autonomy", "Delegation", "Check with me", "Just handle it"},
	{"detail", "Detail", "Big picture", "Every detail"},
	{"look", "Design", "Minimal", "Rich"},
	{"voice", "Voice", "Casual", "Formal"},
	{"brevity", "Words", "Short", "Thorough"},
	{"novelty", "Taste for new", "Familiar", "Adventurous"},
	{"structure", "Structure", "Flexible", "Planned"},
	{"warmth", "Warmth", "Reserved", "Warm"},
	{"directness", "Directness", "Gentle", "Blunt"},
	{"motion", "Motion", "Still", "Lively"},
	{"tempo", "Pace of motion", "Unhurried", "Snappy"},
}

func AxisByID(id string) (Axis, bool) {
	i := slices.IndexFunc(Axes, func(a Axis) bool { return a.ID == id })
	if i < 0 {
		return Axis{}, false
	}
	return Axes[i], true
}

const (
	SourceHabit   = "habit"
	SourceGame    = "game"
	SourceVerdict = "verdict"
	SourceGuess   = "guess"
	SourceSelf    = "self"
)

const (
	MaxSignals     = 400
	MaxVoice       = 6
	MaxVoiceLen    = 200
	MaxFavourite   = 40
	selfWeight     = 10.0
	middleWeight   = 2 * selfWeight
	priorWeight    = 1.0
	confidenceHalf = 3.0
	gameWeightCap  = 2.4
	guessWeight    = 3.0
	maxPortrait    = 6
)

type Signal struct {
	Key    string  `json:"key"`
	Axis   string  `json:"axis"`
	Value  float64 `json:"value"`
	Weight float64 `json:"weight"`
	Source string  `json:"source"`
	Note   string  `json:"note,omitempty"`
	At     string  `json:"at"`
}

type Reading struct {
	Axis       Axis    `json:"axis"`
	Score      float64 `json:"score"`
	Confidence float64 `json:"confidence"`
	Signals    int     `json:"signals"`
	Lean       string  `json:"lean"`
}

const (
	LeanLow    = "low"
	LeanMiddle = "middle"
	LeanHigh   = "high"
	leanAt     = 0.25
)

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func (p UserProfile) Readings() []Reading {
	out := make([]Reading, 0, len(Axes))
	for _, ax := range Axes {
		var sum, weight, spread, game float64
		said := false
		n := 0
		for _, s := range p.Signals {
			if s.Axis != ax.ID || s.Weight <= 0 {
				continue
			}
			sum += s.Value * s.Weight
			spread += math.Abs(s.Value) * s.Weight
			weight += s.Weight
			if s.Source == SourceGame {
				game += s.Weight
			}
			said = said || s.Source == SourceSelf
			n++
		}
		r := Reading{Axis: ax, Signals: n, Lean: LeanMiddle}
		if weight > 0 {
			r.Score = round2(clamp(sum/(weight+priorWeight), -1, 1))
			trusted := weight - game + math.Min(game, gameWeightCap)
			agreement := 1.0
			if !said && spread > 0 {
				agreement = math.Abs(sum) / spread
			}
			r.Confidence = round2(trusted / (trusted + confidenceHalf) * agreement)
		}
		switch {
		case r.Score <= -leanAt:
			r.Lean = LeanLow
		case r.Score >= leanAt:
			r.Lean = LeanHigh
		}
		out = append(out, r)
	}
	return out
}

func (p UserProfile) Known() float64 {
	if len(Axes) == 0 {
		return 0
	}
	n := 0
	for _, r := range p.Readings() {
		if r.Confidence >= 0.5 {
			n++
		}
	}
	return round2(float64(n) / float64(len(Axes)))
}

var sentences = map[string][2]string{
	"risk":       {"You would rather take the safe road and ask before anything hard to undo.", "You would rather move and fix forward than wait for certainty."},
	"pace":       {"You like it right before it goes out, even if that costs a day.", "You like things shipped, with small flaws fixed after."},
	"basis":      {"You trust your gut about people and taste more than a chart.", "You want a number or a test before you commit."},
	"autonomy":   {"You want to be asked on anything that matters.", "You would rather it was handled, and told afterwards."},
	"detail":     {"You look at the whole picture and let the small things go.", "You notice the small things and want them right."},
	"look":       {"You like it quiet, clear and uncluttered.", "You like it rich, lively and full of character."},
	"voice":      {"You write the way you talk: short, warm and easy.", "You write precisely and politely, like a letter."},
	"brevity":    {"You say it in a few words.", "You explain properly, with the why."},
	"novelty":    {"You trust what is proven and familiar.", "You like to try the thing nobody has tried."},
	"structure":  {"You keep plans loose and adapt as you go.", "You like a plan, and you stick to it."},
	"warmth":     {"You keep it professional and to the point.", "You put people first and let it show."},
	"directness": {"You soften hard news and choose your moment.", "You say the hard thing plainly."},
	"motion":     {"You like it still: change that just happens, nothing that moves for show.", "You like it alive: things that ease, spring and settle."},
	"tempo":      {"You like motion slow and soft, with room to be seen.", "You like motion quick and out of the way."},
}

var middleSentences = map[string]string{
	"risk": "On risk you sit in the middle: routine things go, costly ones get a question.",
	"pace": "On pace you balance: not rushed, not endlessly polished.",
}

func (p UserProfile) SaidOf(axis string) string {
	for _, s := range p.Signals {
		if s.Axis == axis && s.Source == SourceSelf && s.Weight > 0 {
			switch {
			case s.Value < 0:
				return LeanLow
			case s.Value > 0:
				return LeanHigh
			}
			return LeanMiddle
		}
	}
	return ""
}

func Sentence(axis string, high bool) string {
	if high {
		return sentences[axis][1]
	}
	return sentences[axis][0]
}

func (p UserProfile) Portrait() []string {
	type line struct {
		strength float64
		text     string
	}
	var lines []line
	for _, r := range p.Readings() {
		if r.Confidence < 0.25 {
			continue
		}
		strength := math.Abs(r.Score) * r.Confidence
		switch r.Lean {
		case LeanLow:
			lines = append(lines, line{strength, sentences[r.Axis.ID][0]})
		case LeanHigh:
			lines = append(lines, line{strength, sentences[r.Axis.ID][1]})
		default:
			if s, ok := middleSentences[r.Axis.ID]; ok && r.Confidence >= 0.4 {
				lines = append(lines, line{strength, s})
			}
		}
	}
	slices.SortStableFunc(lines, func(a, b line) int { return -cmp.Compare(a.strength, b.strength) })
	var out []string
	for _, l := range lines[:min(len(lines), maxPortrait)] {
		out = append(out, l.text)
	}
	return out
}

func (p UserProfile) Why(axis string, n int) []Signal {
	var sigs []Signal
	for _, s := range p.Signals {
		if s.Axis == axis && s.Weight > 0 {
			sigs = append(sigs, s)
		}
	}
	slices.SortStableFunc(sigs, func(a, b Signal) int {
		if a.Source == SourceSelf && b.Source != SourceSelf {
			return -1
		}
		if b.Source == SourceSelf && a.Source != SourceSelf {
			return 1
		}
		return cmp.Or(cmp.Compare(b.Weight*math.Abs(b.Value), a.Weight*math.Abs(a.Value)), strings.Compare(b.At, a.At))
	})
	return sigs[:min(len(sigs), n)]
}

type SourceReading struct {
	Source string
	Value  float64
	Weight float64
}

func (p UserProfile) Sources(axis string) []SourceReading {
	out := []SourceReading{}
	for _, src := range []string{SourceGame, SourceHabit, SourceVerdict, SourceGuess, SourceSelf} {
		var sum, w float64
		for _, s := range p.Signals {
			if s.Axis == axis && s.Source == src && s.Weight > 0 {
				sum += s.Value * s.Weight
				w += s.Weight
			}
		}
		if w > 0 {
			out = append(out, SourceReading{Source: src, Value: round2(sum / w), Weight: round2(w)})
		}
	}
	return out
}

func (s Signal) valid() error {
	if _, ok := AxisByID(s.Axis); !ok {
		return fmt.Errorf("%q is not something the Observer reads: %w", s.Axis, ErrBadInput)
	}
	if strings.TrimSpace(s.Key) == "" || s.Weight <= 0 || math.IsNaN(s.Value) || math.IsNaN(s.Weight) {
		return fmt.Errorf("a signal needs a key, a value and a weight: %w", ErrBadInput)
	}
	return nil
}

func (p *UserProfile) AddSignals(at string, sigs ...Signal) error {
	for _, s := range sigs {
		s.Value, s.Weight, s.At = round2(clamp(s.Value, -1, 1)), round2(s.Weight), at
		s.Note = clampRunes(s.Note, 200)
		if err := s.valid(); err != nil {
			return err
		}
		if i := slices.IndexFunc(p.Signals, func(x Signal) bool { return x.Key == s.Key }); i >= 0 {
			p.Signals[i] = s
		} else {
			p.Signals = append(p.Signals, s)
		}
	}
	for len(p.Signals) > MaxSignals {
		i := slices.IndexFunc(p.Signals, func(x Signal) bool { return x.Source != SourceSelf })
		if i < 0 {
			break
		}
		p.Signals = slices.Delete(p.Signals, i, i+1)
	}
	return nil
}

func (p *UserProfile) SetSelf(at, axis string, value float64) error {
	if _, ok := AxisByID(axis); !ok {
		return fmt.Errorf("%q is not something the Observer reads: %w", axis, ErrBadInput)
	}
	key := "self:" + axis
	p.Signals = slices.DeleteFunc(p.Signals, func(s Signal) bool { return s.Key == key })
	if value == 0 {
		return nil
	}
	return p.AddSignals(at, Signal{Key: key, Axis: axis, Value: value, Weight: selfWeight, Source: SourceSelf, Note: "you said so"})
}

func (p *UserProfile) SayMiddle(at, axis string) error {
	if _, ok := AxisByID(axis); !ok {
		return fmt.Errorf("%q is not something the Observer reads: %w", axis, ErrBadInput)
	}
	key := "self:" + axis
	p.Signals = slices.DeleteFunc(p.Signals, func(s Signal) bool { return s.Key == key })
	return p.AddSignals(at, Signal{Key: key, Axis: axis, Value: 0, Weight: middleWeight, Source: SourceSelf, Note: "you said in between"})
}

func (p *UserProfile) AnswerGuess(at, axis string, high, thatsMe bool) error {
	if _, ok := AxisByID(axis); !ok {
		return fmt.Errorf("%q is not something the Observer reads: %w", axis, ErrBadInput)
	}
	toward := 1.0
	if high != thatsMe {
		toward = -1
	}
	note := "You said \u201cthat's me\u201d to a guess"
	if !thatsMe {
		note = "You said \u201cnot really\u201d to a guess"
	}
	return p.AddSignals(at, Signal{Key: "guess:" + axis, Axis: axis, Value: toward, Weight: guessWeight, Source: SourceGuess, Note: note})
}

func (p *UserProfile) ClearAxis(axis string) {
	p.Signals = slices.DeleteFunc(p.Signals, func(s Signal) bool { return s.Axis == axis })
}

func (p *UserProfile) AddVoice(sample string) {
	sample = clampRunes(strings.Join(strings.Fields(sample), " "), MaxVoiceLen)
	if sample == "" || slices.Contains(p.Voice, sample) {
		return
	}
	p.Voice = append(p.Voice, sample)
	if len(p.Voice) > MaxVoice {
		p.Voice = p.Voice[len(p.Voice)-MaxVoice:]
	}
}

type Favourite struct {
	Key string `json:"key"`
	Tag string `json:"tag"`
}

func (f *Favourite) UnmarshalJSON(b []byte) error {
	var tag string
	if err := json.Unmarshal(b, &tag); err == nil {
		*f = Favourite{Key: "tag:" + tag, Tag: tag}
		return nil
	}
	type plain Favourite
	return json.Unmarshal(b, (*plain)(f))
}

func (p *UserProfile) AddFavourites(favs ...Favourite) {
	for _, f := range favs {
		f.Tag = clampRunes(f.Tag, 60)
		if f.Tag == "" || f.Key == "" {
			continue
		}
		p.Favourites = slices.DeleteFunc(p.Favourites, func(x Favourite) bool { return x.Key == f.Key })
		p.Favourites = append(p.Favourites, f)
	}
	if len(p.Favourites) > MaxFavourite {
		p.Favourites = p.Favourites[len(p.Favourites)-MaxFavourite:]
	}
}

func (p UserProfile) FavouriteTags() []string {
	var out []string
	for _, f := range p.Favourites {
		if !slices.Contains(out, f.Tag) {
			out = append(out, f.Tag)
		}
	}
	return out
}

func (p *UserProfile) RecordPlay(game, at string) {
	if p.Plays == nil {
		p.Plays = map[string]string{}
	}
	p.Plays[game] = at
}

func (p UserProfile) hasTaste() bool {
	return len(p.Signals) > 0 || len(p.Voice) > 0 || len(p.Favourites) > 0
}

func (p UserProfile) traitsForPrompt() []map[string]any {
	var out []map[string]any
	for _, r := range p.Readings() {
		if r.Confidence < 0.2 {
			continue
		}
		leans := "in the middle"
		switch r.Lean {
		case LeanLow:
			leans = strings.ToLower(r.Axis.Low)
		case LeanHigh:
			leans = strings.ToLower(r.Axis.High)
		}
		out = append(out, map[string]any{
			"trait":      r.Axis.ID,
			"between":    strings.ToLower(r.Axis.Low) + " and " + strings.ToLower(r.Axis.High),
			"leans":      leans,
			"score":      r.Score,
			"confidence": r.Confidence,
			"signals":    r.Signals,
		})
	}
	return out
}

func (p *UserProfile) ClearGame(game string) {
	prefix := "game:" + game
	p.Signals = slices.DeleteFunc(p.Signals, func(s Signal) bool {
		return s.Key == prefix || strings.HasPrefix(s.Key, prefix+":")
	})
	p.Favourites = slices.DeleteFunc(p.Favourites, func(f Favourite) bool { return strings.HasPrefix(f.Key, prefix+":") })
}

func (s Store) RecordPlay(email, game string, res PlayResult) (UserProfile, error) {
	at := s.now().UTC().Format("2006-01-02T15:04:05Z")
	return s.editProfile(email, func(p *UserProfile) error {
		p.ClearGame(game)
		if err := p.AddSignals(at, res.Signals...); err != nil {
			return err
		}
		p.AddFavourites(res.Favourites...)
		p.AddVoice(res.Voice)
		p.RecordPlay(game, at)
		return nil
	})
}

func (s Store) EditTaste(email string, edit func(p *UserProfile, at string) error) (UserProfile, error) {
	at := s.now().UTC().Format("2006-01-02T15:04:05Z")
	return s.editProfile(email, func(p *UserProfile) error { return edit(p, at) })
}
