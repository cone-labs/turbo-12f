package observer

import "github.com/huyle-gradion/turbo-12f/internal/approvals"

// Waiting lists what the factory waits on in one conversation for this person, in the order the loop would take it
// up, without acting on any of it.
func (l *Loop) Waiting(act Actor, req string) ([]Item, error) {
	pending, err := approvals.Pending(l.Home)
	if err != nil {
		return nil, err
	}
	return l.detect(act, req, pending, Kinds)
}

// Rehearse decides one item the way the loop would, with whatever profile the item carries, and acts on nothing and
// writes nothing to the Observer's log. It shows what the Observer would do for a person before it does it.
func (l *Loop) Rehearse(it Item) (Choice, error) { return l.decide(it) }
