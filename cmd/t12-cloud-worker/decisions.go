package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/cone-labs/turbo-12f/internal/cloud/decisions"
	"github.com/cone-labs/turbo-12f/internal/cloud/ghapi"
	"github.com/cone-labs/turbo-12f/internal/cloud/issuelink"
	"github.com/cone-labs/turbo-12f/internal/cloud/kanban"
	"github.com/cone-labs/turbo-12f/internal/project"
	"github.com/cone-labs/turbo-12f/internal/record"
)

func resolveDecisionAssignees(prodDir string) []string {
	if prodDir != "" {
		if cfg, err := project.StagingConfig(prodDir); err == nil && len(cfg.Preferences.Decisions.Assignees) > 0 {
			return decisions.ParseAssignees(strings.Join(cfg.Preferences.Decisions.Assignees, ","))
		}
	}
	return decisions.ParseAssignees(os.Getenv("T12_DECISION_ASSIGNEES"))
}

func (s ghSync) syncNeedDecisions(ctx context.Context) (int, error) {
	if !s.enabled() {
		return 0, nil
	}
	events, err := s.Home.Events(s.Request)
	if err != nil {
		return 0, err
	}
	pending := decisions.PendingQuestions(s.Request, events)
	asked := slices.ContainsFunc(events, func(ev record.Event) bool { return ev.Type == decisions.EvDecisionIssueOpened })
	if len(pending) == 0 && !asked {
		return 0, nil
	}
	open, err := s.Client.ListBoardIssues(ctx, s.Repo, "open")
	if err != nil {
		return 0, err
	}
	assignees := resolveDecisionAssignees(s.Dir)
	waiting := 0
	for _, q := range pending {
		if err := s.openQuestion(ctx, q, open, assignees); err != nil {
			return waiting, err
		}
		waiting++
	}
	if waiting > 0 {
		if events, err = s.Home.Events(s.Request); err != nil {
			return waiting, err
		}
	}
	return waiting, s.closeAnswered(ctx, open, events)
}

func (s ghSync) openQuestion(ctx context.Context, q decisions.PendingQuestion, open []ghapi.BoardIssue, assignees []string) error {
	title, body := decisions.FormatIssue(decisions.Metadata{
		RequestID:   s.Request,
		Lane:        q.Lane,
		Step:        q.Step,
		QuestionSeq: q.QuestionSeq,
	}, q.TaskTitle, q.Role, q.Question, q.Options, q.Recommended)
	var num int
	var ref, url string
	if cur, ok := openDecisionIssue(open, s.Request, q.Lane); ok {
		if !decisions.SameQuestion(cur.Body, body) {
			if err := s.Client.UpdateIssue(ctx, s.Repo, cur.Number, ghapi.IssueUpdateOptions{Title: title, Body: body}); err != nil {
				return err
			}
			_ = s.Client.CreateIssueComment(ctx, s.Repo, cur.Number, decisions.BotMarker+"\nThe task asked again with a different question; this issue now carries it.")
		}
		num, ref, url, title = cur.Number, cur.Ref, cur.URL, cmp.Or(title, cur.Title)
	} else {
		iss, err := s.Client.CreateIssueWithOptions(ctx, s.Repo, ghapi.IssueCreateOptions{
			Title:     title,
			Body:      body,
			Labels:    []string{decisions.LabelNeedDecision},
			Assignees: assignees,
		})
		if err != nil {
			return err
		}
		num, ref, url, title = iss.Number, iss.Ref, iss.URL, iss.Title
		s.logf("need-decision issue opened: %s (lane %s)\n", iss.URL, q.Lane)
	}
	_, err := s.Home.Append(s.Request, record.Event{
		Lane: q.Lane,
		Step: q.Step,
		Type: decisions.EvDecisionIssueOpened,
		Detail: map[string]any{
			"repo":         s.Repo,
			"number":       num,
			"ref":          ref,
			"url":          url,
			"title":        title,
			"question_seq": q.QuestionSeq,
			"assignees":    assignees,
		},
	})
	return err
}

func (s ghSync) closeAnswered(ctx context.Context, open []ghapi.BoardIssue, events []record.Event) error {
	keep := map[int]bool{}
	for _, iss := range decisions.OpenDecisionIssues(s.Request, events) {
		keep[iss.Number] = true
	}
	for _, iss := range open {
		meta, ok := decisions.ParseMetadata(iss.Body)
		if !ok || meta.RequestID != s.Request || keep[iss.Number] {
			continue
		}
		_ = s.Client.CreateIssueComment(ctx, s.Repo, iss.Number, decisions.BotMarker+"\nClosing this: the question was answered, or the task moved on.")
		if err := s.Client.CloseIssue(ctx, s.Repo, iss.Number); err != nil {
			return err
		}
		s.logf("need-decision issue closed: %s (lane %s)\n", iss.URL, meta.Lane)
	}
	return nil
}

func openDecisionIssue(open []ghapi.BoardIssue, reqID, lane string) (ghapi.BoardIssue, bool) {
	var best ghapi.BoardIssue
	for _, iss := range open {
		if meta, ok := decisions.ParseMetadata(iss.Body); ok && meta.RequestID == reqID && meta.Lane == lane && iss.Number > best.Number {
			best = iss
		}
	}
	return best, best.Number > 0
}

type deliveredWork struct {
	Requests []string
	Branch   string
	Commit   string
}

func (s ghSync) closeDelivered(ctx context.Context, work deliveredWork) error {
	if s.Client == nil || s.Repo == "" {
		return nil
	}
	delivered, numbers, prURL, err := s.deliveredRequests(work.Requests)
	if err != nil || len(delivered) == 0 {
		return err
	}
	open, err := s.Client.ListBoardIssues(ctx, s.Repo, "open")
	if err != nil {
		return err
	}
	note := decisions.BotMarker + "\nDelivered: this work is released to `" + work.Branch + "`"
	if prURL != "" {
		note += " in " + prURL
	}
	if work.Commit != "" {
		note += " (commit `" + work.Commit + "`)"
	}
	note += "."
	var firstErr error
	for _, iss := range open {
		if !numbers[iss.Number] && !slices.ContainsFunc(delivered, func(req string) bool { return kanban.OwnsIssue(iss.Body, req) }) {
			continue
		}
		_ = s.Client.CreateIssueComment(ctx, s.Repo, iss.Number, note)
		upd := ghapi.IssueUpdateOptions{State: "closed"}
		if slices.ContainsFunc(iss.Labels, func(l string) bool { return strings.HasPrefix(l, "status:") }) {
			upd.Labels = kanban.MergeLabels(iss.Labels, "", kanban.StatusDone)
		}
		if err := s.Client.UpdateIssue(ctx, s.Repo, iss.Number, upd); err != nil {
			firstErr = errors.Join(firstErr, fmt.Errorf("issue #%d: %w", iss.Number, err))
			continue
		}
		s.logf("delivered issue closed: %s\n", iss.URL)
	}
	return firstErr
}

func (s ghSync) deliveredRequests(reqs []string) (delivered []string, numbers map[int]bool, prURL string, err error) {
	numbers = map[int]bool{}
	for _, req := range reqs {
		events, err := s.Home.Events(req)
		if err != nil {
			return nil, nil, "", err
		}
		if !slices.ContainsFunc(events, func(ev record.Event) bool { return ev.Type == record.EvDelivered }) {
			continue
		}
		delivered = append(delivered, req)
		for _, n := range issuelink.Numbers(events) {
			numbers[n] = true
		}
		for _, ev := range events {
			if u, _ := ev.Detail["url"].(string); ev.Type == record.EvReleasePR && u != "" {
				prURL = u
			}
		}
	}
	return delivered, numbers, prURL, nil
}

func actionPollDecisions(ctx context.Context, e *actionEnv) error {
	reqIDs := []string{e.cfg.RequestID}
	if e.cfg.RequestID == "" {
		var err error
		if reqIDs, err = e.home.Requests(); err != nil {
			return err
		}
	}
	var pushErr error
	for _, reqID := range reqIDs {
		perr, err := e.resumeAnswered(ctx, reqID)
		if err != nil {
			return err
		}
		pushErr = errors.Join(pushErr, perr)
	}
	return pushErr
}

type decisionReply struct {
	ref, repo string
	number    int
	author    string
	resolved  string
}

func (e *actionEnv) resumeAnswered(ctx context.Context, reqID string) (pushErr, err error) {
	events, err := e.home.Events(reqID)
	if err != nil {
		return nil, nil
	}
	open := decisions.OpenDecisionIssues(reqID, events)
	if len(open) == 0 {
		return nil, nil
	}
	prodDir, prodName, repoSlug := resolveFromBound(e.home, reqID, e.cfg.Project, e.cfg.Repository)
	for _, iss := range open {
		reply, ok := e.humanReply(ctx, iss, repoSlug)
		if !ok {
			continue
		}
		if err := e.recordDecision(ctx, reqID, iss, reply); err != nil {
			return pushErr, err
		}
		target := buildTarget{Request: reqID, Project: prodName, Repo: cmp.Or(repoSlug, iss.Repo), Dir: prodDir}
		if target.Dir != "" && target.Repo != "" {
			e.cfg.Repository = target.Repo
			if err := e.cfg.prepareProjectRepo(ctx, target.Dir); err != nil {
				return pushErr, err
			}
		}
		res := e.runAndPublish(ctx, target, "run", "--home", e.cfg.HomeDir, "--conversation", reqID, "--lane", iss.Lane, "--answer", reply.resolved, "--by", "github:"+reply.author)
		pushErr = errors.Join(pushErr, res.pushErr)
		if res.runErr != nil && res.waiting == 0 {
			return pushErr, res.runErr
		}
	}
	return pushErr, nil
}

func (e *actionEnv) humanReply(ctx context.Context, iss decisions.OpenIssue, repoSlug string) (decisionReply, bool) {
	ref := iss.Ref
	if ref == "" && iss.Repo != "" && iss.Number > 0 {
		ref = fmt.Sprintf("%s#%d", iss.Repo, iss.Number)
	}
	if ref == "" {
		return decisionReply{}, false
	}
	live, err := e.cfg.gh().ReadIssue(ctx, ref)
	if err != nil {
		e.logf("poll-decisions: read %s: %v\n", ref, err)
		return decisionReply{}, false
	}
	for _, cm := range live.Comments {
		if decisions.IsHumanReply(cm.Author, "", cm.Body) {
			return decisionReply{
				ref:      ref,
				repo:     cmp.Or(iss.Repo, live.Repo, repoSlug),
				number:   live.Number,
				author:   cm.Author,
				resolved: decisions.ResolveReply(live.Body, cm.Body),
			}, true
		}
	}
	return decisionReply{}, false
}

func (e *actionEnv) recordDecision(ctx context.Context, reqID string, iss decisions.OpenIssue, reply decisionReply) error {
	client := e.cfg.gh()
	ack := fmt.Sprintf("%s\nRecorded decision from @%s and resuming lane `%s`.", decisions.BotMarker, reply.author, iss.Lane)
	_ = client.CreateIssueComment(ctx, reply.repo, reply.number, ack)
	_ = client.CloseIssue(ctx, reply.repo, reply.number)
	_, err := e.home.Append(reqID, record.Event{
		Lane: iss.Lane,
		Step: iss.Step,
		Type: decisions.EvDecisionIssueResolved,
		Detail: map[string]any{
			"ref":          reply.ref,
			"number":       reply.number,
			"question_seq": iss.QuestionSeq,
			"by":           "github:" + reply.author,
			"answer":       reply.resolved,
		},
	})
	return err
}
