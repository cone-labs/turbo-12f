package cli

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/huyle-gradion/turbo-12f/internal/gitio"
	"github.com/huyle-gradion/turbo-12f/internal/orchestrator"
	"github.com/huyle-gradion/turbo-12f/internal/project"
	"github.com/huyle-gradion/turbo-12f/internal/projectenv"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/roles/devops"
	"github.com/huyle-gradion/turbo-12f/internal/runner"
	"github.com/huyle-gradion/turbo-12f/internal/sandbox"
)

const preflightStep = "preflight"
const preflightTimeout = 10 * time.Minute

type preflightInput struct {
	Home     record.Home
	Request  string
	Dir      string
	Commands project.Commands
	Sandbox  *runner.Sandbox
	Env      map[string]string
	Install  func() error
	Exec     func(runner.Spec) (runner.Observation, error)
	Append   func(record.Event) error
}

func runBaselinePreflight(in preflightInput) error {
	checks := []struct {
		name string
		argv []string
	}{
		{"build", in.Commands.Build},
		{"typecheck", in.Commands.Typecheck},
		{"lint", in.Commands.Lint},
	}
	hasAny := false
	for _, c := range checks {
		if len(c.argv) > 0 {
			hasAny = true
			break
		}
	}
	if !hasAny {
		return nil
	}
	execFn := in.Exec
	if execFn == nil {
		execFn = runner.Run
	}
	appendEv := in.Append
	if appendEv == nil {
		appendEv = func(ev record.Event) error {
			if in.Home.DB == nil {
				return nil
			}
			_, err := in.Home.Append(in.Request, ev)
			return err
		}
	}
	if in.Install != nil {
		if err := in.Install(); err != nil {
			reason := fmt.Sprintf("baseline install failed on staging: %v\nFix the staging branch baseline before running the factory.", err)
			_ = appendEv(record.Event{
				Step: preflightStep,
				Type: record.EvRequestBlocked,
				Detail: map[string]any{
					"check":  "install",
					"reason": reason,
				},
			})
			return fmt.Errorf("%w: preflight: %s", orchestrator.ErrBlocked, reason)
		}
	}
	for _, c := range checks {
		if len(c.argv) == 0 {
			continue
		}
		obs, err := execFn(runner.Spec{
			Argv:     c.argv,
			Dir:      in.Dir,
			Timeout:  preflightTimeout,
			Env:      in.Env,
			Sandbox:  in.Sandbox,
			Combined: true,
		})
		cmdText := strings.Join(c.argv, " ")
		if err != nil || obs.ExitCode != 0 || obs.TimedOut {
			out := strings.TrimSpace(obs.Stdout + "\n" + obs.Stderr)
			if len(out) > 1500 {
				out = out[len(out)-1500:]
				for len(out) > 0 && !utf8.RuneStart(out[0]) {
					out = out[1:]
				}
			}
			detail := fmt.Sprintf("baseline %s failed on staging (%s)", c.name, cmdText)
			if err != nil {
				detail += ": " + err.Error()
			} else if obs.TimedOut {
				detail += ": timed out"
			} else if out != "" {
				detail += ":\n" + out
			}
			reason := detail + "\nFix the staging branch baseline before running the factory."
			_ = appendEv(record.Event{
				Step: preflightStep,
				Type: record.EvRequestBlocked,
				Detail: map[string]any{
					"check":   c.name,
					"command": cmdText,
					"reason":  reason,
				},
			})
			return fmt.Errorf("%w: preflight: %s", orchestrator.ErrBlocked, reason)
		}
	}
	return appendEv(record.Event{
		Step: preflightStep,
		Type: record.EvStepDone,
		Detail: map[string]any{
			"by": "preflight",
		},
	})
}

func (s *runSession) runPreflight(req, repo string) error {
	if len(s.cmds.Build) == 0 && len(s.cmds.Typecheck) == 0 && len(s.cmds.Lint) == 0 {
		return nil
	}
	stagingCommit, err := gitio.Exec.RevParse(repo, s.p.Branches.Staging)
	if err != nil {
		return err
	}
	wt := filepath.Join(s.h.Dir, "worktrees", req+"@preflight")
	remove, err := gitio.Exec.DetachedCheckout(repo, wt, stagingCommit)
	if err != nil {
		return err
	}
	defer remove()
	if wt, err = filepath.EvalSymlinks(wt); err != nil {
		return err
	}
	tempID := "preflight-" + req
	cenv, err := sandbox.VerificationEnv(s.h.Dir, tempID)
	if err != nil {
		return err
	}
	defer func() { _ = sandbox.RemoveTempDir(s.h.Dir, tempID) }()
	cenv["CI"] = "true"
	if s.h.DB != nil {
		if err := projectenv.Open(s.h).Inject(cenv, s.p.Name, projectenv.Development); err != nil {
			return err
		}
	}
	return runBaselinePreflight(preflightInput{
		Home:     s.h,
		Request:  req,
		Dir:      wt,
		Commands: s.cmds,
		Env:      cenv,
		Install: func() error {
			if len(s.cmds.Install) == 0 {
				return nil
			}
			inst, err := devops.Install(s.h, devops.InstallSpec{Request: req, Lane: preflightStep, Dir: wt, Image: s.p.CageImage, Command: s.cmds.Install})
			if err != nil {
				return err
			}
			if inst.Verdict != record.Pass {
				if inst.Command.TimedOut {
					return fmt.Errorf("%s timed out after %.0fs", strings.Join(inst.Command.Argv, " "), inst.Command.DurationS)
				}
				return fmt.Errorf("%s exited %d", strings.Join(inst.Command.Argv, " "), inst.Command.ExitCode)
			}
			return nil
		},
		Sandbox: &runner.Sandbox{
			Worktree:   wt,
			VerifyHome: cenv["HOME"],
			TempDir:    cenv["TMPDIR"],
			Adapter:    s.adapter,
			Image:      s.image,
		},
	})
}
