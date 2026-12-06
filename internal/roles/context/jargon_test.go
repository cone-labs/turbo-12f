package rolecontext

import (
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/omprpc"
	"github.com/huyle-gradion/turbo-12f/internal/record/recordtest"
)

// A real business-mode turn told the person their coins were "saved locally in your browser (`localStorage`)".
func TestOnlyTechnicalModeMayShowDeveloperWordsToThePerson(t *testing.T) {
	jargon := validTurnArgs(false)
	jargon["message"] = "Your to-dos and coins are saved in your browser (`localStorage`)."
	plain := validTurnArgs(false)
	plain["message"] = "Your to-dos and coins are saved in this browser on this device."
	for _, c := range []struct {
		name     string
		mode     Mode
		args     map[string]any
		refusal  string
		accepted bool
	}{
		{"daily jargon", ModeDaily, jargon, `technical word "localStorage"`, false},
		{"daily plain", ModeDaily, plain, "", true},
		{"technical jargon", ModeTechnical, jargon, "", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			home := recordtest.New(t)
			var refusal string
			accepted := false
			session := func(model omprpc.Spec) omprpc.Outcome {
				ok, reason, _ := model.OnCall(ToolName, c.args)
				accepted, refusal = ok, reason
				return omprpc.Outcome{Status: omprpc.StatusAccepted}
			}
			_, _ = Start(home, "r-20261206-090000-jarg", "build a calm planner app", Options{Mode: c.mode, DirectSession: true, Session: session})
			if c.accepted && !accepted && !strings.Contains(refusal, "topic") && !strings.Contains(refusal, "decided") {
				t.Fatalf("refused: %s", refusal)
			}
			if !c.accepted && (accepted || !strings.Contains(refusal, c.refusal)) {
				t.Fatalf("accepted=%v refusal=%q; want refusal naming %s", accepted, refusal, c.refusal)
			}
		})
	}
}
