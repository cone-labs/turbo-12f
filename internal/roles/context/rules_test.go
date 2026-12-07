package rolecontext

import (
	"context"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/db"
	"github.com/huyle-gradion/turbo-12f/internal/record/recordtest"
	"github.com/huyle-gradion/turbo-12f/internal/rules"
)

func TestTheTeamsActiveRulesReachTheContextCreator(t *testing.T) {
	home := recordtest.New(t)
	ctx := context.Background()
	for _, r := range []rules.Rule{
		{ID: "r1", Scope: rules.ScopeTeam, ScopeID: "bakers", Title: "Ask the reward copy up front", Description: "Quote every on-screen message exactly.", Enabled: true},
		{ID: "r2", Scope: rules.ScopeTeam, ScopeID: "bakers", Title: "Switched off lesson", Description: "Not used.", Enabled: false},
	} {
		if _, err := rules.Put(ctx, home.DB, r, db.Any); err != nil {
			t.Fatal(err)
		}
	}
	const req = "r-20261206-090000-rule"
	if _, err := home.Create(req, map[string]any{"title": "planner", "team": "bakers"}); err != nil {
		t.Fatal(err)
	}
	var prompt string
	if _, err := Start(home, req, "build a calm planner app", Options{DirectSession: true, Session: modeTurn(t, validTurnArgs(false), &prompt)}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(prompt, "Ask the reward copy up front: Quote every on-screen message exactly.") {
		t.Fatalf("the turn prompt lacks the team's active rule:\n%s", prompt)
	}
	if strings.Contains(prompt, "Switched off lesson") {
		t.Fatal("a disabled rule reached the prompt")
	}
}
