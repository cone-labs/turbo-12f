package orchestrator

import (
	"slices"
	"strconv"

	"github.com/cone-labs/turbo-12f/internal/gitio"
	"github.com/cone-labs/turbo-12f/internal/record"
	"github.com/cone-labs/turbo-12f/internal/roles/strategist"
)

// ReopenLostLanes supersedes each lane the record calls merged whose merge commit is not in the staging branch, and
// queues a copy of it under a new id, so code that never reached the repository is built again.
func ReopenLostLanes(h record.Home, req, repo, staging string) (map[string]string, error) {
	events, err := h.Events(req)
	if err != nil {
		return nil, err
	}
	active, err := tasksFrom(events)
	if err != nil {
		return nil, err
	}
	commits := map[string]string{}
	for _, e := range events {
		if c, _ := e.Detail["commit"].(string); e.Type == record.EvMerged && e.Lane != "" && c != "" {
			commits[e.Lane] = c
		}
	}
	gone := map[string]bool{}
	for _, t := range active {
		if c, ok := commits[t.ID]; ok {
			if _, err := gitio.Run(repo, "merge-base", "--is-ancestor", c, staging); err != nil {
				gone[t.ID] = true
			}
		}
	}
	if len(gone) == 0 {
		return nil, nil
	}
	for grown := true; grown; {
		grown = false
		for _, t := range active {
			if !gone[t.ID] && slices.ContainsFunc(t.DependsOn, func(d string) bool { return gone[d] }) {
				gone[t.ID], grown = true, true
			}
		}
	}
	var lost []strategist.Task
	for _, t := range active {
		if gone[t.ID] {
			lost = append(lost, t)
		}
	}
	next := nextTaskNumberFrom(events)
	renamed := make(map[string]string, len(lost))
	for i, t := range lost {
		renamed[t.ID] = "t" + strconv.Itoa(next+i)
	}
	copies := make([]strategist.Task, len(lost))
	for i, t := range lost {
		c := t
		c.ID = renamed[t.ID]
		c.DependsOn = slices.Clone(t.DependsOn)
		for j, d := range c.DependsOn {
			if n, ok := renamed[d]; ok {
				c.DependsOn[j] = n
			}
		}
		if n, ok := renamed[t.Parent]; ok {
			c.Parent = n
		}
		copies[i] = c
	}
	ids := make([]string, len(lost))
	for i, t := range lost {
		ids[i] = t.ID
	}
	if err := SupersedeLanes(h, req, ids, "the lane's merge commit is not in "+staging+", so its code never reached the repository", ""); err != nil {
		return nil, err
	}
	return renamed, AppendTasks(h, req, copies)
}
