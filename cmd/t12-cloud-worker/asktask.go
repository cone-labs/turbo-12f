package main

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	rolecontext "github.com/cone-labs/turbo-12f/internal/roles/context"

	"github.com/cone-labs/turbo-12f/internal/cloud/cloudstate"
	"github.com/cone-labs/turbo-12f/internal/credhome"
	"github.com/cone-labs/turbo-12f/internal/project"
	"github.com/cone-labs/turbo-12f/internal/record"
)

func (c workerConfig) loadAskTask() (cloudstate.AskTask, error) {
	task, ok, err := c.State.LoadTask(c.JobKey)
	if err != nil {
		return cloudstate.AskTask{}, err
	}
	if !ok {
		return cloudstate.AskTask{}, fmt.Errorf("missing cloud ask task %s", c.JobKey)
	}
	return task, nil
}

func (c workerConfig) stageImages(task cloudstate.AskTask) ([]string, error) {
	if len(task.Images) == 0 {
		return nil, nil
	}
	got, err := c.State.ReadImages(c.JobKey, task.Images)
	if err != nil {
		return nil, err
	}
	paths := make([]string, 0, len(task.Images))
	for _, rel := range task.Images {
		dst := filepath.Join(c.HomeDir, "cloud", "tasks", filepath.Base(c.JobKey)+"-images", filepath.FromSlash(strings.TrimPrefix(rel, "images/")))
		if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
			return nil, err
		}
		if err := os.WriteFile(dst, got[rel], 0o600); err != nil {
			return nil, err
		}
		paths = append(paths, dst)
	}
	return paths, nil
}

func (c workerConfig) buildContextOptions(task cloudstate.AskTask, prodDir string) (rolecontext.Options, error) {
	rm := project.HostRoleModel()
	if accessAgent, ok := c.agentSetting(); ok {
		rm = accessAgent
	}
	if task.Agent != nil && task.Agent.Harness != "" {
		if task.Agent.Harness != rm.Harness {
			rm = *task.Agent
		} else {
			if task.Agent.Model != "" {
				rm.Model = task.Agent.Model
			}
			if task.Agent.Thinking != "" {
				rm.Thinking = task.Agent.Thinking
			}
		}
	}
	rm = project.NormalizeRoleModel(rm)
	realHome := credhome.Dir()
	imgs, err := c.stageImages(task)
	if err != nil {
		return rolecontext.Options{}, err
	}
	opts := rolecontext.Options{
		Harness:       rm.Harness,
		Model:         rm.Model,
		Thinking:      rm.Thinking,
		ProjectType:   task.ProjectType,
		Repository:    task.Repository,
		DefaultBranch: task.DefaultBranch,
		Issues:        task.Issues,
		MaxIssues:     task.MaxIssues,
		Person:        task.By,
		Progress:      c.Progress,
		Images:        imgs,
		RedrawMock:    task.RedrawMock,
		Designer:      true,
		Mode:          rolecontext.Mode(task.Mode),
		RealHome:      realHome,
		Environ:       c.workerEnv(),
	}
	if prodDir != "" {
		if _, err := project.StagingConfig(prodDir); err == nil {
			opts.ProjectDir = prodDir
		}
	}
	return opts, nil
}

func conversationRepo(home record.Home, conv rolecontext.Conversation, task cloudstate.AskTask, prodDir, repo string) (string, string) {
	if conv.ProjectDir != "" {
		prodDir = conv.ProjectDir
	}
	repo = cmp.Or(conv.Repository, task.Repository, repo)
	name := cmp.Or(conv.Project, task.Project)
	if name == "" {
		return prodDir, repo
	}
	if cp, ok, err := home.FindProjectByName(name); err == nil && ok {
		repo = cmp.Or(repo, cp.Repository)
		if prodDir == "" {
			prodDir = cmp.Or(cp.RepoDir, record.ProjectDir(home.Dir, name))
		}
	}
	return prodDir, repo
}
