package ui

import (
	"context"
	"testing"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/db"
	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

func TestTheActivityOfARunningAskCarriesTheStepsItHasTakenSoFar(t *testing.T) {
	srv, id := ownersServer(t)
	steps := map[string]any{"steps": []rolecontext.TraceStep{
		{Kind: rolecontext.TraceThought, Seconds: 3, Text: "A cake needs a limit."},
		{Kind: rolecontext.TraceTool, Title: "Search", Command: "rg cake", Running: true},
	}}
	if _, err := srv.Home.DB.PutDoc(context.Background(), rolecontext.LiveTraceKind, id, steps, db.Any); err != nil {
		t.Fatal(err)
	}
	srv.jobs.byID = map[string]*job{id: {running: true, kind: "ask", startedAt: time.Now().Unix(), live: newLiveBuffer(80)}}

	act := srv.liveActivityOf(id)
	if act == nil || act.Action != "ask" || len(act.Steps) != 2 || !act.Steps[1].Running || act.Steps[1].Command != "rg cake" {
		t.Fatalf("activity %+v, want the ask with both steps and the command still running", act)
	}

	srv.jobs.byID[id].kind = "build"
	if act := srv.liveActivityOf(id); act == nil || len(act.Steps) != 0 {
		t.Errorf("a build is not an ask and shows no steps: %+v", act)
	}
}
