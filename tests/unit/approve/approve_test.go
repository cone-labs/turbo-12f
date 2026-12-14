package approve_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/cli"
	"github.com/cone-labs/turbo-12f/internal/mergepolicy"
	"github.com/cone-labs/turbo-12f/internal/orchestrator"
	"github.com/cone-labs/turbo-12f/internal/project"
	"github.com/cone-labs/turbo-12f/internal/record"
	"github.com/cone-labs/turbo-12f/internal/record/recordtest"
	"github.com/cone-labs/turbo-12f/tests/support/privatetmp"
)

func TestMain(m *testing.M) { os.Exit(privatetmp.Run(m)) }

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

func TestApprovalCarriesThePatchIdPolicyRecordedAfterTheBaseMovedForward(t *testing.T) {
	t.Parallel()
	repo, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	git(t, repo, "init", "-q", "-b", "main")
	cat, err := project.Embedded("web-blog")
	if err != nil {
		t.Fatal(err)
	}
	if err := project.Write(repo, cat.NewProject("bakery-blog"), project.DefaultPreferences()); err != nil {
		t.Fatal(err)
	}
	git(t, repo, "add", "-A")
	git(t, repo, "commit", "-q", "-m", "project")
	home := recordtest.New(t)
	const req, lane, advancedPatch = "r-1", "L1", "patch-on-the-advanced-base"
	if _, err := home.Create(req, map[string]any{"title": "Comments", "opened_by": "person:rosa"}); err != nil {
		t.Fatal(err)
	}
	for _, ev := range []record.Event{
		{Type: record.EvProjectBound, Detail: map[string]any{"repo": repo}},
		{Type: record.EvConfirmed, Detail: map[string]any{"by": "rosa"}},
		{Lane: lane, Type: orchestrator.EvLaneOpen, Detail: map[string]any{"worktree": repo, "base": "not-a-revision"}},
		{Lane: lane, Step: orchestrator.Policy, Type: mergepolicy.EvMatch, Detail: map[string]any{
			"rule": mergepolicy.Delivery, "why": "touches delivery", "approver": mergepolicy.ByAcceptor, "patch_id": advancedPatch, "would_wait": false}},
		{Lane: lane, Step: orchestrator.Policy, Type: orchestrator.EvParked, Detail: map[string]any{"waiting_for": "delivery"}},
	} {
		if _, err := home.Append(req, ev); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	if code := cli.Main([]string{"approve", "--home", home.Dir, "--request", req, "--lane", lane, "--by", "rosa"}, &out, &errOut, realDeps(home)); code != 0 {
		t.Fatalf("approve: %d %s%s", code, out.String(), errOut.String())
	}
	events, err := home.Events(req)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range events {
		if e.Type == mergepolicy.EvApproval {
			if e.Detail["patch_id"] != advancedPatch || e.Detail["rule"] != mergepolicy.Delivery || e.Detail["by"] != "rosa" {
				t.Fatalf("approval %v, want %s approved for %s", e.Detail, mergepolicy.Delivery, advancedPatch)
			}
			return
		}
	}
	t.Fatal("no approval was recorded")
}

func TestASendBackByTheObserverSaysSo(t *testing.T) {
	t.Parallel()
	for flags, want := range map[string]any{"": nil, "--observer": "observer"} {
		home := recordtest.New(t)
		if _, err := home.Create("r-1", map[string]any{"title": "Comments"}); err != nil {
			t.Fatal(err)
		}
		if _, err := home.Append("r-1", record.Event{Lane: "L1", Step: orchestrator.Policy, Type: orchestrator.EvParked}); err != nil {
			t.Fatal(err)
		}
		args := []string{"approve", "--home", home.Dir, "--request", "r-1", "--lane", "L1", "--by", "rosa", "--send-back", "no drafts"}
		if flags != "" {
			args = append(args, flags)
		}
		var out, errOut bytes.Buffer
		if code := cli.Main(args, &out, &errOut, realDeps(home)); code != 0 {
			t.Fatalf("approve %s: %d %s%s", flags, code, out.String(), errOut.String())
		}
		events, err := home.Events("r-1")
		if err != nil {
			t.Fatal(err)
		}
		if last := events[len(events)-1]; last.Type != orchestrator.EvSendBack || last.Detail["by"] != want {
			t.Errorf("approve %q: %s %v, want by %v", flags, last.Type, last.Detail, want)
		}
	}
}

func realDeps(h record.Home) cli.Deps {
	d := cli.Real()
	d.DB = h.DB
	return d
}

func TestALaneParkedByACrashHasNothingToApproveAndCanBeSentBack(t *testing.T) {
	t.Parallel()
	home := recordtest.New(t)
	const req, lane = "r-crash", "L1"
	if _, err := home.Create(req, map[string]any{"title": "Comments", "opened_by": "person:rosa"}); err != nil {
		t.Fatal(err)
	}
	for _, ev := range []record.Event{
		{Type: record.EvConfirmed, Detail: map[string]any{"by": "rosa"}},
		{Lane: lane, Type: orchestrator.EvTaskAdded, Detail: map[string]any{"id": lane, "title": "Menu"}},
		{Lane: lane, Step: orchestrator.Engineer, Type: orchestrator.EvParked, Detail: map[string]any{
			"waiting_for": "the lane L1 crashed: boom", "panic": "boom"}},
	} {
		if _, err := home.Append(req, ev); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	args := []string{"approve", "--home", home.Dir, "--request", req, "--lane", lane, "--by", "rosa"}
	if code := cli.Main(args, &out, &errOut, realDeps(home)); code == 0 {
		t.Fatalf("approve of a crashed lane succeeded: %s%s", out.String(), errOut.String())
	}
	for _, want := range []string{"crashed", "nothing to approve", "--send-back"} {
		if !strings.Contains(errOut.String(), want) {
			t.Errorf("the refusal %q does not say %q", errOut.String(), want)
		}
	}
	out.Reset()
	errOut.Reset()
	if code := cli.Main(append(args, "--send-back", "check the index"), &out, &errOut, realDeps(home)); code != 0 {
		t.Fatalf("send-back of a crashed lane: %d %s%s", code, out.String(), errOut.String())
	}
}
