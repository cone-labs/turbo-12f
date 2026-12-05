package forgecontract

import (
	"context"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/db/dbtest"
	"github.com/huyle-gradion/turbo-12f/internal/evidence"
	"github.com/huyle-gradion/turbo-12f/internal/model"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/record/recordtest"
	"github.com/huyle-gradion/turbo-12f/tests/support/forgefake"
)

type Result struct {
	Code           int
	Stdout, Stderr string
}

type Harness interface {
	Serve(t *testing.T, fake forgefake.Fake) string
	SetOrigin(t *testing.T, repo, url string)
	Run(t *testing.T, adapter string, args []string, env map[string]string, h record.Home) Result
}

type NewHarness func(t *testing.T) Harness

type Case struct {
	Name    string
	Program bool
	Run     func(c *Ctx)
}

type Ctx struct {
	T    *testing.T
	H    Harness
	F    Forge
	Dir  string
	Fake forgefake.Fake

	Slash   bool
	NoToken bool
	base    string
	started bool
}

func Run(t *testing.T, newHarness NewHarness, programOnly bool) {
	t.Helper()
	for _, f := range Forges {
		cases := append(append([]Case(nil), shared...), f.Specific...)
		t.Run(f.Name, func(t *testing.T) {
			for _, c := range cases {
				if programOnly && !c.Program {
					continue
				}
				t.Run(c.Name, func(t *testing.T) {
					t.Parallel()
					c.Run(&Ctx{T: t, H: newHarness(t), F: f, Dir: t.TempDir()})
				})
			}
		})
	}
}

func (c *Ctx) Home(fields map[string]any) record.Home {
	c.T.Helper()
	return MakeHome(c.T, c.T.TempDir(), map[string]any{c.F.TaskField: c.F.TaskTarget}, fields)
}

func (c *Ctx) EmptyHome() record.Home {
	c.T.Helper()
	return openHome(c.T, c.T.TempDir())
}

func Project(h record.Home) string { return filepath.Join(filepath.Dir(h.Dir), "project") }

func openHome(t *testing.T, dir string) record.Home {
	t.Helper()
	scratch := filepath.Join(dir, "state")
	if err := os.MkdirAll(scratch, 0o755); err != nil {
		t.Fatal(err)
	}
	h, err := record.Open(dbtest.New(t), scratch)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func MakeHome(t *testing.T, dir string, layers ...map[string]any) record.Home {
	t.Helper()
	h := openHome(t, dir)
	run := model.Run{
		"task_id":             "demo-1",
		"title":               "Add greet()",
		"acceptance_criteria": []any{"greet('Ana') returns 'Hello, Ana!'"},
		"base":                "main",
		"branch":              "factory/demo-1",
		"repo":                filepath.Join(dir, "project"),
		"candidate":           map[string]any{"commit": forgefake.Candidate},
		"phase":               "local-verified",
	}
	for _, layer := range layers {
		maps.Copy(run, layer)
	}
	if err := model.SaveRun(h, run); err != nil {
		t.Fatal(err)
	}
	WriteManifest(t, h, "turbo-12f manifest — task demo-1\ncandidate commit: "+forgefake.Candidate+"\n")
	return h
}

func WriteManifest(t *testing.T, h record.Home, text string) {
	t.Helper()
	if _, err := evidence.Write(h, "demo-1", "manifest.txt", []byte(text)); err != nil {
		t.Fatal(err)
	}
}

func RemoveManifest(t *testing.T, h record.Home) {
	t.Helper()
	if _, err := h.DB.ExecIdem(context.Background(), `DELETE FROM files WHERE scope = $1 AND path = 'manifest.txt'`,
		model.RunScope("demo-1")); err != nil {
		t.Fatal(err)
	}
}

func (c *Ctx) Start(s forgefake.Scenario) string {
	c.T.Helper()
	return c.start(c.F.New(s))
}

func (c *Ctx) start(fake forgefake.Fake) string {
	c.Fake = fake
	c.base = c.H.Serve(c.T, fake)
	c.started = true
	url := c.base + c.F.URLSuffix
	if c.Slash {
		url += "/"
	}
	return url
}

func (c *Ctx) Run(home record.Home, s forgefake.Scenario, extra ...string) (Result, string) {
	c.T.Helper()
	if !c.started {
		c.Start(s)
	}
	c.started = false
	url := c.base + c.F.URLSuffix
	if c.Slash {
		url += "/"
	}
	out := filepath.Join(c.T.TempDir(), "report.json")
	args := append([]string{c.F.Command, "--home", home.Dir, "--task-id", "demo-1", "--out", out}, extra...)
	env := map[string]string{}
	if !c.NoToken {
		env[c.F.TokenEnv] = "fake-token"
	}
	if c.F.URLFlag != "" {
		args = append(args, c.F.URLFlag, url)
	}
	if c.F.URLEnv != "" {
		env[c.F.URLEnv] = url
	}
	return c.H.Run(c.T, c.F.Adapter, args, withDB(env, home), home), out
}

func (c *Ctx) Forge(home record.Home, s forgefake.Scenario, extra ...string) (map[string]any, Result) {
	c.T.Helper()
	res, out := c.Run(home, s, extra...)
	if res.Code != 0 {
		c.T.Fatalf("exit %d, stderr: %s", res.Code, res.Stderr)
	}
	return ReadReport(c.T, out), res
}

func withDB(env map[string]string, home record.Home) map[string]string {
	for _, kv := range recordtest.Env(home) {
		k, v, _ := strings.Cut(kv, "=")
		env[k] = v
	}
	return env
}

func ReadReport(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("no report: %v", err)
	}
	var report map[string]any
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatalf("report is not JSON: %v\n%s", err, data)
	}
	return report
}

func (c *Ctx) Posts() []forgefake.Request {
	var posts []forgefake.Request
	for _, r := range c.Fake.Requests() {
		if r.Method == "POST" {
			posts = append(posts, r)
		}
	}
	return posts
}

func (c *Ctx) Outcome(report map[string]any, want string) {
	c.T.Helper()
	if report["outcome"] != want {
		c.T.Errorf("outcome %v (%v), want %s", report["outcome"], report["detail"], want)
	}
}

func (c *Ctx) Detail(report map[string]any, parts ...string) {
	c.T.Helper()
	detail, _ := report["detail"].(string)
	for _, part := range parts {
		if !strings.Contains(detail, part) {
			c.T.Errorf("detail %q lacks %q", detail, part)
		}
	}
}

func (c *Ctx) Equal(what string, got, want any) {
	c.T.Helper()
	if got != want {
		c.T.Errorf("%s = %v, want %v", what, got, want)
	}
}

func (c *Ctx) NoPosts() {
	c.T.Helper()
	if posts := c.Posts(); len(posts) != 0 {
		c.T.Errorf("the adapter created something: %v", posts)
	}
}

func (c *Ctx) NoReport(out string) {
	c.T.Helper()
	if _, err := os.Stat(out); err == nil {
		c.T.Errorf("a report was written at %s", out)
	}
}

func OutsideFences(markdown string) []string {
	fenceStart := regexp.MustCompile("^`{3,}")
	var lines []string
	fence := ""
	for line := range strings.SplitSeq(markdown, "\n") {
		opener := fenceStart.FindString(line)
		switch {
		case fence != "":
			trimmed := strings.TrimSpace(line)
			if opener != "" && trimmed == strings.Repeat("`", len(trimmed)) && len(trimmed) >= len(fence) {
				fence = ""
			}
		case opener != "":
			fence = opener
		default:
			lines = append(lines, line)
		}
	}
	return lines
}

const Hang = 3 * time.Second
