package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/cone-labs/turbo-12f/internal/approvals"
	"github.com/cone-labs/turbo-12f/internal/project"
	"github.com/cone-labs/turbo-12f/internal/uistate"
)

func filterWorkerEnv(environ []string, homeDir, askPass, ghToken string, rm *project.RoleModel, autonomy string) []string {
	dropExact := map[string]bool{
		"SSH_CONNECTION":      true,
		"SSH_CLIENT":          true,
		"SSH_TTY":             true,
		"GIT_TERMINAL_PROMPT": true,
		"GIT_ASKPASS":         true,
		"T12_GH_TOKEN":        true,
		"T12_HOME":            true,
		"T12_UI_PROGRESS":     true,
	}
	if autonomy != "" {
		dropExact["T12_AUTONOMY"] = true
	}
	if rm != nil && rm.Harness != "" {
		dropExact["T12_HARNESS"] = true
		if rm.Model != "" {
			dropExact["T12_MODEL"] = true
		}
		if rm.Thinking != "" {
			dropExact["T12_THINKING"] = true
		}
	}
	out := make([]string, 0, len(environ)+8)
	for _, kv := range environ {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || dropExact[k] {
			continue
		}
		if (k == "GEMINI_API_KEY" || k == "ANTHROPIC_API_KEY") && strings.TrimSpace(v) == "" {
			continue
		}
		out = append(out, kv)
	}
	out = append(out, "GIT_TERMINAL_PROMPT=0", "T12_HOME="+homeDir, "T12_UI_PROGRESS=1")
	if askPass != "" {
		out = append(out, "GIT_ASKPASS="+askPass, "T12_GH_TOKEN="+ghToken)
	}
	if autonomy != "" {
		out = append(out, "T12_AUTONOMY="+autonomy)
	}
	if rm != nil && rm.Harness != "" {
		out = append(out, "T12_HARNESS="+rm.Harness)
		if rm.Model != "" {
			out = append(out, "T12_MODEL="+rm.Model)
		}
		if rm.Thinking != "" {
			out = append(out, "T12_THINKING="+rm.Thinking)
		}
	}
	return out
}

func (c workerConfig) approvalMode() string {
	mode, err := approvals.ReadMode(c.State.Home)
	if err != nil {
		return ""
	}
	return string(mode.Mode)
}

func (c workerConfig) agentSetting() (project.RoleModel, bool) {
	raw, ok, err := uistate.Open(c.State.Home.DB).Agent(context.Background())
	if err != nil || !ok {
		return project.RoleModel{}, false
	}
	var rm project.RoleModel
	if json.Unmarshal(raw, &rm) != nil || rm.Harness == "" {
		return project.RoleModel{}, false
	}
	if c.Creds.Email != "" {
		rm = c.Creds.AgentFor(rm)
	}
	return rm, true
}

func (c workerConfig) workerEnv() []string {
	var rmPtr *project.RoleModel
	if rm, ok := c.agentSetting(); ok {
		rmPtr = &rm
	}
	return filterWorkerEnv(os.Environ(), c.HomeDir, c.AskPass, c.Token, rmPtr, c.approvalMode())
}

func (c workerConfig) runT12(tail *rollingTail, args ...string) error {
	cmd := exec.Command(c.T12Bin, args...)
	cmd.Env = c.workerEnv()
	cmd.Stdout = io.MultiWriter(os.Stdout, tail.stream())
	cmd.Stderr = io.MultiWriter(os.Stderr, tail.stream())
	err := cmd.Run()
	tail.finish()
	return err
}

func (c workerConfig) runT12Live(ctx context.Context, tail *rollingTail, sync ghSync, args ...string) error {
	if !sync.enabled() {
		return c.runT12(tail, args...)
	}
	ctx, stop := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		tick := time.NewTicker(kanbanSyncInterval)
		defer tick.Stop()
		var lastWarning, pushed, pushWarning string
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				if err := c.pushMerged(ctx, sync.Dir, &pushed); err != nil && ctx.Err() == nil && err.Error() != pushWarning {
					pushWarning = err.Error()
					_, _ = fmt.Fprintf(tail, "push of merged parts failed, will try again: %v\n", err)
				}
				live := sync
				live.Staging, live.Tail = project.StagingBranchOf(sync.Dir), tail
				err := live.syncIssues(ctx)
				if err != nil && ctx.Err() == nil && err.Error() != lastWarning {
					lastWarning = err.Error()
					_, _ = fmt.Fprintf(tail, "kanban sync warning: %v\n", err)
				}
			}
		}
	}()
	err := c.runT12(tail, args...)
	stop()
	<-done
	return err
}
