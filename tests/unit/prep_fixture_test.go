package unit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/cli"
	"github.com/huyle-gradion/turbo-12f/internal/model"
	"github.com/huyle-gradion/turbo-12f/internal/profile"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/record/recordtest"
	"github.com/huyle-gradion/turbo-12f/internal/tdd"
)

type prepEnv struct {
	t        *testing.T
	repo     string
	h        record.Home
	home     string
	taskPath string
	git      *fakeGit
	tiers    *fakeTiers
	host     fakeHost
	profile  map[string]any
	task     map[string]any
	tree     *world
}

func newPrep(t *testing.T) *prepEnv {
	t.Helper()
	root := t.TempDir()
	h := recordtest.New(t)
	e := &prepEnv{t: t, repo: filepath.Join(root, "repo"), h: h, home: h.Dir, taskPath: filepath.Join(root, "task.json")}
	e.git = newFakeGit(e.repo, "main")
	e.tree = newBaseWorld(map[string]string{"app.py": "def greet():\n    return 'Hello!'\n"})
	e.tiers = &fakeTiers{duration: map[string]float64{"unit": 0.2}, exit: map[string]int{}, timedOut: map[string]bool{}}
	e.host = fakeHost{landlock: true}
	e.task = map[string]any{
		"id": "demo-1", "title": "Add greet()", "base": "main",
		"acceptance_criteria": []any{"greet('Ana') returns 'Hello, Ana!'"},
		"static":              []any{map[string]any{"name": "unit", "command": []any{"true"}}},
	}
	e.setProfile(nil)
	if code, _, stderr := t12deps(e.deps(), "init", "--repo", e.repo, "--home", e.home); code != 0 {
		t.Fatalf("init exited %d: %s", code, stderr)
	}
	return e
}

func (e *prepEnv) deps() cli.Deps {
	return cli.Deps{DB: e.h.DB, Git: e.git, Host: e.host, Tiers: e.tiers, Trees: func(string) tdd.Repo { return e.tree }}
}

func newBaseWorld(files map[string]string) *world {
	w := newWorld(files)
	base := strings.Repeat("a", 40)
	w.commits[base] = w.commits[w.head]
	delete(w.commits, w.head)
	w.head, w.base = base, base
	return w
}

func (e *prepEnv) setProfile(over map[string]any) {
	e.t.Helper()
	e.profile = map[string]any{"version": 3, "tiers": map[string]any{
		"unit": map[string]any{"command": []any{"go", "test", "./tests/unit/..."}, "globs": []any{"tests/unit/**"}}}}
	for k, v := range over {
		if v == nil {
			delete(e.profile, k)
		} else {
			e.profile[k] = v
		}
	}
	e.git.files[profile.Path] = prepJSON(e.t, e.profile)
	e.commitVerifySkills()
}

func (e *prepEnv) commitVerifySkills() {
	e.t.Helper()
	prof, err := profile.Parse([]byte(e.git.files[profile.Path]))
	if err != nil {
		return
	}
	for _, name := range prof.ProjectNames() {
		if pr := prof.Projects[name]; len(pr.Tiers) > 0 {
			e.git.files[prof.VerifySkillDir(pr.Paths)+"/SKILL.md"] = verifySkillText
		}
	}
}

func (e *prepEnv) noProfile() { delete(e.git.files, profile.Path) }

func (e *prepEnv) setTask(over map[string]any) {
	for k, v := range over {
		if v == nil {
			delete(e.task, k)
		} else {
			e.task[k] = v
		}
	}
}

func prepJSON(t *testing.T, v any) string {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func (e *prepEnv) prepare(extra ...string) (int, string, string) {
	e.t.Helper()
	if err := os.WriteFile(e.taskPath, []byte(prepJSON(e.t, e.task)), 0o600); err != nil {
		e.t.Fatal(err)
	}
	return t12deps(e.deps(), append([]string{"prepare", "--home", e.home, "--task", e.taskPath}, extra...)...)
}

func (e *prepEnv) mustPrepare(extra ...string) string {
	e.t.Helper()
	code, out, stderr := e.prepare(extra...)
	if code != 0 {
		e.t.Fatalf("prepare exited %d: %s", code, stderr)
	}
	return out
}

func (e *prepEnv) refuses(want string, extra ...string) {
	e.t.Helper()
	code, out, stderr := e.prepare(extra...)
	if code != 1 || !strings.Contains(stderr, want) {
		e.t.Fatalf("prepare exited %d (stdout %q), stderr %q; want exit 1 naming %q", code, out, stderr, want)
	}
}

func (e *prepEnv) run(id string) model.Run {
	e.t.Helper()
	run, err := model.ReadRun(e.h, id)
	if err != nil {
		e.t.Fatal(err)
	}
	return run
}

func (e *prepEnv) hasRun(id string) bool {
	ok, err := model.RunExists(e.h, id)
	if err != nil {
		e.t.Fatal(err)
	}
	return ok
}

func (e *prepEnv) setPhase(id, phase string) {
	e.t.Helper()
	run := e.run(id)
	run["phase"] = phase
	if err := model.SaveRun(e.h, run); err != nil {
		e.t.Fatal(err)
	}
}

func (e *prepEnv) archives() []string {
	e.t.Helper()
	names, err := model.RunNames(e.h, true)
	if err != nil {
		e.t.Fatal(err)
	}
	var found []string
	for _, name := range names {
		if strings.Contains(name, ".superseded-") {
			found = append(found, name)
		}
	}
	return found
}

func (e *prepEnv) untouched(id string) {
	e.t.Helper()
	if len(e.git.worktrees) != 0 || len(e.git.removed) != 0 || len(e.git.deleted) != 0 {
		e.t.Errorf("git was changed: worktrees %v, removed %v, deleted branches %v", e.git.worktrees, e.git.removed, e.git.deleted)
	}
	if e.hasRun(id) {
		e.t.Errorf("a run record for %s exists", id)
	}
}

func prepStrings(v any) []string {
	list, _ := v.([]any)
	out := make([]string, len(list))
	for i, item := range list {
		out[i], _ = item.(string)
	}
	return out
}

func prepSaveRaw(t *testing.T, e *prepEnv, id string, rec map[string]any) {
	t.Helper()
	if err := model.SaveRun(e.h, rec); err != nil {
		t.Fatal(err)
	}
}
