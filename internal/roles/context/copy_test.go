package rolecontext

import (
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/spec"
)

func TestTheDraftKeepsThePersonsExactQuotedWords(t *testing.T) {
	said := []string{`On my 27" screen, when the last task is checked I get a message "+10 coins — all tasks done today!" for 4 seconds; the field says “Add a task for today”.`}
	c := spec.Change{
		MustHaves: spec.MustHaves{CoreJourney: spec.MustHave{Text: `Finishing the day shows +10 coins - all tasks done today! for 4 seconds.`}},
		Capabilities: []spec.Capability{{Requirements: []spec.Requirement{{
			Text: `The app SHALL show "+10 coins - all tasks done today!" and keep "All done".`,
			Scenarios: []spec.Scenario{{
				When: []string{`the user types in the field with placeholder "Add a task for today"`},
				Then: []string{`the message "+10 coins – all tasks  done today!" appears`},
			}},
		}}}},
	}
	mh := c.MustHaves
	restoreQuotedCopy(&c, &mh, said)
	r := c.Capabilities[0].Requirements[0]
	for got, want := range map[string]string{
		r.Text:                       `The app SHALL show "+10 coins — all tasks done today!" and keep "All done".`,
		r.Scenarios[0].Then[0]:       `the message "+10 coins — all tasks done today!" appears`,
		r.Scenarios[0].When[0]:       `the user types in the field with placeholder "Add a task for today"`,
		c.MustHaves.CoreJourney.Text: `Finishing the day shows +10 coins — all tasks done today! for 4 seconds.`,
		mh.CoreJourney.Text:          `Finishing the day shows +10 coins — all tasks done today! for 4 seconds.`,
	} {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
