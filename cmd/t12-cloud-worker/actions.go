package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/cone-labs/turbo-12f/internal/cloud/backend"
	"github.com/cone-labs/turbo-12f/internal/cloud/cloudstate"
	"github.com/cone-labs/turbo-12f/internal/cloud/kanban"
	"github.com/cone-labs/turbo-12f/internal/credhome"
	"github.com/cone-labs/turbo-12f/internal/imginput"
	"github.com/cone-labs/turbo-12f/internal/jobfail"
	"github.com/cone-labs/turbo-12f/internal/orchestrator"
	"github.com/cone-labs/turbo-12f/internal/project"
	"github.com/cone-labs/turbo-12f/internal/record"
	rolecontext "github.com/cone-labs/turbo-12f/internal/roles/context"
	"github.com/cone-labs/turbo-12f/internal/roles/release"
	"github.com/cone-labs/turbo-12f/internal/ui"
)

type actionEnv struct {
	cfg     workerConfig
	home    record.Home
	job     *liveJob
	tail    *rollingTail
	prodDir string
}

type actionFunc func(ctx context.Context, e *actionEnv) error

var actionHandlers = map[cloudstate.Action]actionFunc{
	cloudstate.ActionAsk:            actionAsk,
	cloudstate.ActionAnswer:         actionAnswer,
	cloudstate.ActionExplain:        actionExplain,
	cloudstate.ActionIssues:         actionIssues,
	cloudstate.ActionInitProject:    actionInitProject,
	cloudstate.ActionConnect:        actionConnect,
	cloudstate.ActionConfirm:        actionConfirm,
	cloudstate.ActionRun:            actionRun,
	cloudstate.ActionReplan:         actionReplan,
	cloudstate.ActionPollDecisions:  actionPollDecisions,
	cloudstate.ActionProgressReport: actionProgressReport,
	cloudstate.ActionReleaseMerge:   actionReleaseMerge,
	cloudstate.ActionTryPublish:     actionTryPublish,
	cloudstate.ActionConfigSet:      actionConfigSet,
	cloudstate.ActionConfigDecide:   actionConfigDecide,
}

func executeAction(ctx context.Context, cfg workerConfig, home record.Home, job *liveJob, tail *rollingTail) error {
	handle, ok := actionHandlers[cfg.Action]
	if !ok {
		return fmt.Errorf("unknown cloud worker action %q", cfg.Action)
	}
	e := &actionEnv{cfg: cfg, home: home, job: job, tail: tail}
	if cfg.Project != "" {
		e.prodDir = record.ProjectDir(cfg.HomeDir, cfg.Project)
	}
	return handle(ctx, e)
}

func (e *actionEnv) logf(format string, args ...any) {
	_, _ = fmt.Fprintf(e.tail, format, args...)
}

func (e *actionEnv) runT12(args ...string) error { return e.cfg.runT12(e.tail, args...) }

func (e *actionEnv) prepare(ctx context.Context) error {
	return e.cfg.prepareProjectRepo(ctx, e.prodDir)
}

func (e *actionEnv) pushAndSnapshot(ctx context.Context) error {
	if err := e.cfg.pushProjectRepo(ctx, e.prodDir); err != nil {
		return err
	}
	e.cfg.snapshotProject(ctx, e.cfg.Project, e.prodDir)
	return nil
}

func (e *actionEnv) bindToRequest() {
	if e.prodDir == "" && e.cfg.RequestID != "" {
		e.prodDir, e.cfg.Project, e.cfg.Repository = resolveFromBound(e.home, e.cfg.RequestID, e.cfg.Project, e.cfg.Repository)
	}
}

func (e *actionEnv) target() buildTarget {
	return buildTarget{Request: e.cfg.RequestID, Project: e.cfg.Project, Repo: e.cfg.Repository, Dir: e.prodDir}
}

func (e *actionEnv) conversationTurn(task cloudstate.AskTask, summary string, turn func(rolecontext.Options) (rolecontext.Result, error)) error {
	opts, err := e.cfg.buildContextOptions(task, e.prodDir)
	if err != nil {
		return err
	}
	res, err := turn(opts)
	if err != nil {
		return err
	}
	e.logf(summary, res.Request, res.Turn)
	return e.cfg.State.ClearTask(e.cfg.JobKey)
}

func (e *actionEnv) loadConversationTask(ctx context.Context) (cloudstate.AskTask, error) {
	task, err := e.cfg.loadAskTask()
	if err != nil {
		return task, err
	}
	if conv, verr := rolecontext.View(e.home, task.RequestID); verr == nil {
		e.prodDir, e.cfg.Repository = conversationRepo(e.home, conv, task, e.prodDir, e.cfg.Repository)
	}
	if e.cfg.Repository != "" && e.prodDir != "" {
		err = e.prepare(ctx)
	}
	return task, err
}

func actionAsk(ctx context.Context, e *actionEnv) error {
	task, err := e.cfg.loadAskTask()
	if err != nil {
		return err
	}
	repoSlug := e.locateAskProject(task)
	if repoSlug != "" && e.prodDir != "" {
		e.cfg.Repository = repoSlug
		if err := e.prepare(ctx); err != nil {
			return err
		}
	}
	return e.conversationTurn(task, "conversation: %s (turn %d)\n", func(opts rolecontext.Options) (rolecontext.Result, error) {
		return rolecontext.Start(e.home, task.RequestID, task.Text, opts)
	})
}

func (e *actionEnv) locateAskProject(task cloudstate.AskTask) string {
	repoSlug := cmp.Or(task.Repository, e.cfg.Repository)
	prodName := task.Project
	if prodName == "" && repoSlug != "" {
		if cp, ok, perr := e.home.FindProjectByRepo(repoSlug); perr == nil && ok {
			prodName = cp.Name
			e.prodDir = cmp.Or(cp.RepoDir, e.prodDir)
		}
	}
	if prodName != "" && repoSlug == "" {
		if cp, ok, perr := e.home.FindProjectByName(prodName); perr == nil && ok {
			repoSlug = cp.Repository
			e.prodDir = cmp.Or(cp.RepoDir, e.prodDir)
		}
	}
	if e.prodDir == "" && prodName != "" {
		e.prodDir = record.ProjectDir(e.cfg.HomeDir, prodName)
	}
	return repoSlug
}

func actionAnswer(ctx context.Context, e *actionEnv) error {
	task, err := e.loadConversationTask(ctx)
	if err != nil {
		return err
	}
	return e.conversationTurn(task, "conversation: %s (turn %d)\n", func(opts rolecontext.Options) (rolecontext.Result, error) {
		return rolecontext.Answer(e.home, task.RequestID, task.Text, opts)
	})
}

func actionIssues(ctx context.Context, e *actionEnv) error {
	task, err := e.loadConversationTask(ctx)
	if err != nil {
		return err
	}
	return e.conversationTurn(task, "conversation: %s issues updated (turn %d)\n", func(opts rolecontext.Options) (rolecontext.Result, error) {
		return rolecontext.UpdateIssues(e.home, task.RequestID, task.Issues, task.Note, opts)
	})
}

func actionExplain(_ context.Context, e *actionEnv) error {
	task, err := e.cfg.loadAskTask()
	if err != nil {
		return err
	}
	paths, err := e.cfg.stageImages(task)
	if err != nil {
		return err
	}
	images, err := imginput.ValidateFiles(paths)
	if err != nil {
		return err
	}
	rm := project.HostRoleModel()
	if task.Agent != nil && task.Agent.Harness != "" {
		rm = *task.Agent
	}
	answer, err := ui.ExplainOnWorker(task.RequestID, task.Text, images, project.NormalizeRoleModel(rm), e.cfg.workerEnv(), credhome.Dir())
	if err != nil {
		return err
	}
	task.Answer = answer
	return e.cfg.State.SaveTask(e.cfg.JobKey, task)
}

func actionInitProject(ctx context.Context, e *actionEnv) error {
	cfg := e.cfg
	if err := e.runT12("repo", "init", "--home", cfg.HomeDir, "--name", cfg.Project, "--type", cmp.Or(cfg.Args["project_type"], "web-app"), "--repo", cfg.Repository, "--by", cfg.Acceptor); err != nil {
		return err
	}
	if _, err := runGit(ctx, cfg.gitEnv(), e.prodDir, "remote", "add", "origin", githubURL(cfg.Repository)); err != nil {
		_, _ = runGit(ctx, cfg.gitEnv(), e.prodDir, "remote", "set-url", "origin", githubURL(cfg.Repository))
	}
	return e.pushAndSnapshot(ctx)
}

func actionConnect(ctx context.Context, e *actionEnv) error {
	cfg := e.cfg
	args := []string{"repo", "connect", "--home", cfg.HomeDir, "--repo", cfg.Repository, "--name", cfg.Project, "--by", cfg.Acceptor}
	if t := cfg.Args["project_type"]; t != "" {
		args = append(args, "--type", t)
	}
	if err := e.runT12(args...); err != nil {
		return err
	}
	return e.pushAndSnapshot(ctx)
}

func actionConfirm(ctx context.Context, e *actionEnv) error {
	if err := e.ensureRepository(ctx); err != nil {
		return err
	}
	cfg := e.cfg
	args := []string{"confirm", "--home", cfg.HomeDir, "--conversation", cfg.RequestID, "--acceptor", cfg.Acceptor, "--name", cfg.Project, "--project-dir", e.prodDir}
	if cfg.Repository != "" {
		args = append(args, "--github", cfg.Repository)
	}
	if err := e.runT12(args...); err != nil {
		return err
	}
	if cfg.Repository != "" {
		if _, err := runGit(ctx, cfg.gitEnv(), e.prodDir, "remote", "get-url", "origin"); err != nil {
			_, _ = runGit(ctx, cfg.gitEnv(), e.prodDir, "remote", "add", "origin", githubURL(cfg.Repository))
		}
		if err := cfg.pushProjectRepo(ctx, e.prodDir); err != nil {
			return err
		}
	}
	if _, _, err := backend.SyncPlanIssues(ctx, cfg.gh(), e.home, cfg.RequestID, cfg.Project, cfg.Repository, cfg.repoOwner(e.home), cfg.Acceptor); err != nil {
		e.logf("github sync warning: %v\n", err)
	}
	cfg.snapshotProject(ctx, cfg.Project, e.prodDir)
	if cfg.Args["autostart"] == "1" {
		return e.startBuild(ctx)
	}
	return nil
}

func (e *actionEnv) ensureRepository(ctx context.Context) error {
	cfg := &e.cfg
	switch {
	case cfg.Repository == "" && cfg.Project != "":
		owner := cfg.repoOwner(e.home)
		created, err := cfg.gh().CreateRepo(ctx, owner, cfg.Project, true, false)
		if err != nil {
			return fmt.Errorf("creating the GitHub repository %s: %w", cmp.Or(owner, "(your account)")+"/"+cfg.Project, err)
		}
		cfg.Repository = created.FullName
		e.logf("Created GitHub repository %s\n", created.FullName)
	case cfg.Repository != "":
		return e.prepare(ctx)
	}
	return nil
}

// startBuild runs the build a confirm asked to start straight away. The build gets its own job record, so the
// conversation's run slot shows it like a run started from the app.
func (e *actionEnv) startBuild(ctx context.Context) error {
	cfg := e.cfg
	e.job.setAction(cloudstate.ActionRun)
	rec := cloudstate.JobRecord{
		Key:        cloudstate.RunSlot(cfg.RequestID),
		RequestID:  cfg.RequestID,
		Action:     string(cloudstate.ActionRun),
		Project:    cfg.Project,
		Repository: cfg.Repository,
		Actor:      cfg.Acceptor,
		RunID:      cfg.RunID,
		HTMLURL:    cfg.HTMLURL,
		Status:     "in_progress",
		StartedAt:  time.Now().Unix(),
	}
	saveErr := e.saveRecord(rec)
	args := []string{"run", "--home", cfg.HomeDir, "--conversation", cfg.RequestID}
	if sprint := strings.TrimSpace(cfg.Args["sprint"]); sprint != "" {
		args = append(args, "--sprint", sprint)
	}
	res := e.runAndPublish(ctx, e.target(), args...)
	err := res.err()
	finishRecord(&rec, res.runLines, err)
	rec.Lines = e.tail.snapshot()
	saveErr = errors.Join(saveErr, e.saveRecord(rec))
	if saveErr != nil && (err == nil || jobfail.IsOutcome(err)) {
		return saveErr
	}
	return err
}

func (e *actionEnv) saveRecord(rec cloudstate.JobRecord) error {
	if err := e.cfg.State.SaveJob(rec); err != nil {
		return fmt.Errorf("recording job %s: %w", rec.Key, err)
	}
	return nil
}

func actionRun(ctx context.Context, e *actionEnv) error {
	cfg := &e.cfg
	e.resolveBuild()
	if cfg.Repository == "" && cfg.Project != "" {
		e.logf("The project has no GitHub repository yet; creating it before the build...\n")
		args := map[string]string{"autostart": "1"}
		if sprint := cfg.Args["sprint"]; sprint != "" {
			args["sprint"] = sprint
		}
		cfg.Args = args
		return actionConfirm(ctx, e)
	}
	return e.build(ctx, e.runArgs())
}

func actionReplan(ctx context.Context, e *actionEnv) error {
	e.resolveBuild()
	if e.cfg.Repository == "" && e.cfg.Project != "" {
		return fmt.Errorf("replan needs the project's GitHub repository, and %s has none yet: confirm the plan first", e.cfg.Project)
	}
	return e.build(ctx, e.replanArgs())
}

func (e *actionEnv) resolveBuild() {
	e.bindToRequest()
	if e.cfg.Repository == "" && e.cfg.RequestID != "" {
		_, _, e.cfg.Repository = resolveFromBound(e.home, e.cfg.RequestID, e.cfg.Project, "")
	}
}

func (e *actionEnv) build(ctx context.Context, args []string) error {
	if err := e.prepare(ctx); err != nil {
		return err
	}
	return e.runAndPublish(ctx, e.target(), args...).err()
}

func (e *actionEnv) runArgs() []string {
	cfg := e.cfg
	args := []string{"run", "--home", cfg.HomeDir, "--conversation", cfg.RequestID}
	if lane := cfg.Args["lane"]; lane != "" {
		args = append(args, "--lane", lane)
	}
	ans := cfg.Args["answer"]
	if ans == "" && cfg.Args["by"] != "observer" {
		if paused, err := orchestrator.Paused(e.home, cfg.RequestID); err == nil && len(paused) > 0 {
			ans = orchestrator.TryAgainText
		}
	}
	if ans != "" {
		args = append(args, "--answer", ans)
	}
	if by := cfg.Args["by"]; by != "" {
		args = append(args, "--by", by)
	}
	if sprint := strings.TrimSpace(cfg.Args["sprint"]); sprint != "" {
		args = append(args, "--sprint", sprint)
	}
	return args
}

func (e *actionEnv) replanArgs() []string {
	cfg := e.cfg
	args := []string{"run", "--home", cfg.HomeDir, "--conversation", cfg.RequestID, "--replan"}
	if note := strings.TrimSpace(cfg.Args["note"]); note != "" {
		args = append(args, "--note", note)
	}
	if by := cfg.Args["by"]; by != "" {
		args = append(args, "--by", by)
	}
	return args
}

func actionProgressReport(ctx context.Context, e *actionEnv) error {
	cfg := e.cfg
	repoSlug := cfg.Repository
	if repoSlug == "" && cfg.RequestID != "" {
		_, _, repoSlug = resolveFromBound(e.home, cfg.RequestID, cfg.Project, cfg.Repository)
	}
	if repoSlug == "" && cfg.Project != "" {
		if cp, ok, perr := e.home.FindProjectByName(cfg.Project); perr == nil && ok {
			repoSlug = cp.Repository
		}
	}
	if repoSlug == "" {
		return errors.New("repository is required for progress-report")
	}
	client := cfg.gh()
	issues, err := client.ListBoardIssues(ctx, repoSlug, "all")
	if err != nil {
		return err
	}
	prs, err := client.ListPullRequests(ctx, repoSlug, "all", "", "")
	if err != nil {
		return err
	}
	md := kanban.BuildProgressReport(repoSlug, issues, prs).RenderMarkdown()
	e.logf("%s", md)
	safeRepo := strings.ReplaceAll(strings.TrimSpace(repoSlug), "/", "-")
	if _, err := e.home.WriteFile("reports", cmp.Or(cfg.RequestID, safeRepo, "latest")+".md", []byte(md)); err != nil {
		return err
	}
	if num, perr := strconv.Atoi(strings.TrimSpace(cfg.Args["comment_issue"])); perr == nil && num > 0 {
		return client.CreateIssueComment(ctx, repoSlug, num, md)
	}
	return nil
}

func actionReleaseMerge(ctx context.Context, e *actionEnv) error {
	e.bindToRequest()
	if err := e.prepare(ctx); err != nil {
		return err
	}
	cfg := e.cfg
	mainBranch, delivering := e.deliveryScope()
	if err := e.runT12("release", "merge", "--home", cfg.HomeDir, "--conversation", cfg.RequestID, "--by", cfg.Acceptor); err != nil {
		return err
	}
	if err := cfg.pushProjectRepo(ctx, e.prodDir); err != nil {
		return err
	}
	commit, _ := runGit(ctx, cfg.gitEnv(), e.prodDir, "rev-parse", "--short", "refs/heads/"+mainBranch)
	sync := ghSync{Client: cfg.gh(), Home: e.home, Repo: cfg.Repository, Tail: e.tail}
	if err := sync.closeDelivered(ctx, deliveredWork{Requests: delivering, Branch: mainBranch, Commit: commit}); err != nil {
		e.logf("closing the delivered issues: %v\n", err)
	}
	cfg.snapshotProject(ctx, cfg.Project, e.prodDir)
	return nil
}

func (e *actionEnv) deliveryScope() (mainBranch string, requests []string) {
	mainBranch, requests = project.DefaultMainBranch, []string{e.cfg.RequestID}
	b, err := release.BoundOf(e.home, e.cfg.RequestID)
	if err != nil {
		return mainBranch, requests
	}
	mainBranch = cmp.Or(b.Project.Branches.Main, mainBranch)
	if carried, _, cerr := release.CarriedBy(e.home, b.Repo); cerr == nil {
		for _, c := range carried {
			if !slices.Contains(requests, c.Request) {
				requests = append(requests, c.Request)
			}
		}
	}
	return mainBranch, requests
}

func actionTryPublish(ctx context.Context, e *actionEnv) error {
	e.bindToRequest()
	if err := e.prepare(ctx); err != nil {
		return err
	}
	return e.runT12("try", "publish", "--home", e.cfg.HomeDir, "--conversation", e.cfg.RequestID, "--by", e.cfg.Acceptor)
}

func actionConfigSet(ctx context.Context, e *actionEnv) error {
	if err := e.prepare(ctx); err != nil {
		return err
	}
	cfg := e.cfg
	if err := e.runT12("config", "set", "--repo", e.prodDir, "--home", cfg.HomeDir,
		"--key", cfg.Args["key"], "--value", cfg.Args["value"], "--by", cfg.Acceptor, "--why", cfg.Args["why"]); err != nil {
		return err
	}
	return e.pushAndSnapshot(ctx)
}

func actionConfigDecide(ctx context.Context, e *actionEnv) error {
	if err := e.prepare(ctx); err != nil {
		return err
	}
	cfg := e.cfg
	if err := e.runT12("config", cfg.Args["verb"], "--home", cfg.HomeDir,
		"--proposal", cfg.Args["proposal"], "--by", cfg.Acceptor, "--why", cfg.Args["why"], "--operator-checked"); err != nil {
		return err
	}
	return e.pushAndSnapshot(ctx)
}
