package unit

import (
	"bytes"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/cone-labs/turbo-12f/internal/cli"
	"github.com/cone-labs/turbo-12f/internal/gitio"
	"github.com/cone-labs/turbo-12f/internal/record"
	"github.com/cone-labs/turbo-12f/internal/runner"
)

const (
	verifySkillFile = ".claude/skills/verify/SKILL.md"
	verifySkillText = "---\nname: verify\ndescription: Drive the app.\n---\n"
)

type fakeGit struct {
	mu           sync.Mutex
	repos        map[string][]string
	files        map[string]string
	folders      map[string]bool
	refs         map[string]string
	commitFiles  map[string]map[string]string
	isDirty      bool
	hasNoHistory bool
	workDiff     string
	worktrees    map[string]string
	deleted      []string
	removed      []string
	checkouts    []string
	unchecked    int
	fileReads    []string
	skip         func(string) bool
}

func newFakeGit(repo string, branches ...string) *fakeGit {
	g := &fakeGit{repos: map[string][]string{}, files: map[string]string{verifySkillFile: verifySkillText}, folders: map[string]bool{},
		refs: map[string]string{}, commitFiles: map[string]map[string]string{}, worktrees: map[string]string{}}
	if repo != "" {
		g.repos[repo] = branches
	}
	return g
}

func (g *fakeGit) addRepo(dir string, branches ...string) { g.repos[dir] = branches }

func (g *fakeGit) IsRepo(dir string) bool { _, ok := g.repos[dir]; return ok }

func (g *fakeGit) RevParse(dir, ref string) (string, error) {
	if commit, ok := g.refs[ref]; ok {
		return commit, nil
	}
	for _, branch := range g.repos[dir] {
		if ref == branch || ref == "refs/heads/"+branch {
			return strings.Repeat("a", 40), nil
		}
	}
	return "", fmt.Errorf("unknown ref %s", ref)
}

func (g *fakeGit) IsClean(string) (bool, error)      { return !g.isDirty, nil }
func (g *fakeGit) SharesHistory(_, _, _ string) bool { return !g.hasNoHistory }
func (g *fakeGit) BranchExists(dir, branch string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return slices.Contains(g.repos[dir], branch)
}

func (g *fakeGit) FileAt(_, commit, path string) ([]byte, error) {
	g.mu.Lock()
	g.fileReads = append(g.fileReads, commit)
	g.mu.Unlock()
	if g.folders[path] {
		return nil, fmt.Errorf("%s at aaaaaaaaaaaa is a tree, not a file", path)
	}
	files := g.files
	if byCommit, ok := g.commitFiles[commit]; ok {
		files = byCommit
	}
	text, ok := files[path]
	if !ok {
		return nil, nil
	}
	return []byte(text), nil
}

func (g *fakeGit) Files(_, commit, prefix string) ([]string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	files := g.files
	if byCommit, ok := g.commitFiles[commit]; ok {
		files = byCommit
	}
	var found []string
	for path := range files {
		if prefix == "." || strings.HasPrefix(path, prefix+"/") {
			found = append(found, path)
		}
	}
	return found, nil
}

func (g *fakeGit) CurrentBranch(dir string) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if branch, ok := g.worktrees[dir]; ok {
		return branch, nil
	}
	return "", fmt.Errorf("no worktree at %s", dir)
}

func (g *fakeGit) AddWorktree(dir, path, branch, _ string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.worktrees[path] = branch
	g.repos[dir] = append(g.repos[dir], branch)
	g.repos[path] = []string{branch}
	return os.MkdirAll(path, 0o755)
}

func (g *fakeGit) RemoveWorktreeForce(_, path string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.worktrees, path)
	delete(g.repos, path)
	g.removed = append(g.removed, path)
	return os.RemoveAll(path)
}

func (g *fakeGit) DeleteBranch(dir, branch string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.deleted = append(g.deleted, branch)
	var kept []string
	for _, b := range g.repos[dir] {
		if b != branch {
			kept = append(kept, b)
		}
	}
	g.repos[dir] = kept
	return nil
}

func (g *fakeGit) DetachedCheckout(_, path, _ string) (func(), error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.checkouts = append(g.checkouts, path)
	return func() {
		g.mu.Lock()
		defer g.mu.Unlock()
		g.unchecked++
	}, nil
}

func (g *fakeGit) WorkDiff(_, _ string, skip func(string) bool) (string, error) {
	g.skip = skip
	return g.workDiff, nil
}

var _ gitio.Git = (*fakeGit)(nil)

type fakeHost struct {
	env         map[string]string
	os          string
	mac         int
	hasLandlock bool
	usesDocker  bool
	images      map[string]bool
}

func (h fakeHost) Getenv(key string) string { return h.env[key] }
func (h fakeHost) GOOS() string {
	if h.os == "" {
		return "linux"
	}
	return h.os
}
func (h fakeHost) MacOSMajor() (int, error)         { return h.mac, nil }
func (h fakeHost) LandlockAvailable() bool          { return h.hasLandlock }
func (h fakeHost) DockerAvailable() bool            { return h.usesDocker }
func (h fakeHost) DockerImagePresent(i string) bool { return h.images[i] }

type fakeTiers struct {
	mu       sync.Mutex
	duration map[string]float64
	exit     map[string]int
	timedOut map[string]bool
	build    *runner.Observation
	runs     []runner.TierSpec
}

func (f *fakeTiers) RunTier(spec runner.TierSpec) (runner.TierResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.runs = append(f.runs, spec)
	var result runner.TierResult
	if len(spec.BuildCommand) > 0 {
		b := runner.Observation{Argv: spec.BuildCommand, Sandbox: "none"}
		if f.build != nil {
			b = *f.build
		}
		result.Build = &b
		if result.BuildFailed() {
			return result, nil
		}
	}
	result.Test = runner.Observation{Argv: spec.Command, ExitCode: f.exit[spec.Tier],
		DurationS: f.duration[spec.Tier], TimedOut: f.timedOut[spec.Tier], Sandbox: "none"}
	return result, nil
}

func t12(h record.Home, git gitio.Git, args ...string) (int, string, string) {
	return t12deps(cli.Deps{Git: git, DB: h.DB}, args...)
}

func t12deps(deps cli.Deps, args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := cli.Main(args, &out, &errOut, deps)
	return code, out.String(), errOut.String()
}
