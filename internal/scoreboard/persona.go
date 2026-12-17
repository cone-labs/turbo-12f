package scoreboard

import (
	"errors"
	"fmt"
	"strings"
)

const HandBackText = "you decide"

type Option struct {
	Label       string `json:"label"`
	Value       string `json:"value"`
	Recommended bool   `json:"recommended"`
}

func (o Option) Text() string {
	if o.Value != "" {
		return o.Value
	}
	return o.Label
}

type Question struct {
	MustHave    string   `json:"must_have"`
	Text        string   `json:"text"`
	Recommended string   `json:"recommended"`
	Options     []Option `json:"options"`
}

var ErrNoOption = errors.New("question offers no such option")

func (a Answer) Resolve(q Question) (string, error) {
	switch a.Kind {
	case OwnWords:
		return a.Text, nil
	case HandBack:
		return HandBackText, nil
	case PickNth:
		if a.N > len(q.Options) {
			return "", fmt.Errorf("%w: %q has %d option(s), the persona picks number %d", ErrNoOption, q.Text, len(q.Options), a.N)
		}
		return q.Options[a.N-1].Text(), nil
	case PickRecommended:
		if r := strings.TrimSpace(q.Recommended); r != "" {
			return r, nil
		}
		for _, o := range q.Options {
			if o.Recommended {
				return o.Text(), nil
			}
		}
		return "", fmt.Errorf("%w: %q recommends nothing", ErrNoOption, q.Text)
	}
	return "", fmt.Errorf("unknown answer kind %q", a.Kind)
}

func BatchAnswer(qs []Question, answers []string) string {
	var b strings.Builder
	for i, q := range qs {
		if i > 0 {
			b.WriteString("\n\n")
		}
		fmt.Fprintf(&b, "%d. %s\nAnswer: %s", i+1, q.Text, answers[i])
	}
	return b.String()
}
