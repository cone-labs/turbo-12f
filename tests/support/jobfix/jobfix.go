package jobfix

import (
	"encoding/json"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/record/recordtest"
	"github.com/huyle-gradion/turbo-12f/internal/sandbox"
)

func SkipWithoutSandbox(t testing.TB) {
	t.Helper()
	if adapter, _, err := sandbox.ResolveAdapter(sandbox.OSHost, "", ""); err != nil || adapter == "none" {
		t.Skip("no sandbox adapter on this host (need Landlock or docker)")
	}
}

type Fix struct {
	T               testing.TB
	Tmp, Repo, Home string
	H               record.Home
}

func (f *Fix) Open(string) (record.Home, error) { return f.H, nil }

func Job(name string, command ...string) map[string]any {
	argv := make([]any, len(command))
	for i, c := range command {
		argv[i] = c
	}
	return map[string]any{"name": name, "command": argv}
}

func New(t testing.TB, profile map[string]any) *Fix {
	t.Helper()
	tmp, err := filepath.EvalSymlinks(t.TempDir()) // macOS's /var/folders is a link to /private/var
	if err != nil {
		t.Fatal(err)
	}
	h := recordtest.New(t)
	f := &Fix{T: t, Tmp: tmp, Repo: filepath.Join(tmp, "project"), Home: h.Dir, H: h}
	if err := os.MkdirAll(f.Repo, 0o755); err != nil {
		t.Fatal(err)
	}
	f.Git("init", "-q", "-b", "main")
	f.SetProfile(profile)
	f.WriteConfig(map[string]any{"version": 4, "repo": f.Repo, "trunk": "main"})
	return f
}

func (f *Fix) Git(args ...string) string {
	f.T.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=T", "-c", "user.email=t@example.com",
		"-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = f.Repo
	out, err := cmd.CombinedOutput()
	if err != nil {
		f.T.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func (f *Fix) SetProfile(profile map[string]any) {
	f.T.Helper()
	doc := map[string]any{"version": 3}
	maps.Copy(doc, profile)
	data, err := json.Marshal(doc)
	if err != nil {
		f.T.Fatal(err)
	}
	f.WriteRepo(".t12/project.json", string(data))
	f.Git("add", ".")
	f.Git("commit", "-qm", "profile")
}

func (f *Fix) WriteRepo(rel, text string) {
	f.T.Helper()
	path := filepath.Join(f.Repo, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		f.T.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		f.T.Fatal(err)
	}
}

func (f *Fix) WriteConfig(doc map[string]any) {
	f.T.Helper()
	if err := f.H.SaveConfig(doc); err != nil {
		f.T.Fatal(err)
	}
}

func (f *Fix) Tip() string { return f.Git("rev-parse", "main") }

func (f *Fix) JobDir(name string) string { return filepath.Join(f.Home, "jobs", name) }

func (f *Fix) FindingsPath(name string, n int) string {
	return filepath.Join(f.JobDir(name), "findings-"+strconv.Itoa(n)+".json")
}

func (f *Fix) Exists(name string, n int) bool {
	_, err := os.Stat(f.FindingsPath(name, n))
	return err == nil
}

func (f *Fix) Record(name string, n int) map[string]any {
	f.T.Helper()
	data, err := os.ReadFile(f.FindingsPath(name, n))
	if err != nil {
		f.T.Fatalf("no findings file: %v", err)
	}
	var rec map[string]any
	if err := json.Unmarshal(data, &rec); err != nil {
		f.T.Fatal(err)
	}
	return rec
}

func (f *Fix) Details(name string, n int) []string {
	f.T.Helper()
	var out []string
	findings, _ := f.Record(name, n)["findings"].([]any)
	for _, x := range findings {
		d, _ := x.(map[string]any)["detail"].(string)
		out = append(out, d)
	}
	return out
}

func (f *Fix) Fingerprints(name string, n int) []string {
	f.T.Helper()
	var out []string
	findings, _ := f.Record(name, n)["findings"].([]any)
	for _, x := range findings {
		fp, _ := x.(map[string]any)["fingerprint"].(string)
		out = append(out, fp)
	}
	return out
}

func ModuleRoot() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..")
}

func Build(dir, name, pkg string) (string, error) {
	bin := filepath.Join(dir, name)
	cmd := exec.Command("go", "build", "-buildvcs=false", "-o", bin, pkg)
	cmd.Dir = ModuleRoot()
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", &buildError{name, string(out)}
	}
	return bin, nil
}

type buildError struct{ name, out string }

func (e *buildError) Error() string { return "go build " + e.name + ": " + e.out }
