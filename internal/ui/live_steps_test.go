package ui

import (
	"context"
	"testing"
	"time"

	"github.com/cone-labs/turbo-12f/internal/db"
	"github.com/cone-labs/turbo-12f/internal/record"
	rolecontext "github.com/cone-labs/turbo-12f/internal/roles/context"
)

type runningJobCloud struct {
	stubCloudBackend
	key    string
	action *string
}

func (c runningJobCloud) JobStatus(_ record.Home, key string) (CloudJobStatus, bool) {
	if key != c.key {
		return CloudJobStatus{}, false
	}
	return CloudJobStatus{Key: key, Action: *c.action, Running: true, StartedAt: time.Now().Unix()}, true
}

func TestTheActivityOfARunningAskCarriesTheStepsItHasTakenSoFar(t *testing.T) {
	srv, id := ownersServer(t)
	steps := map[string]any{"steps": []rolecontext.TraceStep{
		{Kind: rolecontext.TraceThought, Seconds: 3, Text: "A cake needs a limit."},
		{Kind: rolecontext.TraceTool, Title: "Search", Command: "rg cake", Running: true},
	}}
	if _, err := srv.Home.DB.PutDoc(context.Background(), rolecontext.LiveTraceKind, id, steps, db.Any); err != nil {
		t.Fatal(err)
	}
	action := "ask"
	srv.Cloud = runningJobCloud{key: id, action: &action}

	act := srv.liveActivityOf(id)
	if act == nil || act.Action != "ask" || len(act.Steps) != 2 || !act.Steps[1].Running || act.Steps[1].Command != "rg cake" {
		t.Fatalf("activity %+v, want the ask with both steps and the command still running", act)
	}

	action = "build"
	if act := srv.liveActivityOf(id); act == nil || len(act.Steps) != 0 {
		t.Errorf("a build is not an ask and shows no steps: %+v", act)
	}
}
