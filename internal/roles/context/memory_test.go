package rolecontext

import (
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/access"
	"github.com/cone-labs/turbo-12f/internal/omprpc"
	"github.com/cone-labs/turbo-12f/internal/project"
	"github.com/cone-labs/turbo-12f/internal/record/recordtest"
	"github.com/cone-labs/turbo-12f/internal/spec"
)

func TestContextTurnRequiresDistinctChoicesAndAnAlignedRecommendation(t *testing.T) {
	const recommendation = "Send pickup reminders by email"
	for _, tc := range []struct {
		name, first, label, value, outcome, recommended, want string
	}{
		{name: "distinct", first: recommendation, label: "Text message", value: "Send a text the day before", outcome: "remind-by-sms", recommended: recommendation},
		{name: "opposite replacements", first: "Replace SMS with email", label: "Switch to SMS", value: "Replace email with SMS", outcome: "remind-by-sms", recommended: "Replace SMS with email"},
		{name: "duplicate label", first: recommendation, label: " Email reminder! ", value: "Send a text the day before", outcome: "remind-by-sms", recommended: recommendation, want: "too similar"},
		{name: "same outcome rephrased", first: recommendation, label: "Notify by email", value: "Email shoppers a pickup reminder", outcome: "remind-by-email", recommended: recommendation, want: "same outcome"},
		{name: "different recommendation", first: recommendation, label: "Text message", value: "Send a text the day before", outcome: "remind-by-sms", recommended: "No reminders", want: "copy its answer value"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := validTurnArgs(false)
			args["questions"] = []any{map[string]any{
				"must_have": OpenPoint, "text": "How should shoppers get pickup reminders?", "kind": "single_choice", "recommended": tc.recommended,
				"options": []any{
					map[string]any{"label": "Email reminder", "value": tc.first, "outcome": "remind-by-email", "recommended": true},
					map[string]any{"label": tc.label, "value": tc.value, "outcome": tc.outcome},
					map[string]any{"label": "No reminders", "value": "Show the pickup time only on the receipt", "outcome": "receipt-only"},
				},
			}}
			st := &state{Turns: 1, Messages: []message{{From: "person", Turn: 1, Text: "Add pickup reminders"}}}
			result, err := check(loadedCatalogue{}, turnCheckInput{State: st, Words: "Add pickup reminders", Request: "Add pickup reminders"}, args)
			if tc.want != "" {
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("wanted rejection %q, got %v", tc.want, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			question := result.Questions[0]
			if len(question.Options) != 3 || !question.Options[0].Recommended || question.Recommended != tc.recommended {
				t.Fatalf("unexpected accepted question: %+v", question)
			}
			if question.Options[0].Value != tc.first || question.Options[1].Value != tc.value {
				t.Fatalf("answers changed while checking outcomes: %+v", question.Options)
			}
		})
	}
}

func TestNewProjectConversationReusesConfirmedChoicesAndOnlyTheActorsPreferences(t *testing.T) {
	home := recordtest.New(t)
	repo := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com", "GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	catalogue, err := project.Embedded("web-blog")
	if err != nil {
		t.Fatal(err)
	}
	if err := project.Write(repo, catalogue.NewProject("shop"), project.DefaultPreferences()); err != nil {
		t.Fatal(err)
	}
	inherited := spec.MustHave{Text: "Pickup shoppers and bakery staff", Quote: "Shoppers and staff"}
	if _, err := spec.Write(repo, spec.Change{
		ID: "pickup-policy", Title: "Pickup policy", Why: "Set pickup hours.",
		MustHaves: spec.MustHaves{Users: inherited},
		Decisions: []spec.Decision{{ID: "holiday-hours", Question: "When can customers pick up a holiday order?", Choice: "Pickup opens at noon on holidays", Reason: "Staff prepare orders in the morning", Source: spec.Accepted}},
	}); err != nil {
		t.Fatal(err)
	}
	git("init", "-q", "-b", "staging")
	git("add", "-A")
	git("commit", "-qm", "confirmed project baseline")

	const alice, bob = "alice@example.com", "bob@example.com"
	const preference, otherPreference = "Offer email reminders before text reminders", "Only contact via paper mail"
	profiles := access.Open(home.DB)
	if _, err := profiles.ConfirmLearned(alice, "email-reminders", preference); err != nil {
		t.Fatal(err)
	}
	if _, err := profiles.ConfirmLearned(bob, "paper-mail", otherPreference); err != nil {
		t.Fatal(err)
	}
	const request = "r-20261201-090000-aaaa"
	result, err := Start(home, request, "Add a pickup reminder", Options{
		Person: alice, ProjectDir: repo, DirectSession: true,
		Session: func(model omprpc.Spec) omprpc.Outcome {
			for _, want := range []string{inherited.Text, "Pickup opens at noon on holidays", preference} {
				if !strings.Contains(model.Prompt, want) {
					t.Errorf("missing %q in the turn prompt", want)
				}
			}
			if strings.Contains(model.Prompt, otherPreference) {
				t.Error("another person's preference leaked into the turn")
			}
			ok, reason, _ := model.OnCall(ToolName, validTurnArgs(false))
			if !ok {
				t.Fatalf("fixture turn rejected: %s", reason)
			}
			return omprpc.Outcome{Status: omprpc.StatusAccepted}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, question := range result.Questions {
		if question.MustHave == "users" {
			t.Fatal("asked again about inherited project users")
		}
	}
	view, err := View(home, request)
	if err != nil || !reflect.DeepEqual(view.InheritedMustHaves.Users, inherited) || !reflect.DeepEqual(view.MustHaves.Users, inherited) {
		t.Fatalf("unexpected carried-over users: inherited=%+v current=%+v err=%v", view.InheritedMustHaves.Users, view.MustHaves.Users, err)
	}
	for _, message := range view.Messages {
		if strings.Contains(message.Text, preference) {
			t.Fatal("private profile text appeared in conversation history")
		}
	}
}
