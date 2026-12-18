package main

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/cone-labs/turbo-12f/internal/adapters/ghcli"
	"github.com/cone-labs/turbo-12f/internal/cloud/decisions"
	"github.com/cone-labs/turbo-12f/internal/cloud/ghapi"
	"github.com/cone-labs/turbo-12f/internal/cloud/issuelink"
	"github.com/cone-labs/turbo-12f/internal/cloud/kanban"
	"github.com/cone-labs/turbo-12f/internal/orchestrator"
	"github.com/cone-labs/turbo-12f/internal/project"
	"github.com/cone-labs/turbo-12f/internal/record"
	"github.com/cone-labs/turbo-12f/internal/roles/strategist"
	"github.com/cone-labs/turbo-12f/internal/spec"
)

type ghSync struct {
	Client  *ghapi.Client
	Home    record.Home
	Request string
	Repo    string
	Dir     string
	Staging string
	GitEnv  []string
	Tail    io.Writer
}

var (
	kanbanSyncMu       sync.Mutex
	kanbanMilestones   sync.Map
	kanbanSyncInterval = 20 * time.Second
)

// lanePRAttempts and lanePRRetryDelay: GitHub may refuse a pull request for a branch that was pushed a moment ago
// (the head is not yet visible, or a rate limit), so opening one is tried again before the lane goes without it.
var (
	lanePRAttempts   = 3
	lanePRRetryDelay = 2 * time.Second
)

func (s ghSync) enabled() bool { return s.Client != nil && s.Request != "" && s.Repo != "" }

func (s ghSync) logf(format string, args ...any) {
	if s.Tail != nil {
		_, _ = fmt.Fprintf(s.Tail, format, args...)
	}
}

func (s ghSync) syncIssues(ctx context.Context) error {
	return s.pass(func(p *kanbanPass) error { return p.syncLanes(ctx) })
}

func (s ghSync) syncIssuesAndPRs(ctx context.Context) error {
	return s.pass(func(p *kanbanPass) error {
		if err := p.syncLanes(ctx); err != nil {
			return err
		}
		return p.syncPullRequests(ctx)
	})
}

func (s ghSync) pass(run func(*kanbanPass) error) error {
	if !s.enabled() {
		return nil
	}
	kanbanSyncMu.Lock()
	defer kanbanSyncMu.Unlock()
	p, err := s.load()
	if err != nil || p == nil {
		return err
	}
	return run(p)
}

type laneBoard struct {
	changeID      string
	planNumber    int
	issue         map[string]int
	issueStatus   map[string]string
	issueReason   map[string]string
	pr            map[string]int
	prMerged      map[string]bool
	merged        map[string]bool
	mergedEvents  []record.Event
	supersededSet map[string]bool
	superseded    []string
}

func scanLaneBoard(events []record.Event) laneBoard {
	b := laneBoard{
		issue:         map[string]int{},
		issueStatus:   map[string]string{},
		issueReason:   map[string]string{},
		pr:            map[string]int{},
		prMerged:      map[string]bool{},
		merged:        map[string]bool{},
		supersededSet: map[string]bool{},
	}
	for _, ev := range events {
		switch ev.Type {
		case record.EvProjectBound:
			if c, _ := ev.Detail["change"].(string); c != "" {
				b.changeID = c
			}
		case issuelink.EvIssueSynced:
			if kind, _ := ev.Detail["kind"].(string); kind == "plan" {
				if n, ok := ev.Detail["number"].(float64); ok {
					b.planNumber = int(n)
				}
			}
		case kanban.EvLaneIssueSynced:
			if n, ok := ev.Detail["number"].(float64); ok && n > 0 {
				b.issue[ev.Lane] = int(n)
			}
			if st, _ := ev.Detail["status"].(string); st != "" {
				b.issueStatus[ev.Lane] = st
			}
			b.issueReason[ev.Lane], _ = ev.Detail["reason_hash"].(string)
		case kanban.EvLanePROpened:
			if n, ok := ev.Detail["number"].(float64); ok && n > 0 {
				b.pr[ev.Lane] = int(n)
			}
		case kanban.EvLanePRMerged:
			b.prMerged[ev.Lane] = true
		case orchestrator.EvLaneSuperseded:
			if ev.Lane != "" && !b.supersededSet[ev.Lane] {
				b.supersededSet[ev.Lane] = true
				b.superseded = append(b.superseded, ev.Lane)
			}
		case record.EvMerged:
			if ev.Lane != "" {
				b.merged[ev.Lane] = true
				b.mergedEvents = append(b.mergedEvents, ev)
			}
		}
	}
	return b
}

type kanbanPass struct {
	ghSync
	staging   string
	tasks     []strategist.Task
	taskByID  map[string]strategist.Task
	events    []record.Event
	paused    map[string]string
	reports   []record.RoleReport
	board     laneBoard
	change    *spec.Change
	template  string
	assignees []string

	listed  []ghapi.BoardIssue
	listErr error
	didList bool
}

func (s ghSync) load() (*kanbanPass, error) {
	tasks, err := orchestrator.Tasks(s.Home, s.Request)
	if err != nil || len(tasks) == 0 {
		return nil, err
	}
	events, err := s.Home.Events(s.Request)
	if err != nil {
		return nil, err
	}
	paused, err := orchestrator.Paused(s.Home, s.Request)
	if err != nil {
		return nil, err
	}
	reports, _ := s.Home.Reports(s.Request)
	p := &kanbanPass{
		ghSync:    s,
		staging:   cmp.Or(strings.TrimSpace(s.Staging), project.DefaultStagingBranch),
		tasks:     tasks,
		taskByID:  make(map[string]strategist.Task, len(tasks)),
		events:    events,
		paused:    paused,
		reports:   reports,
		board:     scanLaneBoard(events),
		template:  kanban.LoadIssueTemplate(s.Dir),
		assignees: resolveDecisionAssignees(s.Dir),
	}
	for _, t := range tasks {
		p.taskByID[t.ID] = t
	}
	if s.Dir != "" && p.board.changeID != "" {
		if ch, cerr := spec.LoadAt(s.Dir, p.staging, p.board.changeID); cerr == nil {
			p.change = &ch
		}
	}
	return p, nil
}

func (p *kanbanPass) boardIssues(ctx context.Context) ([]ghapi.BoardIssue, error) {
	if !p.didList {
		p.didList = true
		p.listed, p.listErr = p.Client.ListBoardIssues(ctx, p.Repo, "all")
	}
	return p.listed, p.listErr
}

func (p *kanbanPass) labelsOf(ctx context.Context, number int) []string {
	all, err := p.boardIssues(ctx)
	if err != nil {
		return nil
	}
	for _, iss := range all {
		if iss.Number == number {
			return iss.Labels
		}
	}
	return nil
}

func (p *kanbanPass) syncLanes(ctx context.Context) error {
	for _, t := range p.tasks {
		if err := p.syncLane(ctx, t); err != nil {
			return err
		}
	}
	return p.closeSupersededLanes(ctx)
}

func (p *kanbanPass) laneStatus(t strategist.Task) (status, reason string) {
	status = kanban.DeriveLaneStatus(t.ID, p.events)
	reason, isPaused := p.paused[t.ID]
	if isPaused && status != kanban.StatusDone {
		return kanban.StatusBlocked, cmp.Or(strings.TrimSpace(reason), "A person needs to answer before it can go on.")
	}
	return status, ""
}

func (p *kanbanPass) syncLane(ctx context.Context, t strategist.Task) error {
	b := &p.board
	status, reason := p.laneStatus(t)
	hash := reasonHash(reason)
	sprint := max(t.Sprint, 1)

	num := b.issue[t.ID]
	if num == 0 {
		var err error
		if num, err = p.findOrOpenLaneIssue(ctx, t, status, sprint); err != nil {
			return err
		}
	}

	statusChanged := b.issueStatus[t.ID] != status
	if !statusChanged && hash == b.issueReason[t.ID] {
		return nil
	}
	if statusChanged && !p.relabel(ctx, t, num, status, sprint) {
		return nil
	}
	recorded := hash
	if reason != "" && hash != b.issueReason[t.ID] {
		if cerr := p.Client.CreateIssueComment(ctx, p.Repo, num, pausedComment(reason)); cerr != nil {
			recorded = b.issueReason[t.ID]
			p.logf("kanban issue #%d comment not posted: %v\n", num, cerr)
		}
	}
	if !statusChanged && recorded == b.issueReason[t.ID] {
		return nil
	}
	detail := map[string]any{"repo": p.Repo, "number": num, "status": status}
	if recorded != "" {
		detail["reason_hash"] = recorded
	}
	if _, err := p.Home.Append(p.Request, record.Event{Lane: t.ID, Type: kanban.EvLaneIssueSynced, Detail: detail}); err != nil {
		return err
	}
	b.issueStatus[t.ID] = status
	b.issueReason[t.ID] = recorded
	return nil
}

func (p *kanbanPass) findOrOpenLaneIssue(ctx context.Context, t strategist.Task, status string, sprint int) (int, error) {
	all, err := p.boardIssues(ctx)
	if err != nil {
		return 0, err
	}
	if found, ok := kanban.FindLaneIssue(all, p.Request, t.ID); ok {
		p.board.issue[t.ID] = found.Number
		return found.Number, nil
	}
	title, body := kanban.RenderTaskIssue(p.template, p.Request, t, p.change, p.board.planNumber)
	iss, err := p.Client.CreateIssueWithOptions(ctx, p.Repo, ghapi.IssueCreateOptions{
		Title:     title,
		Body:      body,
		Labels:    kanban.MergeLabels(nil, t.Type, status),
		Assignees: p.assignees,
		Milestone: milestoneNumber(ctx, p.Client, p.Repo, sprint),
	})
	if err != nil {
		return 0, err
	}
	recorded := status
	if status == kanban.StatusDone {
		if uerr := p.Client.UpdateIssue(ctx, p.Repo, iss.Number, ghapi.IssueUpdateOptions{State: "closed", Labels: kanban.MergeLabels(nil, t.Type, status)}); uerr != nil {
			recorded = ""
			p.logf("kanban issue #%d not closed: %v\n", iss.Number, uerr)
		}
	}
	if _, err := p.Home.Append(p.Request, record.Event{
		Lane: t.ID,
		Type: kanban.EvLaneIssueSynced,
		Detail: map[string]any{
			"repo":      p.Repo,
			"number":    iss.Number,
			"ref":       iss.Ref,
			"url":       iss.URL,
			"title":     iss.Title,
			"status":    recorded,
			"milestone": kanban.SprintMilestoneTitle(sprint),
		},
	}); err != nil {
		return 0, err
	}
	p.board.issue[t.ID] = iss.Number
	p.board.issueStatus[t.ID] = recorded
	p.board.issueReason[t.ID] = ""
	p.logf("kanban issue opened: %s (lane %s, %s)\n", iss.URL, t.ID, status)
	return iss.Number, nil
}

func (p *kanbanPass) relabel(ctx context.Context, t strategist.Task, num int, status string, sprint int) bool {
	upd := ghapi.IssueUpdateOptions{Labels: kanban.MergeLabels(p.labelsOf(ctx, num), t.Type, status), Milestone: milestoneNumber(ctx, p.Client, p.Repo, sprint)}
	if status == kanban.StatusDone {
		upd.State = "closed"
	}
	if err := p.Client.UpdateIssue(ctx, p.Repo, num, upd); err != nil {
		p.logf("kanban issue #%d not updated: %v\n", num, err)
		return false
	}
	return true
}

func (p *kanbanPass) closeSupersededLanes(ctx context.Context) error {
	b := &p.board
	for _, lane := range b.superseded {
		num := b.issue[lane]
		if num == 0 || b.issueStatus[lane] == kanban.StatusDone {
			continue
		}
		upd := ghapi.IssueUpdateOptions{State: "closed", Labels: kanban.MergeLabels(p.labelsOf(ctx, num), "", kanban.StatusDone)}
		if err := p.Client.UpdateIssue(ctx, p.Repo, num, upd); err != nil {
			p.logf("kanban issue #%d not closed for superseded lane %s: %v\n", num, lane, err)
			continue
		}
		detail := map[string]any{"repo": p.Repo, "number": num, "status": kanban.StatusDone}
		if _, err := p.Home.Append(p.Request, record.Event{Lane: lane, Type: kanban.EvLaneIssueSynced, Detail: detail}); err != nil {
			return err
		}
		b.issueStatus[lane] = kanban.StatusDone
	}
	return nil
}

func (p *kanbanPass) syncPullRequests(ctx context.Context) error {
	if p.Dir == "" {
		return nil
	}
	if _, err := os.Stat(filepath.Join(p.Dir, ".git")); err != nil {
		return nil
	}
	for _, mev := range p.board.mergedEvents {
		if err := p.publishMergedLane(ctx, mev); err != nil {
			return err
		}
	}
	for _, t := range p.tasks {
		if err := p.publishOpenLane(ctx, t); err != nil {
			return err
		}
	}
	return nil
}

func (p *kanbanPass) laneBranch(lane string) string { return "t12/" + p.Request + "/" + lane }

func (p *kanbanPass) git(ctx context.Context, args ...string) (string, error) {
	return runGit(ctx, p.GitEnv, p.Dir, args...)
}

func (p *kanbanPass) stagingOnOrigin(ctx context.Context) bool {
	_, err := p.git(ctx, "ls-remote", "--exit-code", "--heads", "origin", p.staging)
	return err == nil
}

func (p *kanbanPass) publishMergedLane(ctx context.Context, mev record.Event) error {
	b := &p.board
	lane := mev.Lane
	commit, _ := mev.Detail["commit"].(string)
	previous, _ := mev.Detail["previous"].(string)
	if b.prMerged[lane] || commit == "" {
		return nil
	}
	task, ok := p.taskByID[lane]
	if !ok {
		task = strategist.Task{ID: lane, Title: lane, Sprint: 1}
	}
	branch := p.laneBranch(lane)
	if !p.stagingOnOrigin(ctx) && previous != "" {
		if _, err := p.git(ctx, "push", "origin", previous+":refs/heads/"+p.staging); err != nil {
			return err
		}
	}
	if _, err := p.git(ctx, "push", "--force", "origin", commit+":refs/heads/"+branch); err != nil {
		return err
	}
	if b.pr[lane] == 0 {
		title, body := kanban.RenderLanePR(p.Request, task, p.change, b.issue[lane], p.reports, true)
		if err := p.openLanePR(ctx, lane, lanePR{Title: title, Body: body, Head: branch, Base: p.staging}, nil); err != nil {
			return err
		}
	}
	if _, err := p.git(ctx, "push", "origin", commit+":refs/heads/"+p.staging); err != nil {
		return err
	}
	if _, err := p.Home.Append(p.Request, record.Event{
		Lane: lane,
		Type: kanban.EvLanePRMerged,
		Detail: map[string]any{
			"repo":   p.Repo,
			"number": b.pr[lane],
			"head":   branch,
			"base":   p.staging,
			"commit": commit,
		},
	}); err != nil {
		return err
	}
	b.prMerged[lane] = true
	if n := b.issue[lane]; n > 0 {
		note := decisions.BotMarker + "\nMerged into `" + p.staging + "` as `" + shortSHA(commit) + "`"
		if b.pr[lane] > 0 {
			note += " (pull request #" + strconv.Itoa(b.pr[lane]) + ")"
		}
		_ = p.Client.CreateIssueComment(ctx, p.Repo, n, note+".")
	}
	return nil
}

func (p *kanbanPass) publishOpenLane(ctx context.Context, t strategist.Task) error {
	b := &p.board
	if b.prMerged[t.ID] || b.merged[t.ID] {
		return nil
	}
	branch := p.laneBranch(t.ID)
	if _, err := p.git(ctx, "rev-parse", "--verify", "refs/heads/"+branch); err != nil {
		return nil
	}
	cnt, err := p.git(ctx, "rev-list", "--count", p.staging+"..refs/heads/"+branch)
	if err != nil || cnt == "" || cnt == "0" {
		return nil
	}
	if !p.stagingOnOrigin(ctx) {
		_, _ = p.git(ctx, "push", "origin", "refs/heads/"+p.staging)
	}
	if _, err := p.git(ctx, "push", "--force", "origin", "refs/heads/"+branch); err != nil {
		return nil
	}
	status := kanban.DeriveLaneStatus(t.ID, p.events)
	draft := status != kanban.StatusInReview && status != kanban.StatusInQC
	title, body := kanban.RenderLanePR(p.Request, t, p.change, b.issue[t.ID], p.reports, false)
	if prNum := b.pr[t.ID]; prNum > 0 {
		_ = p.Client.UpdatePullRequest(ctx, p.Repo, prNum, "", body, "")
		return nil
	}
	return p.openLanePR(ctx, t.ID, lanePR{Title: title, Body: body, Head: branch, Base: p.staging, Draft: draft}, map[string]any{"draft": draft})
}

type lanePR struct {
	Title, Body, Head, Base string
	Draft                   bool
}

// openLanePR opens (or finds) the lane's pull request and records it; a pull request GitHub would not open
// is only logged, and the error returned is the failure to record it.
func (p *kanbanPass) openLanePR(ctx context.Context, lane string, want lanePR, extra map[string]any) error {
	pr, err := p.ensureLanePR(ctx, want)
	if err != nil {
		p.logf("lane PR not opened for lane %s: %v\n", lane, err)
		return nil
	}
	if pr.Number <= 0 {
		return nil
	}
	detail := map[string]any{"repo": p.Repo, "number": pr.Number, "url": pr.URL, "head": want.Head, "base": want.Base}
	for k, v := range extra {
		detail[k] = v
	}
	if _, err := p.Home.Append(p.Request, record.Event{Lane: lane, Type: kanban.EvLanePROpened, Detail: detail}); err != nil {
		return err
	}
	p.board.pr[lane] = pr.Number
	p.logf("lane PR opened: %s (lane %s -> %s)\n", pr.URL, lane, want.Base)
	return nil
}

func (s ghSync) ensureLanePR(ctx context.Context, want lanePR) (ghapi.PullRequest, error) {
	var err error
	for attempt := range lanePRAttempts {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ghapi.PullRequest{}, ctx.Err()
			case <-time.After(lanePRRetryDelay * time.Duration(attempt)):
			}
		}
		var pr ghapi.PullRequest
		if pr, err = s.openPR(ctx, want); err == nil {
			return pr, nil
		}
	}
	return ghapi.PullRequest{}, err
}

func (s ghSync) openPR(ctx context.Context, want lanePR) (ghapi.PullRequest, error) {
	pr, err := s.Client.CreatePullRequest(ctx, s.Repo, ghapi.PullRequestCreateOptions{
		Title: want.Title,
		Body:  want.Body,
		Head:  want.Head,
		Base:  want.Base,
		Draft: want.Draft,
	})
	if err == nil {
		return pr, nil
	}
	var gerr *ghcli.Error
	if errors.As(err, &gerr) && gerr.Kind == ghcli.KindInvalid {
		existing, lerr := s.Client.ListPullRequests(ctx, s.Repo, "open", want.Head, want.Base)
		if lerr == nil && len(existing) > 0 {
			_ = s.Client.UpdatePullRequest(ctx, s.Repo, existing[0].Number, want.Title, want.Body, "")
			return existing[0], nil
		}
	}
	return ghapi.PullRequest{}, err
}

func milestoneNumber(ctx context.Context, client *ghapi.Client, repoSlug string, sprint int) int {
	title := kanban.SprintMilestoneTitle(sprint)
	key := client.BaseURL + "\x00" + repoSlug + "\x00" + title
	if n, ok := kanbanMilestones.Load(key); ok {
		return n.(int)
	}
	ms, err := client.EnsureMilestone(ctx, repoSlug, title, "")
	if err != nil || ms.Number <= 0 {
		return 0
	}
	kanbanMilestones.Store(key, ms.Number)
	return ms.Number
}

func reasonHash(reason string) string {
	if reason == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(reason))
	return hex.EncodeToString(sum[:8])
}

func pausedComment(reason string) string {
	quoted := "> " + strings.ReplaceAll(strings.TrimSpace(reason), "\n", "\n> ")
	return decisions.BotMarker + "\nThis task is on hold until a person answers or tries it again.\n\n" + quoted
}

func shortSHA(sha string) string {
	return sha[:min(len(sha), 12)]
}
