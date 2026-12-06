package record

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// MaxChanges caps how many decisions one change message may change.
const MaxChanges = 20

// DecisionChange asks to change one decision of a conversation.
type DecisionChange struct {
	Decision string `json:"decision"`
	To       string `json:"to"`
}

// ChangeMessage checks changes against the conversation's decisions and
// returns the one message that asks for all of them, as a numbered list.
func ChangeMessage(ds []Decision, changes []DecisionChange) (string, error) {
	if len(changes) == 0 {
		return "", errors.New("say which decision to change")
	}
	if len(changes) > MaxChanges {
		return "", fmt.Errorf("change at most %d decisions at once", MaxChanges)
	}
	var b strings.Builder
	b.WriteString("Please change these:")
	for n, c := range changes {
		to := strings.TrimSpace(c.To)
		if to == "" {
			return "", fmt.Errorf("say what decision %s should be instead", c.Decision)
		}
		i := slices.IndexFunc(ds, func(d Decision) bool { return d.ID == c.Decision })
		if i < 0 {
			return "", fmt.Errorf("this conversation has no decision %s", c.Decision)
		}
		if !ds[i].Changeable {
			return "", fmt.Errorf("decision %s cannot be changed", c.Decision)
		}
		fmt.Fprintf(&b, "\n%d. %s You chose: %s. I want instead: %s", n+1,
			strings.TrimSpace(ds[i].Question), strings.TrimSpace(ds[i].Choice), to)
	}
	return b.String(), nil
}
