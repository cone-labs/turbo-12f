package main

import (
	"testing"

	"github.com/cone-labs/turbo-12f/internal/cloud/cloudstate"
)

func TestEveryDispatchableActionHasExactlyOneHandler(t *testing.T) {
	for _, a := range cloudstate.AllActions {
		if actionHandlers[a] == nil {
			t.Errorf("no worker handler for %q", a)
		}
	}
	if len(actionHandlers) != len(cloudstate.AllActions) {
		t.Errorf("the worker has %d handlers for %d dispatchable actions", len(actionHandlers), len(cloudstate.AllActions))
	}
}
