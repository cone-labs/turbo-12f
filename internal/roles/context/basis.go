package rolecontext

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/cone-labs/turbo-12f/internal/spec"
)

const productChoiceWhy = "This one shapes the whole product: pick one, or say it in your own words."

var (
	agreementWords = `yes|yeah|yep|yup|sure|ok|okay|alright|fine|agreed|perfect|great|correct|please|thanks|thank you|` +
		`sounds (?:good|great|fine)|looks (?:good|great|fine)|that works|that'?s (?:fine|good|great|right)|go ahead|go for it|do it|i agree|` +
		`use (?:the |your |that )?(?:suggestion|suggested|recommendation|recommended|default)(?: one| answer| option)?|` +
		`take (?:the |your )?(?:suggestion|recommendation)|your (?:suggestion|recommendation)|` +
		`accept(?: all| the)?(?: your)? suggestions?|not sure[\s,:;.\-–—]*(?:pick|choose)?(?: the)? best default`
	bareAgreementRe = regexp.MustCompile(`(?i)^\W*(?:(?:` + agreementWords + `)\b\W*)+$`)
	helpRe          = regexp.MustCompile(`(?i)^\W*help me (?:choose|decide|pick)\b\W*$`)
	fillerRe        = regexp.MustCompile(`(?i)\b(?:please|just|ok|okay|yes|sure|thanks|thank you|and|then|now)\b`)
	nonWordRe       = regexp.MustCompile(`[^\p{L}\p{N}]+`)
)

func isDefaulting(text string) bool {
	text = strings.TrimSpace(text)
	if text == "" {
		return false
	}
	if bareAgreementRe.MatchString(text) {
		return true
	}
	if m := refusalRe.FindString(text); m != "" {
		rest := strings.Replace(text, m, "", 1)
		rest = nonWordRe.ReplaceAllString(fillerRe.ReplaceAllString(rest, ""), "")
		return rest == ""
	}
	return false
}

func isHelpRequest(text string) bool { return helpRe.MatchString(strings.TrimSpace(text)) }

func isProductDefining(key string) bool { return slices.Contains(spec.ProductDefiningKeys, key) }

func questionsFor(qs []Question, key string) []Question {
	var out []Question
	for _, q := range qs {
		if q.MustHave == key {
			out = append(out, q)
		}
	}
	return out
}

func optionIndex(q Question, text string) int {
	key := choiceKey(text)
	if key == "" || len(q.Options) == 0 {
		return -1
	}
	for i, o := range q.Options {
		if key == choiceKey(o.Value) || key == choiceKey(o.Label) || key == fmt.Sprintf("option %c", 'a'+i) || key == fmt.Sprintf("%c", 'a'+i) {
			return i
		}
	}
	return -1
}

func optionText(o QuestionOption) string {
	if v := strings.TrimSpace(o.Value); v != "" {
		return v
	}
	return strings.TrimSpace(o.Label)
}

func alternativesTo(q Question, picked []int) []spec.Alternative {
	var out []spec.Alternative
	for i, o := range q.Options {
		if slices.Contains(picked, i) {
			continue
		}
		out = append(out, spec.Alternative{Label: strings.TrimSpace(o.Label), Tradeoff: strings.TrimSpace(o.Tradeoff)})
	}
	return out
}

type verdict struct {
	Basis        spec.Basis
	Quote        string
	Alternatives []spec.Alternative
	Help         bool
}

func classify(text string, qs []Question) verdict {
	text = strings.TrimSpace(text)
	switch {
	case isHelpRequest(text):
		return verdict{Help: true}
	case isDefaulting(text):
		return verdict{Basis: spec.BasisDefaulted}
	}
	for _, q := range qs {
		if len(q.Options) == 0 {
			continue
		}
		parts := []string{text}
		if whole := optionIndex(q, text); whole < 0 {
			parts = splitAnswer(text)
		}
		var picked []int
		var quotes []string
		for _, p := range parts {
			i := optionIndex(q, p)
			if i < 0 {
				picked = nil
				break
			}
			if !slices.Contains(picked, i) {
				picked = append(picked, i)
				quotes = append(quotes, optionText(q.Options[i]))
			}
		}
		if len(picked) > 0 {
			return verdict{Basis: spec.BasisChose, Quote: strings.Join(quotes, "; "), Alternatives: alternativesTo(q, picked)}
		}
	}
	return verdict{Basis: spec.BasisSaid}
}

func splitAnswer(text string) []string {
	var out []string
	for _, p := range strings.Split(text, ";") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func combine(vs []verdict) verdict {
	var out verdict
	chose := 0
	var quotes []string
	for _, v := range vs {
		switch {
		case v.Help:
			return verdict{Help: true}
		case v.Basis == spec.BasisDefaulted:
			out.Basis = spec.BasisDefaulted
		case v.Basis == spec.BasisChose:
			chose++
			quotes = append(quotes, v.Quote)
			out.Alternatives = append(out.Alternatives, v.Alternatives...)
		}
	}
	switch {
	case out.Basis == spec.BasisDefaulted:
		return verdict{Basis: spec.BasisDefaulted}
	case chose == len(vs):
		out.Basis, out.Quote = spec.BasisChose, strings.Join(quotes, "; ")
	default:
		out = verdict{Basis: spec.BasisSaid}
	}
	return out
}

func answerVerdict(st *state, thisTurn, key string) (verdict, bool) {
	qs := questionsFor(st.Questions, key)
	if len(qs) == 0 || strings.TrimSpace(thisTurn) == "" {
		return verdict{}, false
	}
	given := parseAnswers(thisTurn, st.Questions, true)
	if len(given) == 0 {
		return classify(thisTurn, qs), true
	}
	var vs []verdict
	for _, a := range given {
		if a.MustHave != key {
			continue
		}
		for _, q := range qs {
			if (a.ID != "" && q.ID == a.ID) || sameQuestion(q.Text, a.Question) {
				vs = append(vs, classify(a.Answer, []Question{q}))
				break
			}
		}
	}
	if len(vs) == 0 {
		return verdict{}, false
	}
	return combine(vs), true
}

func basisOf(st *state, in turnCheckInput, key string, given, prev spec.MustHave) verdict {
	if v, ok := answerVerdict(st, in.ThisTurn, key); ok {
		return v
	}
	if prev.Basis != "" && prev.Quote == given.Quote {
		return verdict{Basis: prev.Basis, Alternatives: prev.Alternatives}
	}
	return classify(given.Quote, questionsFor(st.Questions, key))
}

func mustHaveWith(given spec.MustHave, v verdict) spec.MustHave {
	mh := spec.MustHave{Text: strings.TrimSpace(given.Text), Quote: strings.TrimSpace(given.Quote), Basis: v.Basis, Alternatives: v.Alternatives}
	if v.Basis == spec.BasisChose && v.Quote != "" {
		mh.Quote = v.Quote
	}
	return mh
}

func countsAsGiven(mode Mode, key string, v verdict) bool {
	if v.Help {
		return false
	}
	return !(mode == ModeDaily && isProductDefining(key) && v.Basis == spec.BasisDefaulted)
}

func checkProductDefiningOptions(key string, options []QuestionOption) error {
	if !isProductDefining(key) {
		return nil
	}
	label := strings.ToLower(spec.MustHaveLabels[key])
	if len(options) < 2 {
		return fmt.Errorf("%q shapes the whole product, so the person must weigh options: offer at least two distinct options (each with a `tradeoff` saying what they gain and what they give up, exactly one marked `recommended`), not a single suggestion", label)
	}
	for i, o := range options {
		a := choiceKey(o.Label)
		for _, p := range options[:i] {
			b := choiceKey(p.Label)
			if strings.Contains(a, b) || strings.Contains(b, a) {
				return fmt.Errorf("%q: options %q and %q are not distinct; give options that differ in what the person gets, not in wording", label, p.Label, o.Label)
			}
		}
	}
	recommended := 0
	for _, o := range options {
		if strings.TrimSpace(o.Tradeoff) == "" {
			return fmt.Errorf("%q: option %q has no `tradeoff`; say in one plain sentence what the person gains and what they give up by picking it", label, o.Label)
		}
		if o.Recommended {
			recommended++
		}
	}
	if recommended != 1 {
		return fmt.Errorf("%q: mark exactly one option `recommended` (you marked %d) and copy its answer into `recommended`", label, recommended)
	}
	return nil
}

func reaskWhy(v verdict) string {
	if v.Help {
		return ""
	}
	return productChoiceWhy
}

func askAgain(cat loadedCatalogue, st *state, key, why string) []Question {
	prev := questionsFor(st.Questions, key)
	if len(prev) == 0 {
		prev = []Question{cat.stockQuestion(key)}
	}
	out := make([]Question, len(prev))
	for i, q := range prev {
		q.ID = ""
		q.Options = slices.Clone(q.Options)
		if why != "" && i == 0 {
			q.Why = why
		}
		out[i] = q
	}
	return out
}

func helpQuestions(st *state, thisTurn string) []Question {
	if strings.TrimSpace(thisTurn) == "" {
		return nil
	}
	var out []Question
	if answers := parseAnswers(thisTurn, st.Questions, true); len(answers) > 0 {
		for _, a := range answers {
			if !isHelpRequest(a.Answer) {
				continue
			}
			for _, q := range st.Questions {
				if (a.ID != "" && q.ID == a.ID) || sameQuestion(q.Text, a.Question) {
					out = append(out, q)
					break
				}
			}
		}
		return out
	}
	if !isHelpRequest(thisTurn) {
		return nil
	}
	for _, q := range st.Questions {
		if isProductDefining(q.MustHave) && !st.MustHaves.Get(q.MustHave).Given() {
			out = append(out, q)
		}
	}
	return out
}
