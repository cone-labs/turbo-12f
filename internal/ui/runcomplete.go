package ui

import (
	"errors"

	"github.com/huyle-gradion/turbo-12f/internal/rollup"
)

// A run is complete when it has parts, every part is ready to try on the test site (or already live) and the
// factory is no longer building. Trying the build and signing it off make sense only then.
func allPartsReady[T any](parts []T, state func(T) string) bool {
	if len(parts) == 0 {
		return false
	}
	for _, p := range parts {
		if st := state(p); st != rollup.StateOnTest && st != rollup.StateLive {
			return false
		}
	}
	return true
}

func taskState(t rollup.Task) string { return t.State }

func laneState(l rollup.Lane) string { return l.State }

func (s *Server) lanesComplete(id string, lanes []rollup.Lane) bool {
	return allPartsReady(lanes, laneState) && !s.buildBusy(id)
}

func (s *Server) tasksComplete(id string, tasks []rollup.Task) bool {
	return allPartsReady(tasks, taskState) && !s.buildBusy(id)
}

func (s *Server) requireRunComplete(id string) error {
	tasks, err := rollup.Tasks(s.Home, id)
	if err != nil {
		return err
	}
	switch {
	case s.buildBusy(id):
		return conflictErr(errors.New("the factory is still building this conversation; sign-off opens when every part is built"))
	case !allPartsReady(tasks, taskState):
		return conflictErr(errors.New("not every part is built yet; sign-off opens when the factory has built them all"))
	}
	return nil
}
