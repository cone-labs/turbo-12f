package orchestrator_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/orchestrator"
	"github.com/cone-labs/turbo-12f/internal/record"
)

func blockedOnceAtQA(t *testing.T) (orchestrator.Config, record.Home, *script, map[string]orchestrator.StepFunc) {
	t.Helper()
	cfg, home := setup(t)
	s := &script{fail: map[string][]record.Verdict{"t1/qa": {record.Blocked}}}
	steps := s.steps()
	if err := orchestrator.Run(context.Background(), cfg, steps); !errors.Is(err, orchestrator.ErrBlocked) {
		t.Fatalf("the first run ends %v, want blocked", err)
	}
	return cfg, home, s, steps
}

func TestANoteOnABlockedLaneReachesTheEngineerAsTheFixToMake(t *testing.T) {
	cfg, home, s, steps := blockedOnceAtQA(t)
	if err := orchestrator.AnswerLane(home, "r-1", "t1", "Pause the Three.js loop when the screenshot is taken.", ""); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.Run(context.Background(), cfg, steps); err != nil {
		t.Fatal(err)
	}
	if got := count(s.calls, "t1/engineer"); got != 2 {
		t.Fatalf("the Engineer ran %d times, want its first pass and one with the note: %v", got, s.calls)
	}
	if r := s.resumes[orchestrator.Engineer][1]; !strings.Contains(r, "Pause the Three.js loop") || !strings.Contains(r, "qa broke") {
		t.Fatalf("the Engineer resume must carry both the failing check's findings and the note: %q", r)
	}
}

func TestANoteOnAPausedLaneWithProblemIncludesFindingsAndNote(t *testing.T) {
	cfg, home := setup(t)
	cfg.FixAttempts = 0
	s := &script{fail: map[string][]record.Verdict{"t1/qa": {record.Fail}}}
	steps := s.steps()
	if err := orchestrator.Run(context.Background(), cfg, steps); !errors.Is(err, orchestrator.ErrBlocked) {
		t.Fatalf("first run = %v, want ErrBlocked", err)
	}
	if paused, err := orchestrator.Paused(home, "r-1"); err != nil || len(paused) != 1 {
		t.Fatalf("Paused() = %+v, %v, want 1 paused lane", paused, err)
	}
	if err := orchestrator.AnswerLane(home, "r-1", "t1", "Use deterministic timestamps in the fixture.", ""); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.Run(context.Background(), cfg, steps); err != nil {
		t.Fatal(err)
	}
	if got := count(s.calls, "t1/engineer"); got != 2 {
		t.Fatalf("the Engineer ran %d times, want 2: %v", got, s.calls)
	}
	r := s.resumes[orchestrator.Engineer][1]
	if !strings.Contains(r, "qa broke") || !strings.Contains(r, "Use deterministic timestamps in the fixture.") {
		t.Fatalf("the Engineer resume lost either findings or note: %q", r)
	}
}

func TestTryAgainWithoutANoteRerunsTheStoppedStepOnly(t *testing.T) {
	cfg, home, s, steps := blockedOnceAtQA(t)
	if err := orchestrator.AnswerLane(home, "r-1", "t1", orchestrator.TryAgainText, ""); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.Run(context.Background(), cfg, steps); err != nil {
		t.Fatal(err)
	}
	if got := count(s.calls, "t1/engineer"); got != 1 {
		t.Fatalf("the Engineer ran %d times for a plain Try again, want once: %v", got, s.calls)
	}
	if got := count(s.calls, "t1/qa"); got != 2 {
		t.Fatalf("QA ran %d times, want the blocked run and the retry: %v", got, s.calls)
	}
}

func TestAnAnswerToALaneQuestionIsNotTreatedAsAStopNote(t *testing.T) {
	cfg, home := setup(t)
	s := &script{}
	steps := s.steps()
	baseEngineer := steps[orchestrator.Engineer]
	asked := false
	steps[orchestrator.Engineer] = func(c orchestrator.Ctx) (orchestrator.Outcome, error) {
		if !asked {
			asked = true
			return orchestrator.Outcome{
				Verdict:  record.Blocked,
				Question: "Which port should the server listen on?",
				Asker:    "engineer",
				Findings: []record.Finding{{ID: "engineer-question", Severity: record.Blocking, Message: "question for a person: Which port should the server listen on?"}},
			}, nil
		}
		return baseEngineer(c)
	}
	if err := orchestrator.Run(context.Background(), cfg, steps); !errors.Is(err, orchestrator.ErrBlocked) {
		t.Fatalf("first run = %v, want ErrBlocked", err)
	}
	if err := orchestrator.AnswerLane(home, "r-1", "t1", "8080", ""); err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.Run(context.Background(), cfg, steps); err != nil {
		t.Fatal(err)
	}
	if len(s.resumes[orchestrator.Engineer]) != 1 {
		t.Fatalf("engineer resumes = %q, want 1 resume after question answer", s.resumes[orchestrator.Engineer])
	}
	r := s.resumes[orchestrator.Engineer][0]
	if !strings.Contains(r, "A person answered your question: 8080") {
		t.Fatalf("question answer was not framed as a question reply: %q", r)
	}
	if strings.Contains(r, "Why the lane stopped") {
		t.Fatalf("question answer was misframed as a stop note: %q", r)
	}
}
