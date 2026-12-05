package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/cli"
	"github.com/huyle-gradion/turbo-12f/internal/gitio"
	"github.com/huyle-gradion/turbo-12f/internal/model"
	"github.com/huyle-gradion/turbo-12f/internal/profile"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/record/recordtest"
	"github.com/huyle-gradion/turbo-12f/internal/store"
	"github.com/huyle-gradion/turbo-12f/internal/tdd"
)

const (
	baseCommit  = "b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1b1"
	trunkCommit = "c2c2c2c2c2c2c2c2c2c2c2c2c2c2c2c2c2c2c2c2"
)

type fakeGit struct {
	gitio.Git
	files map[string]string
}

func (g fakeGit) IsClean(string) (bool, error) { return true, nil }

func (g fakeGit) RevParse(_, ref string) (string, error) {
	if ref == "refs/heads/main" {
		return trunkCommit, nil
	}
	return baseCommit, nil
}

func (g fakeGit) SharesHistory(_, _, _ string) bool { return true }

func (g fakeGit) FileAt(_, commit, path string) ([]byte, error) {
	text, ok := g.files[commit+":"+path]
	if !ok {
		return nil, nil
	}
	return []byte(text), nil
}

type fakeTree struct {
	tdd.Repo
	files map[string]string
}

func (t fakeTree) TrackedFiles() ([]string, error) { return nil, nil }

func (t fakeTree) ChangedPaths(string, string) ([]string, error) { return nil, nil }

func (t fakeTree) BlobMap(commit string, keep func(string) bool) (map[string]string, error) {
	out := map[string]string{}
	for key := range t.files {
		if path, ok := strings.CutPrefix(key, commit+":"); ok && keep(path) {
			out[path] = "blob"
		}
	}
	return out, nil
}

type world struct {
	t    *testing.T
	h    record.Home
	git  fakeGit
	run  model.Run
	deps cli.Deps
}

func profileDoc(extra string) string {
	doc := `{"version": 3, "tiers": {"unit": {"command": ["go", "test", "./..."], "globs": ["**/*_test.go"]}}`
	if extra != "" {
		doc += ", " + extra
	}
	return doc + "}"
}

const taskDoc = `{"id": "demo-1", "title": "Add greet()", "acceptance_criteria": ["greet returns Hello"],
 "base": "main", "static": [{"name": "unit", "command": ["go", "test", "./..."]}]}`

func bareHome(t *testing.T, profileText string, files map[string]string) *world {
	t.Helper()
	w := &world{t: t, h: recordtest.New(t)}
	w.git = fakeGit{files: map[string]string{trunkCommit + ":" + profile.Path: profileText}}
	for path, text := range files {
		w.git.files[baseCommit+":"+path] = text
	}
	w.writeConfig()
	w.deps = cli.Deps{DB: w.h.DB, Git: w.git, Trees: func(string) tdd.Repo { return fakeTree{files: w.git.files} }}
	return w
}

func newWorld(t *testing.T, profileText string, files map[string]string) *world {
	t.Helper()
	w := bareHome(t, profileText, files)
	prof, err := profile.Parse([]byte(profileText))
	if err != nil {
		t.Fatal(err)
	}
	var task map[string]any
	if err := store.Decode([]byte(taskDoc), &task); err != nil {
		t.Fatal(err)
	}
	merged, err := profile.Apply(prof, task)
	if err != nil {
		t.Fatal(err)
	}
	run, err := model.NewRun(merged, "/repo", w.h.Dir, baseCommit, prof.Roles, model.NewRunOptions{SandboxAdapter: "none"})
	if err != nil {
		t.Fatal(err)
	}
	run["trunk"], run["trunk_commit"] = "main", trunkCommit
	run["protected_paths"], run["security_review_paths"] = prof.ProtectedPaths, prof.SecurityReviewPaths
	if run["tdd"], err = model.NewTDD(prof, merged, baseCommit, model.DefaultMaxLanes); err != nil {
		t.Fatal(err)
	}
	if err := model.Transition(run, "ready"); err != nil {
		t.Fatal(err)
	}
	w.run = run
	w.save()
	return w
}

func (w *world) writeConfig() {
	w.t.Helper()
	if err := w.h.SaveConfig(map[string]any{"repo": "/repo", "trunk": "main"}); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) save() {
	w.t.Helper()
	if err := model.SaveRun(w.h, w.run); err != nil {
		w.t.Fatal(err)
	}
	if _, err := model.AppendEvent(w.h, w.run, "prepared", nil); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) t12(args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	defer func() {
		if p := recover(); p != nil {
			code, stdout, stderr = -1, out.String(), fmt.Sprint("panic: ", p)
		}
	}()
	code = cli.Main(args, &out, &errOut, w.deps)
	return code, out.String(), errOut.String()
}

func (w *world) context(role string) map[string]any {
	w.t.Helper()
	code, out, stderr := w.t12("context", "--home", w.h.Dir, "--task-id", "demo-1", "--role", role, "--phase", "ready")
	if code != 0 {
		w.t.Fatalf("context --role %s exited %d: %s", role, code, stderr)
	}
	_, text, ok := strings.Cut(out, "--- context (JSON) ---\n")
	if !ok {
		w.t.Fatalf("no context JSON in:\n%s", out)
	}
	var context map[string]any
	if err := json.Unmarshal([]byte(text), &context); err != nil {
		w.t.Fatal(err)
	}
	return context
}

func toJSON(t *testing.T, v any) string {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
