package observer

import (
	"slices"
	"strings"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/orchestrator"
	"github.com/cone-labs/turbo-12f/internal/record"
	"github.com/cone-labs/turbo-12f/internal/rollup"
)

func parkedScan() *scan {
	return &scan{
		req: "r-1",
		tasks: []rollup.Task{
			{Lane: "t1", Title: "Menu", State: rollup.StateYourOK, Reason: "auth OK"},
			{Lane: "t2", Title: "Order form", State: rollup.StateYourOK, Reason: "the lane t2 crashed: boom", Crashed: true},
		},
		events: []record.Event{
			{Seq: 3, Lane: "t1", Type: orchestrator.EvParked},
			{Seq: 4, Lane: "t2", Type: orchestrator.EvParked},
		},
	}
}

func TestAPartParkedByACrashOffersOnlySendBackAndWait(t *testing.T) {
	items, err := detectParked(parkedScan())
	if err != nil {
		t.Fatal(err)
	}
	byLane := map[string]Item{}
	for _, it := range items {
		byLane[it.Lane] = it
	}
	if got := byLane["t1"].Actions(); !slices.Equal(got, []Action{ActApprove, ActSendBack}) {
		t.Errorf("a part waiting for an approval offers %v, want approve and send-back", got)
	}
	crashed := byLane["t2"]
	if got := crashed.Actions(); !slices.Equal(got, []Action{ActSendBack, ActWait}) {
		t.Errorf("a part parked by a crash offers %v, want send-back and wait", got)
	}
	if crashed.Facts["crashed"] != true {
		t.Errorf("the item does not say the part crashed: %v", crashed.Facts)
	}
}

func TestApprovingAPartParkedByACrashIsRefused(t *testing.T) {
	items, err := detectParked(parkedScan())
	if err != nil {
		t.Fatal(err)
	}
	var crashed Item
	for _, it := range items {
		if it.Lane == "t2" {
			crashed = it
		}
	}
	choice := Choice{Action: ActApprove, Options: []string{"approve", "send back"}, Reason: "looks fine", Evidence: []string{"events.json"}}
	if problem := Check(crashed, choice); !strings.Contains(problem, `"approve" is not one of send-back, wait`) {
		t.Fatalf("approve for a part parked by a crash was answered %q, want a refusal naming send-back and wait", problem)
	}
}
