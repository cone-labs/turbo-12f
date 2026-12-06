package rolecontext

import (
	"slices"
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

// A business-mode spec made the placeholder "Add a task for today" the field's label and dropped it from every
// requirement; the client's acceptance check typed into a field by that placeholder and found none.
func TestTheDraftMustCarryEveryQuoteThePersonGaveAScreenRole(t *testing.T) {
	said := []string{`Today page: an add field with placeholder "Add a task for today" and a button "Add task"; the header has a button labelled "Menu". I like apps "like Notion".`}
	draft := func(lines ...string) spec.Change {
		return spec.Change{Capabilities: []spec.Capability{{Requirements: []spec.Requirement{{Text: lines[0], Scenarios: []spec.Scenario{{Then: lines[1:]}}}}}}}
	}
	for _, c := range []struct {
		name  string
		draft spec.Change
		want  []string
	}{
		{"all carried", draft(`Today SHALL show a field with the placeholder "Add a task for today" and a button "Add task".`, `a button "Menu" opens the links`), nil},
		{"placeholder turned into a label", draft(`Today SHALL show a field labelled "Add a task for today" and a button "Add task".`, `the "Menu" button opens the links`), []string{`placeholder "Add a task for today"`}},
		{"dropped", draft(`Today SHALL list tasks and an add field.`, `a button "Menu" opens the links`), []string{`placeholder "Add a task for today"`, `button "Add task"`}},
	} {
		if got := missingRoledCopy(c.draft, said); !slices.Equal(got, c.want) {
			t.Errorf("%s: missing = %q, want %q", c.name, got, c.want)
		}
	}
}
