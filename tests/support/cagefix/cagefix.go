package cagefix

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/cli"
	"github.com/huyle-gradion/turbo-12f/internal/model"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/record/recordtest"
)

const (
	TaskID = "demo-1"
	Branch = "t12/demo-1"
	AppV1  = "def greet(name=\"world\"):\n    return \"Hello!\"\n"
)

type Fixture struct {
	T                          *testing.T
	Root, Repo, Home, Worktree string
	H                          record.Home
}

func Git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, stderr.String())
	}
	return strings.TrimSpace(string(out))
}

func InitRepo(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	Git(t, dir, "init", "-q", "-b", "main")
	Git(t, dir, "config", "user.email", "test@example.com")
	Git(t, dir, "config", "user.name", "Test")
	if err := os.WriteFile(filepath.Join(dir, "app.py"), []byte(AppV1), 0o644); err != nil {
		t.Fatal(err)
	}
	Git(t, dir, "add", ".")
	Git(t, dir, "commit", "-q", "-m", "init")
}

func New(t *testing.T) *Fixture {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h := recordtest.New(t)
	f := &Fixture{T: t, Root: root, Repo: filepath.Join(root, "project"), Home: h.Dir, H: h}
	InitRepo(t, f.Repo)
	var stderr bytes.Buffer
	if code := cli.Main([]string{"init", "--repo", f.Repo, "--home", f.Home}, &bytes.Buffer{}, &stderr, f.Deps()); code != 0 {
		t.Fatalf("init exited %d: %s", code, stderr.String())
	}
	f.Worktree = filepath.Join(f.Home, "worktrees", TaskID)
	Git(t, f.Repo, "worktree", "add", "-q", "-b", Branch, f.Worktree, "main")
	run := model.Run{"version": model.Version, "task_id": TaskID, "phase": "tdd", "worktree": f.Worktree, "branch": Branch}
	if err := model.SaveRun(f.H, run); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *Fixture) GitDir() string { return filepath.Join(f.Repo, ".git") }

func (f *Fixture) WriteWorktree(rel, content string) {
	f.T.Helper()
	if err := os.WriteFile(filepath.Join(f.Worktree, rel), []byte(content), 0o644); err != nil {
		f.T.Fatal(err)
	}
}

func (f *Fixture) ReadWorktree(rel string) string {
	f.T.Helper()
	data, err := os.ReadFile(filepath.Join(f.Worktree, rel))
	if err != nil {
		f.T.Fatal(err)
	}
	return string(data)
}

type built struct {
	dir  string
	used int
}

var (
	buildMu sync.Mutex
	builds  = map[string]*built{}
)

func Build(t *testing.T, pkg string) (bin, dir string) {
	t.Helper()
	buildMu.Lock()
	defer buildMu.Unlock()
	b := builds[pkg]
	if b == nil || b.used == 0 {
		dir, err := os.MkdirTemp("", "t12-build-")
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("go", "build", "-buildvcs=false", "-o", filepath.Join(dir, filepath.Base(pkg)), "github.com/huyle-gradion/turbo-12f/"+pkg)
		if out, err := cmd.CombinedOutput(); err != nil {
			os.RemoveAll(dir)
			t.Fatalf("cannot build %s: %v\n%s", pkg, err, out)
		}
		b = &built{dir: dir}
		builds[pkg] = b
	}
	b.used++
	t.Cleanup(func() {
		buildMu.Lock()
		defer buildMu.Unlock()
		if b.used--; b.used == 0 {
			os.RemoveAll(b.dir)
		}
	})
	return filepath.Join(b.dir, filepath.Base(pkg)), b.dir
}

func Probe(t *testing.T) (bin, dir string) {
	t.Helper()
	return Build(t, "tests/support/cageprobe")
}

func (f *Fixture) Deps() cli.Deps {
	d := cli.Real()
	d.DB = f.H.DB
	return d
}
