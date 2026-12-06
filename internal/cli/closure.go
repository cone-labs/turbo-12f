package cli

import (
	"flag"
	"fmt"
	"io"

	"github.com/huyle-gradion/turbo-12f/internal/closure"
	"github.com/huyle-gradion/turbo-12f/internal/orchestrator"
	"github.com/huyle-gradion/turbo-12f/internal/record"
)

func init() {
	commands["closure"] = command{"[--home DIR] --request ID", cmdClosure}
}

func cmdClosure(e env, set *flag.FlagSet, args []string) error {
	home := set.String("home", "", "state home (default $T12_HOME or ~/t12/home)")
	req := conversationFlag(set, "conversation id")
	if err := parse(set, args, "conversation"); err != nil {
		return err
	}
	h, unlock, err := e.openActiveHome(*home)
	if err != nil {
		return err
	}
	defer unlock()
	if !h.RequestExists(*req) {
		return fmt.Errorf("no request %s", *req)
	}
	res, err := closure.Run(h, *req, closure.Options{})
	if err != nil {
		return err
	}
	printClosure(e.stdout, res)
	return nil
}

// closeRun runs the closure after a passed release; its failure is a warning, never a failed run.
func (s *runSession) closeRun(req string) {
	fmt.Fprintf(s.e.stdout, "\nclosure: reviewing the run\n")
	rm := s.prefs.Roles.Default
	res, err := closure.Run(s.h, req, closure.Options{Project: s.p.Name, Harness: rm.Harness, Model: rm.Model, Thinking: rm.Thinking})
	if err != nil {
		fmt.Fprintf(s.e.stderr, "warning: closure did not finish: %v\nrerun it with `t12 closure --home %s --request %s`\n", err, s.h.Dir, req)
		return
	}
	printClosure(s.e.stdout, res)
}

func printClosure(w io.Writer, res closure.Result) {
	r := res.Report
	fmt.Fprintf(w, "closure: %s\n", r.Summary)
	for _, f := range r.Failures {
		fmt.Fprintf(w, "- failed: %s (overcome: %s)\n", f.What, f.HowOvercome)
	}
	for _, rule := range res.RulesAdded {
		fmt.Fprintf(w, "- new project rule: %s\n", rule.Title)
	}
	if n := len(r.FactoryLessons); n > 0 {
		fmt.Fprintf(w, "- %d factory lesson(s) stored in the closure report\n", n)
	}
}

// releasesDone counts the release steps the orchestrator finished on req.
func releasesDone(h record.Home, req string) (int, error) {
	events, err := h.Events(req)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, e := range events {
		if e.Type == record.EvStepDone && e.Lane == orchestrator.ReleaseLane && e.Step == orchestrator.Release {
			n++
		}
	}
	return n, nil
}
