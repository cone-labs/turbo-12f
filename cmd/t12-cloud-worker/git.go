package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/cone-labs/turbo-12f/internal/cloud/cloudstate"
	"github.com/cone-labs/turbo-12f/internal/connections"
	"github.com/cone-labs/turbo-12f/internal/gitio"
	"github.com/cone-labs/turbo-12f/internal/project"
)

func makeAskPass(token string) (string, func(), error) {
	f, err := os.CreateTemp("", "t12-askpass-*")
	if err != nil {
		return "", nil, err
	}
	script := "#!/bin/sh\ncase \"$1\" in\n  *Username*) printf 'x-access-token\\n' ;;\n  *) printf '%s\\n' \"$T12_GH_TOKEN\" ;;\nesac\n"
	if _, err := f.WriteString(script); err != nil {
		_ = f.Close()
		_ = os.Remove(f.Name())
		return "", nil, err
	}
	if err := f.Chmod(0o700); err != nil {
		_ = f.Close()
		_ = os.Remove(f.Name())
		return "", nil, err
	}
	_ = f.Close()
	return f.Name(), func() { _ = os.Remove(f.Name()) }, nil
}

func (c workerConfig) gitEnv() []string {
	env := append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0",
		"GIT_ASKPASS="+c.AskPass,
		"T12_GH_TOKEN="+c.Token,
	)
	return env
}

var (
	gitTimeout   = 30 * time.Minute
	gitWaitDelay = 5 * time.Second
)

func runGit(ctx context.Context, env []string, dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, gitTimeout)
	defer cancel()
	cmd := gitio.Command(ctx, dir, env, args...)
	cmd.WaitDelay = gitWaitDelay
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	if err != nil {
		return out.String(), fmt.Errorf("git %s: %w\n%s", strings.Join(args, " "), err, strings.TrimSpace(out.String()))
	}
	return strings.TrimSpace(out.String()), nil
}

func accessRefused(out string) bool {
	return strings.Contains(out, "error: 403") || strings.Contains(out, "access to repository not granted") ||
		strings.Contains(out, "Repository not found") || (strings.Contains(out, "Permission to ") && strings.Contains(out, " denied"))
}

func (c workerConfig) repoAccessError(err error) error {
	if err == nil || !accessRefused(err.Error()) {
		return err
	}
	if c.SharedToken {
		return fmt.Errorf("the factory's own GitHub token cannot reach %s: give it access to that repository, then try again", c.Repository)
	}
	owner, _, _ := strings.Cut(c.Repository, "/")
	install := "the factory's GitHub App"
	if u := connections.GitHubAppInstallURL("", os.Getenv); u != "" {
		install += " (" + u + ")"
	}
	return fmt.Errorf("GitHub did not let the factory reach %s: install %s on %s with access to this repository, then try again", c.Repository, install, owner)
}

func (c workerConfig) prepareProjectRepo(ctx context.Context, prodDir string) error {
	if c.Repository == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(prodDir), 0o755); err != nil {
		return err
	}
	env := c.gitEnv()
	url := githubURL(c.Repository)
	if _, err := os.Stat(filepath.Join(prodDir, ".git")); os.IsNotExist(err) {
		if _, err := runGit(ctx, env, "", "clone", url, prodDir); err != nil {
			return c.repoAccessError(err)
		}
	} else {
		if _, err := runGit(ctx, env, prodDir, "fetch", "--all", "--prune"); err != nil {
			return c.repoAccessError(err)
		}
	}
	_, _ = runGit(ctx, env, prodDir, "config", "user.name", "t12-cloud-worker")
	_, _ = runGit(ctx, env, prodDir, "config", "user.email", "t12-cloud-worker@users.noreply.github.com")
	for _, branch := range []string{"main", "staging", "t12-staging"} {
		if _, err := runGit(ctx, env, prodDir, "rev-parse", "--verify", "refs/remotes/origin/"+branch); err == nil {
			_, _ = runGit(ctx, env, prodDir, "branch", "-f", branch, "refs/remotes/origin/"+branch)
		}
	}
	return nil
}

var sharedBranches = []string{"main", "master", "staging", "t12-staging"}

func (c workerConfig) pushProjectRepo(ctx context.Context, prodDir string) error {
	if c.Repository == "" || prodDir == "" {
		return nil
	}
	if _, err := os.Stat(filepath.Join(prodDir, ".git")); err != nil {
		return nil
	}
	env := c.gitEnv()
	var refs []string
	for _, b := range sharedBranches {
		if _, err := runGit(ctx, env, prodDir, "rev-parse", "--verify", "refs/heads/"+b); err == nil {
			refs = append(refs, "refs/heads/"+b)
		}
	}
	if out, err := runGit(ctx, env, prodDir, "for-each-ref", "--format=%(refname)", "refs/heads/t12/"); err == nil {
		for _, ref := range strings.Fields(out) {
			refs = append(refs, "+"+ref)
		}
	}
	if len(refs) == 0 {
		return nil
	}
	args := append([]string{"push", "origin"}, refs...)
	_, pushErr := runGit(ctx, env, prodDir, args...)
	if pushErr == nil {
		return nil
	}
	if _, err := runGit(ctx, env, prodDir, "fetch", "origin"); err != nil {
		return c.repoAccessError(errors.Join(pushErr, err))
	}
	for _, b := range sharedBranches {
		if err := reconcileSharedBranch(ctx, env, prodDir, b); err != nil {
			return err
		}
	}
	_, err := runGit(ctx, env, prodDir, args...)
	return c.repoAccessError(err)
}

func reconcileSharedBranch(ctx context.Context, env []string, prodDir, branch string) error {
	local, remote := "refs/heads/"+branch, "refs/remotes/origin/"+branch
	old, err := runGit(ctx, env, prodDir, "rev-parse", "--verify", "--quiet", local)
	if err != nil {
		return nil
	}
	if _, err := runGit(ctx, env, prodDir, "rev-parse", "--verify", "--quiet", remote); err != nil {
		return nil
	}
	if has, err := isAncestor(ctx, env, prodDir, remote, local); err != nil || has {
		return err
	}
	behind, err := isAncestor(ctx, env, prodDir, local, remote)
	if err != nil {
		return err
	}
	checkedOut := branchWorktree(ctx, env, prodDir, branch)
	if behind {
		if checkedOut != "" {
			_, err := runGit(ctx, env, checkedOut, "merge", "--ff-only", remote)
			return err
		}
		_, err := runGit(ctx, env, prodDir, "update-ref", local, remote, old)
		return err
	}
	dir := checkedOut
	if dir == "" {
		tmp, err := os.MkdirTemp("", "t12-reconcile-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmp)
		dir = filepath.Join(tmp, "wt")
		if _, err := runGit(ctx, env, prodDir, "worktree", "add", "--detach", dir, local); err != nil {
			return err
		}
		defer func() { _, _ = runGit(ctx, env, prodDir, "worktree", "remove", "--force", dir) }()
	}
	merge := []string{"-c", "user.name=t12-cloud-worker", "-c", "user.email=t12-cloud-worker@users.noreply.github.com",
		"merge", "--no-edit", "-m", "Merge origin/" + branch + " into " + branch, remote}
	if _, merr := runGit(ctx, env, dir, merge...); merr != nil {
		files, _ := runGit(ctx, env, dir, "diff", "--name-only", "--diff-filter=U")
		_, _ = runGit(ctx, env, dir, "merge", "--abort")
		if files = strings.Join(strings.Fields(files), ", "); files != "" {
			return fmt.Errorf("%s on GitHub moved and conflicts with the factory's merges: %s", branch, files)
		}
		return merr
	}
	if checkedOut != "" {
		return nil
	}
	merged, err := runGit(ctx, env, dir, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	_, err = runGit(ctx, env, prodDir, "update-ref", local, merged, old)
	return err
}

func isAncestor(ctx context.Context, env []string, dir, ancestor, descendant string) (bool, error) {
	_, err := runGit(ctx, env, dir, "merge-base", "--is-ancestor", ancestor, descendant)
	if err == nil {
		return true, nil
	}
	if exit := (*exec.ExitError)(nil); errors.As(err, &exit) && exit.ExitCode() == 1 {
		return false, nil
	}
	return false, err
}

func branchWorktree(ctx context.Context, env []string, dir, branch string) string {
	out, err := runGit(ctx, env, dir, "worktree", "list", "--porcelain")
	if err != nil {
		return ""
	}
	path := ""
	for _, line := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(line, "worktree "):
			path = strings.TrimPrefix(line, "worktree ")
		case line == "branch refs/heads/"+branch:
			return path
		}
	}
	return ""
}

func gitOutput(ctx context.Context, dir string, args ...string) []byte {
	out, _ := gitio.Command(ctx, dir, nil, args...).Output()
	return out
}

func (c workerConfig) snapshotProject(ctx context.Context, prodName, prodDir string) {
	if prodName == "" || prodDir == "" {
		return
	}
	staging := project.StagingBranchOf(prodDir)
	pj := gitOutput(ctx, prodDir, "show", staging+":"+project.ConfigPath)
	if len(pj) == 0 {
		pj = gitOutput(ctx, prodDir, "show", staging+":"+project.LegacyConfigPath)
	}
	pr := gitOutput(ctx, prodDir, "show", staging+":"+project.PreferencesPath)
	treeRaw := gitOutput(ctx, prodDir, "rev-parse", staging+"^{tree}")
	if len(pj) == 0 {
		pj, _ = os.ReadFile(project.ConfigPathIn(prodDir))
	}
	if len(pr) == 0 {
		pr, _ = os.ReadFile(filepath.Join(prodDir, project.PreferencesPath))
	}
	_ = c.State.WriteSnapshot(prodName, cloudstate.Snapshot{Config: pj, Preferences: pr, StagingTree: strings.TrimSpace(string(treeRaw))})
}

func (c workerConfig) pushMerged(ctx context.Context, prodDir string, pushed *string) error {
	if c.Repository == "" || prodDir == "" {
		return nil
	}
	if _, err := os.Stat(filepath.Join(prodDir, ".git")); err != nil {
		return nil
	}
	env := c.gitEnv()
	var refs, heads []string
	for _, b := range sharedBranches {
		if sha, err := runGit(ctx, env, prodDir, "rev-parse", "--verify", "refs/heads/"+b); err == nil {
			refs = append(refs, "refs/heads/"+b)
			heads = append(heads, b+"="+sha)
		}
	}
	state := strings.Join(heads, " ")
	if len(refs) == 0 || state == *pushed {
		return nil
	}
	if _, err := runGit(ctx, env, prodDir, append([]string{"push", "origin"}, refs...)...); err != nil {
		return err
	}
	*pushed = state
	return nil
}

func githubURL(repo string) string { return "https://github.com/" + repo + ".git" }
