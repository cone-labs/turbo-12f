package access

import (
	"math"
	"slices"
	"strings"
)

// Habits are what a person already does in the factory, counted without asking them anything. They become signals
// of low weight each, so a few habits only tilt the reading and many of them settle it.
type Habits struct {
	// Answers to questions that came with a recommended option, and how many took the recommendation.
	Recommended, Followed int
	// Commands the person allowed or denied themselves (not the Observer).
	Allowed, Denied int
	// Messages the person wrote to the factory.
	Messages []string
}

const (
	minHabits   = 4
	minMessages = 5
)

func shareValue(yes, total int) float64 { return clamp((float64(yes)/float64(total)-0.5)*1.6, -1, 1) }

func (h Habits) Signals() []Signal {
	var out []Signal
	if h.Recommended >= minHabits {
		v := shareValue(h.Followed, h.Recommended)
		note := "Mostly takes the recommended answer"
		if v < 0 {
			note = "Usually picks something other than the recommendation"
		}
		out = append(out, Signal{Key: "habit:recommendation", Axis: "autonomy", Value: v, Weight: math.Min(3, float64(h.Recommended)/3), Source: SourceHabit, Note: note})
	}
	if n := h.Allowed + h.Denied; n >= minHabits {
		v := shareValue(h.Allowed, n)
		note := "Lets most commands run"
		if v < 0 {
			note = "Turns down most commands"
		}
		out = append(out, Signal{Key: "habit:commands", Axis: "risk", Value: v, Weight: math.Min(3, float64(n)/3), Source: SourceHabit, Note: note})
	}
	if len(h.Messages) >= minMessages {
		words, casual := 0, 0.0
		for _, m := range h.Messages {
			words += len(strings.Fields(m))
			casual += casualness(m)
		}
		n := float64(len(h.Messages))
		avg := math.Max(1, float64(words)/n)
		brevity := clamp(math.Log(avg/14)/math.Log(3), -1, 1)
		bnote := "Writes short messages"
		if brevity > 0 {
			bnote = "Writes long, explained messages"
		}
		out = append(out, Signal{Key: "habit:messages:brevity", Axis: "brevity", Value: brevity, Weight: math.Min(2.5, n/4), Source: SourceHabit, Note: bnote})
		if v := casual / n; math.Abs(v) >= 0.15 {
			vnote := "Writes the way they talk"
			if v > 0 {
				vnote = "Writes politely and formally"
			}
			out = append(out, Signal{Key: "habit:messages:voice", Axis: "voice", Value: clamp(v*1.5, -1, 1), Weight: math.Min(2, n/5), Source: SourceHabit, Note: vnote})
		}
	}
	return out
}

// Has reports whether every signal is already on the profile as it is now, so a re-read of the habits can skip a write.
func (p UserProfile) Has(sigs []Signal) bool {
	for _, s := range sigs {
		s.Value, s.Weight = round2(clamp(s.Value, -1, 1)), round2(s.Weight)
		if !slices.ContainsFunc(p.Signals, func(x Signal) bool {
			return x.Key == s.Key && x.Value == s.Value && x.Weight == s.Weight && x.Note == s.Note
		}) {
			return false
		}
	}
	return true
}
