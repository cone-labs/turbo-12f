package observer

import "github.com/huyle-gradion/turbo-12f/internal/approvals"

func (l *Loop) Waiting(act Actor, req string) ([]Item, error) {
	pending, err := approvals.Pending(l.Home)
	if err != nil {
		return nil, err
	}
	return l.detect(act, req, pending, Kinds)
}

func (l *Loop) Rehearse(it Item) (Choice, error) { return l.decide(it) }
