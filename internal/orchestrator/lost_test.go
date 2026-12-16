package orchestrator

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/record"
	"github.com/cone-labs/turbo-12f/internal/record/recordtest"
	"github.com/cone-labs/turbo-12f/internal/roles/strategist"
)

func lostGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@x.test", "-c", "commit.gpgsign=false"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestAMergedLaneWhoseCommitIsNotInStagingIsBuiltAgain(t *testing.T) {
	h := recordtest.New(t)
	const req = "r-lost"
	if _, err := h.Create(req, map[string]any{"title": "lost lanes"}); err != nil {
		t.Fatal(err)
	}
	repo := t.TempDir()
	lostGit(t, repo, "init", "-q", "-b", "staging")
	write := func(name string) string {
		if err := os.WriteFile(filepath.Join(repo, name), []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
		lostGit(t, repo, "add", name)
		lostGit(t, repo, "commit", "-q", "-m", name)
		return lostGit(t, repo, "rev-parse", "HEAD")
	}
	write("seed")
	kept := write("t1")
	lostGit(t, repo, "branch", "elsewhere")
	lostGit(t, repo, "checkout", "-q", "elsewhere")
	gone := write("t2")
	lostGit(t, repo, "checkout", "-q", "staging")

	tasks := []strategist.Task{
		{ID: "t1", Type: "feature", Title: "Title screen", Criteria: []string{"a"}},
		{ID: "t2", Type: "feature", Title: "Play field", Criteria: []string{"b"}, DependsOn: []string{"t1"}},
		{ID: "t3", Type: "feature", Title: "Finish", Criteria: []string{"c"}, DependsOn: []string{"t2", "t1"}},
	}
	if err := AppendTasks(h, req, tasks); err != nil {
		t.Fatal(err)
	}
	for lane, commit := range map[string]string{"t1": kept, "t2": gone} {
		if _, err := h.Append(req, record.Event{Lane: lane, Type: record.EvMerged, Detail: map[string]any{"commit": commit}}); err != nil {
			t.Fatal(err)
		}
	}

	renamed, err := ReopenLostLanes(h, req, repo, "staging")
	if err != nil {
		t.Fatal(err)
	}
	if len(renamed) != 2 || renamed["t2"] != "t4" || renamed["t3"] != "t5" {
		t.Fatalf("renamed = %v, want t2 as t4 and its dependent t3 as t5", renamed)
	}
	active, err := Tasks(h, req)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, a := range active {
		ids = append(ids, a.ID)
	}
	if !slices.Equal(ids, []string{"t1", "t4", "t5"}) {
		t.Fatalf("active lanes = %v, want t1 t4 t5", ids)
	}
	byID := map[string]strategist.Task{}
	for _, a := range active {
		byID[a.ID] = a
	}
	if byID["t4"].Title != "Play field" || !slices.Equal(byID["t4"].DependsOn, []string{"t1"}) {
		t.Fatalf("the copy of t2 = %+v, want its title and its dependency on t1", byID["t4"])
	}
	if byID["t5"].Title != "Finish" || !slices.Equal(byID["t5"].DependsOn, []string{"t4", "t1"}) {
		t.Fatalf("the copy of t3 = %+v, want its dependencies renamed to t4 and t1", byID["t5"])
	}

	if renamed, err = ReopenLostLanes(h, req, repo, "staging"); err != nil || len(renamed) != 0 {
		t.Fatalf("a second pass renamed %v (err %v), want nothing: the copy has not merged", renamed, err)
	}
}
