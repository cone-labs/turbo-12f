package main

import (
	"context"

	"github.com/cone-labs/turbo-12f/internal/jobfail"
	"github.com/cone-labs/turbo-12f/internal/project"
)

type buildTarget struct {
	Request string
	Project string
	Repo    string
	Dir     string
}

type buildResult struct {
	runErr   error
	runLines []string
	pushErr  error
	waiting  int
}

// err is the error the action ends with: a push that failed fails a run that did not fail, and a run that ended
// waiting on need-decision issues is not an error at all.
func (r buildResult) err() error {
	err := r.runErr
	if r.pushErr != nil && (err == nil || jobfail.IsOutcome(err)) {
		err = r.pushErr
	}
	if err != nil && r.waiting > 0 && r.pushErr == nil {
		return nil
	}
	return err
}

func (e *actionEnv) runAndPublish(ctx context.Context, t buildTarget, args ...string) buildResult {
	cfg := e.cfg
	sync := ghSync{
		Client:  cfg.gh(),
		Home:    e.home,
		Request: t.Request,
		Repo:    t.Repo,
		Dir:     t.Dir,
		GitEnv:  cfg.gitEnv(),
		Tail:    e.tail,
	}
	res := buildResult{runErr: cfg.runT12Live(ctx, e.tail, sync, args...)}
	res.runLines = e.tail.snapshot()
	sync.Staging = project.StagingBranchOf(t.Dir)
	if err := sync.syncIssuesAndPRs(ctx); err != nil {
		e.logf("kanban sync warning: %v\n", err)
	}
	if res.pushErr = cfg.pushProjectRepo(ctx, t.Dir); res.pushErr != nil {
		e.logf("push failed: %v\n", res.pushErr)
	}
	cfg.snapshotProject(ctx, t.Project, t.Dir)
	var err error
	if res.waiting, err = sync.syncNeedDecisions(ctx); err != nil {
		e.logf("need-decision sync warning: %v\n", err)
	}
	if res.runErr != nil && res.waiting > 0 && res.pushErr == nil {
		e.logf("waiting for human decision on %d GitHub issue(s)\n", res.waiting)
	}
	return res
}
