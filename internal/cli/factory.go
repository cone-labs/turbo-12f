package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/cone-labs/turbo-12f/internal/access"
	"github.com/cone-labs/turbo-12f/internal/e2e"
	"github.com/cone-labs/turbo-12f/internal/gitio"
	"github.com/cone-labs/turbo-12f/internal/orchestrator"
	"github.com/cone-labs/turbo-12f/internal/project"
	"github.com/cone-labs/turbo-12f/internal/projectenv"
	"github.com/cone-labs/turbo-12f/internal/readonlysession"
	"github.com/cone-labs/turbo-12f/internal/record"
	"github.com/cone-labs/turbo-12f/internal/roles/analyzer"
	"github.com/cone-labs/turbo-12f/internal/roles/devops"
	"github.com/cone-labs/turbo-12f/internal/roles/qc"
	"github.com/cone-labs/turbo-12f/internal/roles/release"
	"github.com/cone-labs/turbo-12f/internal/roles/strategist"
	"github.com/cone-labs/turbo-12f/internal/rollup"
	"github.com/cone-labs/turbo-12f/internal/runner"
	"github.com/cone-labs/turbo-12f/internal/sandbox"
	"github.com/cone-labs/turbo-12f/internal/spec"
	"github.com/cone-labs/turbo-12f/internal/store"
)

func init() {
	commands["ask"] = command{"[--home DIR] ((--project-dir DIR | --repo OWNER/REPO|URL) [--issue OWNER/REPO#N|URL]... [--image PATH]... [--json] [TEXT] | --conversation ID [--answer TEXT] [--add-issue REF]... [--remove-issue REF]... [--set-issues REF]... [--image PATH]... [--json])", cmdAsk}
	commands["confirm"] = command{"[--home DIR] --conversation ID --acceptor NAME [--project-dir DIR] [--name SLUG] [--github OWNER/NAME]", cmdConfirm}
	commands["run"] = command{"[--home DIR] --conversation ID [--skip-review]", cmdRun}
}

type runSession struct {
	e                env
	h                record.Home
	b                binding
	p                project.Project
	prefs            project.Preferences
	au               project.Autonomy
	cmds             project.Commands
	change           spec.Change
	rules            strategist.Rules
	adapter          string
	image            string
	features         map[string]string
	screenIDs        []string
	checkSlots       int
	shouldSkipReview bool
	ctx              context.Context

	outMu          sync.Mutex
	mu             sync.Mutex
	lanes          map[string]*sandbox.Lane
	installed      map[string]bool
	checked        map[string]sessionChecks
	gateSlots      chan struct{}
	plans          map[string]*analyzer.Plan
	deploys        *devops.Batch
	shouldRunAgain bool
}

func (s *runSession) stopCages() {
	s.mu.Lock()
	lanes := maps.Clone(s.lanes)
	s.mu.Unlock()
	for _, l := range lanes {
		if err := l.Stop(); err != nil {
			fmt.Fprintf(s.e.stderr, "warning: lane cage %s was not removed: %v\n", l.Name, err)
		}
	}
}

func (s *runSession) say(c orchestrator.Ctx, format string, args ...any) {
	s.outMu.Lock()
	defer s.outMu.Unlock()
	fmt.Fprintf(s.e.stdout, "[%s] "+format, append([]any{c.Lane}, args...)...)
}

func (s *runSession) asked(c orchestrator.Ctx, asker, question string) {
	s.outMu.Lock()
	defer s.outMu.Unlock()
	fmt.Fprintf(s.e.stdout, "\nthe %s asks: %s\nanswer with `t12 run --home %s --request %s --answer \"...\"`\n", strings.ToUpper(asker[:1])+asker[1:], question, s.h.Dir, c.Request)
}

func (s *runSession) laneCage(c orchestrator.Ctx) (string, *sandbox.Lane, error) {
	wt, err := filepath.EvalSymlinks(c.Worktree)
	if err != nil {
		return "", nil, err
	}
	s.mu.Lock()
	l := s.lanes[wt]
	s.mu.Unlock()
	if l != nil {
		return wt, l, nil
	}
	cenv, err := sandbox.VerificationEnv(s.h.Dir, "lane-"+c.Request+"-"+c.Lane)
	if err != nil {
		return "", nil, err
	}
	if err := projectenv.Open(s.h).Inject(cenv, s.p.Name, projectenv.Development); err != nil {
		return "", nil, err
	}
	common, err := gitio.Run(wt, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "", nil, err
	}
	laneImage := s.p.CageImage
	if laneImage == "" {
		laneImage = sandbox.DefaultDockerImage
	}
	l, err = sandbox.StartLane(sandbox.LaneSpec{Label: c.Request, Image: laneImage, Worktree: wt, VerifyHome: cenv["HOME"], TempDir: cenv["TMPDIR"],
		Env: runner.ContainerEnv(cenv), ReadOnly: []string{common}})
	if err != nil {
		return "", nil, err
	}
	s.mu.Lock()
	s.lanes[wt] = l
	s.mu.Unlock()
	s.say(c, "lane cage: %s\n", l)
	return wt, l, nil
}

func (s *runSession) setPlan(lane string, plan *analyzer.Plan) {
	s.mu.Lock()
	s.plans[lane] = plan
	s.mu.Unlock()
}

func (s *runSession) planOf(c orchestrator.Ctx) (*analyzer.Plan, error) {
	s.mu.Lock()
	p := s.plans[c.Lane]
	s.mu.Unlock()
	if p != nil {
		return p, nil
	}
	p, err := rollup.Plan(s.h, c.Request, c.Lane)
	s.mu.Lock()
	s.plans[c.Lane] = p
	s.mu.Unlock()
	return p, err
}

func (s *runSession) cfgAt(rev string) (project.Config, []byte, error) {
	pj, err := project.ConfigAt(s.b.repo, rev)
	if err != nil {
		return project.Config{}, nil, err
	}
	prefs, err := gitio.Exec.FileAt(s.b.repo, rev, project.PreferencesPath)
	if err != nil {
		return project.Config{}, nil, err
	}
	cfg, problems := project.Parse(pj, prefs)
	if len(problems) > 0 {
		return cfg, nil, fmt.Errorf("project config at %s: %s", rev, strings.Join(problems, "; "))
	}
	return cfg, prefs, nil
}

func (s *runSession) qcInput(c orchestrator.Ctx) qc.Input {
	return qc.Input{
		Home: s.h, Request: c.Request, Lane: c.Lane, Worktree: c.Worktree, Base: c.Base,
		Commands:  qc.Commands{Build: s.cmds.Build, Typecheck: s.cmds.Typecheck, Lint: s.cmds.Lint, Unit: s.cmds.Unit, Mutate: s.cmds.Mutate, E2E: s.cmds.E2E},
		TestGlobs: s.p.Globs.Test, SourceGlobs: s.p.Globs.Source, Adapter: s.adapter, Image: s.image, Features: s.features, Screens: e2e.Screens(s.change),
		UnitLimit: s.prefs.UnitTimeout(), DisableUnitLimit: s.prefs.QC.UnitTimeoutS == 0,
	}
}

func (s *runSession) roAgent(role string, cage *sandbox.Lane) readonlysession.Options {
	rm := s.prefs.Roles.For(role)
	return readonlysession.Options{
		Harness:  rm.Harness,
		Model:    rm.Model,
		Thinking: rm.Thinking,
		Cage:     cage,
	}
}

func (s *runSession) liveCapacity() (orchestrator.Capacity, error) {
	live, _, err := s.cfgAt("refs/heads/" + s.p.Branches.Staging)
	if err != nil {
		return orchestrator.Capacity{}, err
	}
	c := orchestrator.Capacity{AgentSlots: live.Preferences.Capacity.AgentSlots, CheckSlots: live.Preferences.Capacity.CheckSlots}
	if c.CheckSlots == 0 {
		c.CheckSlots = s.checkSlots
	}
	return c, nil
}

func (s *runSession) clearStaleFixLanes(req string) func(map[string]string) (map[string]string, error) {
	return func(fixes map[string]string) (map[string]string, error) {
		c := orchestrator.Ctx{Home: s.h, Request: req, Repo: s.b.repo, Staging: s.p.Branches.Staging, Lane: orchestrator.ReleaseLane, Task: strategist.Task{ID: orchestrator.ReleaseLane}}
		checks, err := s.releaseChecks(c)
		if err != nil {
			return nil, err
		}
		reports, err := s.h.Reports(req)
		if err != nil {
			return nil, err
		}
		cleared, err := release.ClearedFixes(s.h, reports, checks, fixes)
		if err != nil {
			return nil, err
		}
		for lane, reason := range cleared {
			if _, err := s.h.WriteDecision(record.Decision{Request: req, Lane: lane, Kind: "release-fix-cleared",
				Question: "Does the finding behind " + lane + " still show?", Options: []string{"still shows: keep the fix lane", "no longer shows: close the fix lane"},
				Choice: "no longer shows: close the fix lane", Reason: reason, By: "factory:release"}); err != nil {
				return nil, err
			}
			s.say(orchestrator.Ctx{Lane: lane}, "release fix: %s\n", reason)
		}
		return cleared, nil
	}
}

func (s *runSession) releaseStale(req string) func() (bool, error) {
	return func() (bool, error) {
		tree, err := gitio.Exec.RevParse(s.b.repo, s.p.Branches.Staging+"^{tree}")
		if err != nil {
			return false, err
		}
		checks, stored, err := release.LedgerOf(s.h, s.p.Name).LoadChecks(tree)
		if err != nil || !stored {
			return !stored, err
		}
		events, err := s.h.Events(req)
		if err != nil {
			return false, err
		}
		var released float64
		for _, e := range events {
			if e.Type == record.EvStepDone && e.Lane == orchestrator.ReleaseLane && e.Step == orchestrator.Release {
				released = e.TS
			}
		}
		return checks.At > released, nil
	}
}

func cmdRun(e env, set *flag.FlagSet, args []string) (err error) {
	home := set.String("home", "", "state home (default $T12_HOME or ~/t12/home)")
	req := conversationFlag(set, "conversation id")
	skipReview := set.Bool("skip-review", false, "Code review writes a stub report without a model session")
	answer := set.String("answer", "", "answer to the Engineer's open question")
	lane := set.String("lane", "", "lane id to direct --answer to (optional)")
	by := set.String("by", "", "who answers: observer when the Observer answers (t12 ui passes it); empty is a person")
	sprint := set.Int("sprint", 0, "run only tasks up to this sprint checkpoint (0 runs all sprints)")
	releaseOnly := set.Bool("release", false, "run only the release: its checks on the staging tip, the gate and the pull request body")
	replan := set.Bool("replan", false, "send unfinished lanes back to the Strategist with --note and stop after updating the Map")
	note := set.String("note", "", "guidance for the Strategist when --replan is set")
	if err := parse(set, args, "conversation"); err != nil {
		return err
	}
	if *replan && strings.TrimSpace(*note) == "" {
		return errors.New("--replan requires --note explaining what the Strategist should change")
	}
	h, unlock, err := e.openActiveHome(*home)
	if err != nil {
		return err
	}
	defer record.ReleaseInto(&err, unlock)
	err = withRunLocks(h, *req, func(ctx context.Context) error {
		if *answer != "" {
			if err := orchestrator.AnswerLane(h, *req, *lane, *answer, *by); err != nil {
				return err
			}
		}
		b, err := boundProject(h, *req)
		if err != nil {
			return err
		}
		if _, err := devops.UseHostToolchain(); err != nil {
			return err
		}
		s := &runSession{
			e: e, h: h, b: b, shouldSkipReview: *skipReview, ctx: ctx,
			lanes: map[string]*sandbox.Lane{}, plans: map[string]*analyzer.Plan{},
		}
		snapshot := b.confirmed
		if snapshot == "" {
			snapshot = "main"
		}
		pc, prefsJSON, err := s.cfgAt(snapshot)
		if err != nil {
			return err
		}
		s.h.Preferences = store.SHA256(prefsJSON)
		s.p, s.prefs, s.cmds = pc.Project, pc.Preferences, pc.Project.Commands
		teamAutoResolve := true
		if s.h.DB != nil {
			if st, serr := access.Open(s.h.DB).Read(); serr == nil {
				if wt, ok := st.TeamOfProject(s.p.Name); ok {
					teamAutoResolve = wt.AutoResolveTechnicalEnabled()
				}
			}
		}
		s.au = s.prefs.ResolveAutonomyWithTeam(os.Getenv(project.AutonomyEnv), teamAutoResolve)
		if s.adapter, s.image, err = sandbox.ResolveAdapter(sandbox.OSHost, "", s.p.CageImage); err != nil {
			return err
		}
		if s.change, err = spec.LoadAt(b.repo, s.p.Branches.Staging, b.change); err != nil {
			return err
		}
		if *replan {
			events, err := s.h.Events(*req)
			if err != nil {
				return err
			}
			active, err := orchestrator.Tasks(s.h, *req)
			if err != nil {
				return err
			}
			merged, unfinished := partitionReplanTasks(events, active)
			startID, err := orchestrator.NextTaskNumber(s.h, *req)
			if err != nil {
				return err
			}
			planned, err := replanWith(merged, unfinished, startID, func(completed []strategist.Task, nextID int) ([]strategist.Task, error) {
				stagingCommit, err := gitio.Exec.RevParse(b.repo, s.p.Branches.Staging)
				if err != nil {
					return nil, err
				}
				planWT := filepath.Join(s.h.Dir, "worktrees", *req+"@strategist")
				remove, err := gitio.Exec.DetachedCheckout(b.repo, planWT, stagingCommit)
				if err != nil {
					return nil, err
				}
				defer remove()
				return strategist.Plan(strategist.PlanInput{
					Home:           s.h,
					Request:        *req,
					Worktree:       planWT,
					Change:         s.change,
					DiffCapLines:   s.prefs.Budgets.DiffCapLines,
					AgentSlots:     s.prefs.Capacity.AgentSlots,
					Agent:          readonlysession.Options{Harness: s.prefs.Roles.Default.Harness, Model: s.prefs.Roles.Default.Model, Thinking: s.prefs.Roles.Default.Thinking},
					Feedback:       strings.TrimSpace(*note),
					CompletedTasks: completed,
					StartID:        nextID,
				})
			}, func(supersededIDs []string, nextTasks []strategist.Task) error {
				if err := orchestrator.SupersedeLanes(s.h, *req, supersededIDs, strings.TrimSpace(*note), *by); err != nil {
					return err
				}
				if err := orchestrator.AppendTasks(s.h, *req, nextTasks); err != nil {
					return err
				}
				_ = sandbox.RemoveLanes(*req)
				for _, lid := range supersededIDs {
					wt := filepath.Join(s.h.Dir, "worktrees", *req+"@"+lid)
					_ = gitio.Exec.RemoveWorktreeForce(b.repo, wt)
				}
				return nil
			})
			if err != nil {
				return err
			}
			fmt.Fprintf(e.stdout, "strategist: re-planned %d lane(s) (kept %d merged)\n", len(planned), len(merged))
			return nil
		}
		var tasks []strategist.Task
		if existing, err := orchestrator.Tasks(s.h, *req); err != nil {
			return err
		} else if len(existing) > 0 {
			renamed, err := orchestrator.ReopenLostLanes(s.h, *req, b.repo, s.p.Branches.Staging)
			if err != nil {
				return err
			}
			if len(renamed) > 0 {
				fmt.Fprintf(e.stdout, "%d merged lane(s) are not in %s, so they are built again: %s\n", len(renamed), s.p.Branches.Staging, formatRenamed(renamed))
				*releaseOnly = false
				if existing, err = orchestrator.Tasks(s.h, *req); err != nil {
					return err
				}
			}
			tasks = existing
		} else if !*releaseOnly {
			if !*skipReview {
				if err := s.runPreflight(*req, b.repo); err != nil {
					if errors.Is(err, orchestrator.ErrBlocked) {
						fmt.Fprintf(e.stdout, "\nblocked: %v\nsee `t12 request report --home %s --request %s`\n", err, s.h.Dir, *req)
						return errFailed
					}
					return err
				}
			}
			var planned bool
			var warn string
			tasks, planned, warn, err = strategist.Route(strategist.RouteInput{
				Home:         s.h,
				Request:      *req,
				Repo:         b.repo,
				Staging:      s.p.Branches.Staging,
				Change:       s.change,
				DiffCapLines: s.prefs.Budgets.DiffCapLines,
				AgentSlots:   s.prefs.Capacity.AgentSlots,
				Harness:      s.prefs.Roles.Default.Harness,
				Model:        s.prefs.Roles.Default.Model,
				Thinking:     s.prefs.Roles.Default.Thinking,
				SkipAgent:    *skipReview,
			})
			if warn != "" {
				fmt.Fprintf(e.stderr, "warning: %s\n", warn)
			}
			if err != nil {
				return err
			}
			if planned {
				fmt.Fprintf(e.stdout, "strategist: planned %d lane(s)\n", len(tasks))
			}
			if err := orchestrator.QueueTasks(s.h, *req, tasks); err != nil {
				return err
			}
		}
		base, err := strategist.BaseRules()
		if err != nil {
			return err
		}
		if s.rules, err = base.WithProject(s.prefs.Strategist.Rules); err != nil {
			return fmt.Errorf("%s strategist.rules: %w", project.PreferencesPath, err)
		}
		s.features = e2e.Features(s.change, nil)
		maps.Copy(s.features, e2e.Support(s.change))
		for _, t := range e2e.Screens(s.change) {
			s.screenIDs = append(s.screenIDs, t.Screen)
		}
		if err := sandbox.RemoveLanes(*req); err != nil {
			fmt.Fprintf(e.stderr, "warning: old lane cages of %s were not removed: %v\n", *req, err)
		}
		defer s.stopCages()
		s.deploys = &devops.Batch{DryRun: func(lane, commit string) (devops.DeployResult, error) {
			return devops.DeployDryRun(s.h, devops.DeploySpec{Request: *req, Lane: lane, RepoDir: b.repo, Commit: commit, Image: s.p.CageImage})
		}}
		s.checkSlots = s.prefs.Capacity.CheckSlots
		if s.checkSlots == 0 && s.adapter == "docker" {
			if n := sandbox.DockerCPUs(); n > 0 {
				s.checkSlots = max(1, n/2)
			}
		}
		flow, err := orchestrator.ChooseFlow(s.h, *req, s.prefs.Flow)
		if err != nil {
			return fmt.Errorf("%s flow: %w", project.PreferencesPath, err)
		}
		fmt.Fprintf(e.stdout, "flow: %s (%s)\n", flow.Name, strings.Join(flow.Steps, ", "))
		steps := s.steps()
		cfg := orchestrator.Config{
			Home: s.h, Request: *req, Repo: b.repo, Staging: s.p.Branches.Staging,
			FixAttempts: s.au.FixAttempts, Tokens: s.au.RetryTokens, Tasks: tasks, Rules: s.rules,
			StepRetries: s.au.StepRetries, AnswerQuestions: s.au.AnswerQuestions,
			AutoResolveTechnical: s.au.AutoResolveTechnical, AutoResolveCap: s.au.AutoResolveCap,
			Capacity: orchestrator.Capacity{AgentSlots: s.prefs.Capacity.AgentSlots, CheckSlots: s.checkSlots},
			Overlap:  s.prefs.Capacity.Overlap, QuietWindow: time.Duration(s.prefs.Capacity.QuietWindowS) * time.Second,
			MaxSprint: *sprint,
			Asked:     s.asked, ReleaseStale: s.releaseStale(*req), ClearFixLanes: s.clearStaleFixLanes(*req), LiveCapacity: s.liveCapacity,
			Paused: func(lane, step, reason string) {
				s.say(orchestrator.Ctx{Lane: lane}, "paused as a Problem at %s: %s; the other lanes carry on\n", step, reason)
			},
		}
		released, err := releasesDone(s.h, *req)
		if err != nil {
			return err
		}
		if *releaseOnly {
			out, err := steps[orchestrator.Release](orchestrator.Ctx{Request: *req, Lane: orchestrator.ReleaseLane, Staging: s.p.Branches.Staging})
			if err != nil {
				return err
			}
			if out.Verdict != record.Pass {
				var msgs []string
				for _, f := range out.Findings {
					msgs = append(msgs, f.Message)
				}
				fmt.Fprintf(e.stdout, "release: %s: %s\n", out.Verdict, strings.Join(msgs, "; "))
				return errFailed
			}
			if !s.shouldRunAgain {
				s.closeRun(*req)
				return nil
			}
			err = nil
		} else {
			err = orchestrator.Run(ctx, cfg, steps)
		}
		for pass := 0; err == nil && s.shouldRunAgain && pass < 3; pass++ {
			s.shouldRunAgain = false
			fmt.Fprintf(e.stdout, "\nthe release started fix lanes: running them\n")
			err = orchestrator.Run(ctx, cfg, steps)
		}
		if errors.Is(err, orchestrator.ErrBlocked) {
			fmt.Fprintf(e.stdout, "\nblocked: %v\nsee `t12 request report --home %s --request %s`\n", err, s.h.Dir, *req)
			return errFailed
		}
		if errors.Is(err, orchestrator.ErrWaiting) {
			parked, perr := parkedLanes(s.h, *req)
			if perr != nil {
				return perr
			}
			fmt.Fprintf(e.stdout, "\n%v\n", err)
			for lane, why := range parked {
				fmt.Fprintf(e.stdout, "- lane %s: %s\n", lane, why)
			}
			fmt.Fprintf(e.stdout, "after the OK, run `t12 run --home %s --conversation %s` again\n", s.h.Dir, *req)
			return errFailed
		}
		if err != nil {
			return err
		}
		paused, err := orchestrator.Paused(s.h, *req)
		if err != nil {
			return err
		}
		ids := slices.Sorted(maps.Keys(paused))
		for _, id := range ids {
			fmt.Fprintf(e.stdout, "paused: %s: %s\n", id, paused[id])
		}
		if *sprint > 0 {
			if allTasks, terr := orchestrator.Tasks(s.h, *req); terr == nil && slices.ContainsFunc(allTasks, func(t strategist.Task) bool { return t.Sprint > *sprint }) {
				fmt.Fprintf(e.stdout, "sprint %d checkpoint complete on %s\n", *sprint, s.p.Branches.Staging)
			}
		}
		if n, rerr := releasesDone(s.h, *req); rerr != nil {
			fmt.Fprintf(e.stderr, "warning: closure skipped: %v\n", rerr)
		} else if n > released {
			s.closeRun(*req)
		}
		fmt.Fprintf(e.stdout, "\ndone. report: t12 request report --home %s --request %s\n", s.h.Dir, *req)
		return nil
	})
	if err == nil || errors.Is(err, errFailed) {
		recordOutcomesBestEffort(e, h, *req)
	}
	if errors.Is(err, errFailed) {
		return exitCodeError{code: orchestrator.ExitOutcome}
	}
	return err
}

func recordOutcomesBestEffort(e env, h record.Home, reqs ...string) {
	if _, err := rollup.RecordOutcomesFor(h, reqs...); err != nil {
		fmt.Fprintf(e.stderr, "warning: could not record decision outcomes: %v\n", err)
	}
}

func formatRenamed(renamed map[string]string) string {
	pairs := make([]string, 0, len(renamed))
	for _, old := range slices.Sorted(maps.Keys(renamed)) {
		pairs = append(pairs, old+" as "+renamed[old])
	}
	return strings.Join(pairs, ", ")
}

func partitionReplanTasks(events []record.Event, active []strategist.Task) (merged []strategist.Task, unfinished []strategist.Task) {
	done, split := map[string]bool{}, map[string]bool{}
	for _, e := range events {
		if e.Lane == "" {
			continue
		}
		switch e.Type {
		case record.EvLaneDone:
			done[e.Lane] = true
		case orchestrator.EvLaneSplit:
			split[e.Lane] = true
		}
	}
	for _, t := range active {
		if split[t.ID] {
			continue
		}
		if done[t.ID] {
			merged = append(merged, t)
		} else {
			unfinished = append(unfinished, t)
		}
	}
	return merged, unfinished
}

func replanWith(
	merged, unfinished []strategist.Task,
	startID int,
	planFn func(completed []strategist.Task, startID int) ([]strategist.Task, error),
	commitFn func(supersededIDs []string, planned []strategist.Task) error,
) ([]strategist.Task, error) {
	if len(unfinished) == 0 {
		return nil, errors.New("all lanes are already merged")
	}
	planned, err := planFn(merged, startID)
	if err != nil {
		return nil, err
	}
	superseded := make([]string, 0, len(unfinished))
	for _, t := range unfinished {
		superseded = append(superseded, t.ID)
	}
	if err := commitFn(superseded, planned); err != nil {
		return nil, err
	}
	return planned, nil
}
