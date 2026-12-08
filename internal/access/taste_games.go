package access

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode"
)

// The warm-ups: short games that show the Observer how a person leans, by what they do and not by what they tick in
// a form. Each lives here, with the meaning of every choice, so the page only draws them and the meaning is in one
// place. A person cannot score a game; they send what they picked and the server reads it.

const (
	GameThisOrThat = "this-or-that"
	GameShipIt     = "ship-it"
	GameBalloons   = "balloons"
	GameSayIt      = "say-it"
	GameMatters    = "what-matters"
	GameFeelIt     = "feel-it"
)

type effect struct {
	axis  string
	value float64
}

type Option struct {
	ID    string            `json:"id"`
	Title string            `json:"title"`
	Hint  string            `json:"hint,omitempty"`
	Style map[string]string `json:"style,omitempty"`

	effects []effect
	tag     string
}

type Round struct {
	ID      string   `json:"id"`
	Prompt  string   `json:"prompt"`
	Options []Option `json:"options"`
}

type Game struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	Blurb   string `json:"blurb"`
	Seconds int    `json:"seconds"`
	// Pick is how many of the options a "pick" game asks for.
	Pick   int     `json:"pick,omitempty"`
	Rounds []Round `json:"rounds,omitempty"`
}

// Games is the catalogue the page draws.
func Games() []Game { return games }

func gameByID(id string) (Game, bool) {
	for _, g := range games {
		if g.ID == id {
			return g, true
		}
	}
	return Game{}, false
}

// PlayInput is what a person sends after a game: round id to the option picked (its id), or for a "pick" game the
// ids it picked joined by commas, the pumps and pops of each balloon, or the free-text line.
type PlayInput struct {
	Picks  map[string]string
	Pumps  []int
	Popped []bool
	Sample string
}

type Stat struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// PlayResult is what a game taught the Observer, ready to record: the signals, what it noticed (plain sentences to
// show the person at once), a few numbers to show beside them, and any favourites and voice sample to keep.
type PlayResult struct {
	Signals []Signal
	Noticed []string
	// Guesses are the lines of Noticed that name a trait, so the person can answer them.
	Guesses    []Guess
	Stats      []Stat
	Favourites []Favourite
	Voice      string
}

const (
	balloonsCount   = 5
	balloonsBest    = 8.0
	balloonsSpread  = 6.0
	balloonsMaxPump = 64
)

func Play(game string, in PlayInput) (PlayResult, error) {
	g, ok := gameByID(game)
	if !ok {
		return PlayResult{}, fmt.Errorf("there is no game called %q: %w", game, ErrBadInput)
	}
	if g.Kind == "balloons" {
		return playBalloons(g, in)
	}
	var res PlayResult
	ev := evidence{}
	for _, r := range g.Rounds {
		ids := strings.Split(strings.ToLower(strings.TrimSpace(in.Picks[r.ID])), ",")
		want := 1
		if g.Kind == "pick" {
			want = g.Pick
		}
		if len(ids) != want || slices.Contains(ids, "") {
			return PlayResult{}, fmt.Errorf("pick %d for %q: %w", want, r.ID, ErrBadInput)
		}
		seen := map[string]bool{}
		for _, id := range ids {
			i := slices.IndexFunc(r.Options, func(o Option) bool { return o.ID == id })
			if i < 0 || seen[id] {
				return PlayResult{}, fmt.Errorf("%q is not a choice for %q: %w", id, r.ID, ErrBadInput)
			}
			seen[id] = true
			o := r.Options[i]
			// One pick is one piece of evidence, however many things it says: its weight is shared out.
			share := 1.0
			if g.Kind == "pick" {
				share = 1.5
			}
			share /= math.Max(1, float64(len(o.effects)))
			for _, e := range o.effects {
				res.Signals = append(res.Signals, Signal{Key: "game:" + g.ID + ":" + r.ID + ":" + o.ID + ":" + e.axis, Axis: e.axis, Value: e.value, Weight: share, Source: SourceGame, Note: g.Title + ": " + o.Title})
				ev.add(e.axis, e.value, o.Title)
			}
			if o.tag != "" {
				res.Favourites = append(res.Favourites, Favourite{Key: "game:" + g.ID + ":" + r.ID, Tag: o.tag})
			}
		}
	}
	if g.Kind == "voice" {
		res.addVoice(in.Sample, ev)
	}
	res.Guesses = ev.noticed()
	for _, g := range res.Guesses {
		res.Noticed = append(res.Noticed, g.Text)
	}
	if g.Kind == "pick" {
		var titles []string
		for _, r := range g.Rounds {
			for _, id := range strings.Split(strings.ToLower(in.Picks[r.ID]), ",") {
				if i := slices.IndexFunc(r.Options, func(o Option) bool { return o.ID == id }); i >= 0 {
					titles = append(titles, strings.ToLower(r.Options[i].Title))
				}
			}
		}
		res.Noticed = append([]string{"You would protect " + strings.Join(titles, ", ") + " first."}, res.Noticed...)
	}
	if len(res.Noticed) == 0 {
		res.Noticed = []string{"Nothing stood out yet. The more you play, the sharper I get."}
	}
	if res.Voice != "" {
		res.Noticed = append(res.Noticed, "I kept your reply as an example of how you write.")
	}
	if len(res.Favourites) > 0 {
		var tags []string
		for _, f := range res.Favourites {
			tags = append(tags, f.Tag)
		}
		more := ""
		if len(tags) > 5 {
			tags, more = tags[:5], ", and more"
		}
		res.Noticed = append(res.Noticed, "I will remember what you like: "+strings.Join(tags, ", ")+more+".")
	}
	return res, nil
}

func (r *PlayResult) addVoice(sample string, ev evidence) {
	sample = strings.TrimSpace(sample)
	if sample == "" {
		return
	}
	r.Voice = sample
	words := len(strings.Fields(sample))
	brev := -0.8
	switch {
	case words > 30:
		brev = 0.8
	case words > 14:
		brev = 0.3
	case words > 6:
		brev = -0.2
	}
	voice := casualness(sample)
	r.Signals = append(r.Signals,
		Signal{Key: "game:" + GameSayIt + ":sample:brevity", Axis: "brevity", Value: brev, Weight: 1.5, Source: SourceGame, Note: "your own line"},
		Signal{Key: "game:" + GameSayIt + ":sample:voice", Axis: "voice", Value: voice, Weight: 1.5, Source: SourceGame, Note: "your own line"},
	)
	ev.add("brevity", brev, "your own line")
	ev.add("voice", voice, "your own line")
}

// casualness reads one line of writing: below zero is casual, above is formal. Whole words only: "they" is not "hey",
// and every script that is not a symbol counts as writing, not as an emoji.
func casualness(s string) float64 {
	words := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '\'' })
	padded := " " + strings.Join(words, " ") + " "
	score := 0.0
	for _, w := range []string{"thank you", "please", "kindly", "regards", "would you", "could you", "sincerely"} {
		if strings.Contains(padded, " "+w+" ") {
			score += 0.4
		}
	}
	for _, w := range []string{"gonna", "wanna", "yep", "nope", "lol", "hey", "hmm", "ok", "ya", "yeah", "cool", "awesome", "btw"} {
		if strings.Contains(padded, " "+w+" ") {
			score -= 0.4
		}
	}
	first := []rune(strings.TrimSpace(s))
	if len(first) > 0 && unicode.IsLower(first[0]) {
		score -= 0.3
	}
	if strings.Contains(s, "!") {
		score -= 0.2
	}
	for _, r := range s {
		if unicode.Is(unicode.So, r) {
			score -= 0.4
			break
		}
	}
	if strings.HasSuffix(strings.TrimSpace(s), ".") {
		score += 0.2
	}
	return clamp(score, -1, 1)
}

func playBalloons(g Game, in PlayInput) (PlayResult, error) {
	if len(in.Pumps) != len(in.Popped) || len(in.Pumps) < 3 || len(in.Pumps) > 8 {
		return PlayResult{}, fmt.Errorf("send the pumps and pops of 3 to 8 balloons: %w", ErrBadInput)
	}
	var kept, keptN, popped int
	for i, p := range in.Pumps {
		if p < 0 || p > balloonsMaxPump {
			return PlayResult{}, fmt.Errorf("a balloon cannot take %d pumps: %w", p, ErrBadInput)
		}
		if in.Popped[i] {
			popped++
		} else {
			kept += p
			keptN++
		}
	}
	var avg, value, weight float64
	switch {
	case keptN == 0:
		value, weight = 1, 2
	default:
		avg = float64(kept) / float64(keptN)
		value, weight = clamp((avg-balloonsBest)/balloonsSpread, -1, 1), 3
	}
	res := PlayResult{
		Signals: []Signal{{Key: "game:" + GameBalloons, Axis: "risk", Value: value, Weight: weight, Source: SourceGame, Note: g.Title}},
		Stats:   []Stat{{"Average pumps before collecting", fmt.Sprintf("%.1f", avg)}, {"Popped", fmt.Sprintf("%d of %d", popped, len(in.Pumps))}},
	}
	switch {
	case value >= 0.35:
		res.Noticed = []string{"You kept pumping while it was still a gamble. I will let routine things through and save my questions for what costs a lot to undo."}
	case value <= -0.35:
		res.Noticed = []string{"You took the coins early and kept them. I will play it safe and ask before anything hard to undo."}
	default:
		res.Noticed = []string{"You pumped about as far as the odds allow: not timid, not reckless. I will keep routine things moving and ask about the costly ones."}
	}
	return res, nil
}

// noticeAt is how far a game must lean on an axis before the Observer says it noticed.
const noticeAt = 0.3

// shortTitle keeps a long reply or option readable inside a sentence.
func shortTitle(s string) string {
	if r := []rune(s); len(r) > 36 {
		return strings.TrimSpace(string(r[:35])) + "\u2026"
	}
	return s
}

// maxNoticed is the most the Observer says after one game: a few guesses, not a verdict.
const maxNoticed = 3

// Guess is one thing the Observer thinks it noticed, which the person can answer: that's me, or not really.
type Guess struct {
	Axis string `json:"axis"`
	High bool   `json:"high"`
	Text string `json:"text"`
}

type pick struct {
	value float64
	title string
}

// evidence collects, per axis, the picks that moved it, so a line can name them.
type evidence map[string][]pick

func (e evidence) add(axis string, value float64, title string) {
	e[axis] = append(e[axis], pick{value, title})
}

// noticed says what the picks suggest, as guesses that name the picks. A line needs two picks that agree and a lean
// of at least noticeAt; one tap is not enough to say anything about a person.
func (e evidence) noticed() []Guess {
	type line struct {
		strength float64
		guess    Guess
	}
	var lines []line
	for _, ax := range Axes {
		ps := e[ax.ID]
		var sum float64
		for _, p := range ps {
			sum += p.value
		}
		if len(ps) < 2 {
			continue
		}
		avg := sum / float64(len(ps))
		if math.Abs(avg) < noticeAt {
			continue
		}
		var agree []pick
		for _, p := range ps {
			if (p.value < 0) == (avg < 0) && p.value != 0 {
				agree = append(agree, p)
			}
		}
		if len(agree) < 2 {
			continue
		}
		slices.SortFunc(agree, func(a, b pick) int { return int(math.Copysign(1, math.Abs(b.value)-math.Abs(a.value))) })
		sentence := Sentence(ax.ID, avg > 0)
		sentence = strings.ToLower(sentence[:1]) + sentence[1:]
		lines = append(lines, line{math.Abs(avg), Guess{Axis: ax.ID, High: avg > 0, Text: fmt.Sprintf("You chose \u201c%s\u201d and \u201c%s\u201d. I would guess %s", shortTitle(agree[0].title), shortTitle(agree[1].title), sentence)}})
	}
	slices.SortStableFunc(lines, func(a, b line) int { return int(math.Copysign(1, b.strength-a.strength)) })
	var out []Guess
	for _, l := range lines[:min(len(lines), maxNoticed)] {
		out = append(out, l.guess)
	}
	return out
}
