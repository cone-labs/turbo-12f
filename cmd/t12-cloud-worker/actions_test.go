package main

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/cloud/cloudstate"
	"github.com/cone-labs/turbo-12f/internal/cloud/decisions"
	"github.com/cone-labs/turbo-12f/internal/cloud/kanban"
	"github.com/cone-labs/turbo-12f/internal/jobfail"
	"github.com/cone-labs/turbo-12f/internal/orchestrator"
	"github.com/cone-labs/turbo-12f/internal/record"
)

const actionReq = "r-20261202-100000-cc01"

func (f *actionFixture) wantArgv(want ...string) {
	f.t.Helper()
	if got := f.argv(); !slices.Equal(got, want) {
		f.t.Fatalf("t12 was run as\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func (f *actionFixture) originRev(ref string) string { return gitIn(f.t, f.origin, "rev-parse", ref) }

func (f *actionFixture) wantOriginMatchesLocal(branch string) {
	f.t.Helper()
	if got, want := f.originRev(branch), gitIn(f.t, f.prod, "rev-parse", branch); got != want {
		f.t.Fatalf("origin %s = %s, local = %s", branch, got, want)
	}
}

func (f *actionFixture) wantNothingPublished() {
	f.t.Helper()
	if f.originRev("staging") == gitIn(f.t, f.prod, "rev-parse", "staging") || f.hasSnapshot() {
		f.t.Fatal("the action pushed or snapshotted")
	}
}

func (f *actionFixture) wantSnapshotOfStaging() {
	f.t.Helper()
	if got, want := f.snapshotTree(), gitIn(f.t, f.prod, "rev-parse", "staging^{tree}"); got != want {
		f.t.Fatalf("snapshot staging tree = %q, want %q", got, want)
	}
}

func (f *actionFixture) runRecord() cloudstate.JobRecord {
	f.t.Helper()
	rec, ok, err := f.cfg.State.LoadJob(cloudstate.RunSlot(actionReq))
	if err != nil || !ok {
		f.t.Fatalf("run record: ok=%v err=%v", ok, err)
	}
	return rec
}

func withArgs(args map[string]string) func(*workerConfig) {
	return func(c *workerConfig) { c.Args = args }
}

func autostart(c *workerConfig) { c.Args = map[string]string{"autostart": "1"} }

func TestUnknownActionIsRefusedBeforeAnythingRuns(t *testing.T) {
	f := newActionFixture(t, actionReq)
	r := f.exec("bogus")
	if r.err == nil || r.err.Error() != `unknown cloud worker action "bogus"` {
		t.Fatalf("err = %v", r.err)
	}
	f.wantArgv()
}

func TestRemovedProductNamesAreNoLongerAccepted(t *testing.T) {
	f := newActionFixture(t, actionReq)
	if err := f.exec("init-product").err; err == nil || !strings.Contains(err.Error(), `unknown cloud worker action "init-product"`) {
		t.Fatalf("err = %v", err)
	}
	f.wantArgv()
	if r := f.exec(cloudstate.ActionInitProject, withArgs(map[string]string{"product_type": "legacy-type"})); r.err != nil {
		t.Fatal(r.err)
	}
	if got := f.argv(); len(got) != 1 || !strings.Contains(got[0], "--type web-app") || strings.Contains(got[0], "legacy-type") {
		t.Fatalf("argv = %q, the legacy product_type argument must not be read", got)
	}
}

func TestInitProjectRunsRepoInitPointsOriginAtGitHubPushesAndSnapshots(t *testing.T) {
	f := newActionFixture(t, actionReq)
	f.aheadOfOrigin("init.txt")

	if r := f.exec(cloudstate.ActionInitProject, withArgs(map[string]string{"project_type": "web-shop"})); r.err != nil {
		t.Fatal(r.err)
	}
	f.wantArgv("repo init --home " + f.home.Dir + " --name app --type web-shop --repo acme/app --by ada@example.com")
	if got := gitIn(t, f.prod, "config", "--get", "remote.origin.url"); got != "https://github.com/acme/app.git" {
		t.Fatalf("origin = %s", got)
	}
	f.wantOriginMatchesLocal("staging")
	f.wantSnapshotOfStaging()

	if r := f.exec(cloudstate.ActionInitProject); r.err != nil {
		t.Fatal(r.err)
	}
	if got := f.argv(); !strings.Contains(got[1], " --type web-app ") {
		t.Fatalf("the default project type is web-app: %s", got[1])
	}
}

func TestConnectRunsRepoConnectWithTheTypeOnlyWhenGiven(t *testing.T) {
	f := newActionFixture(t, actionReq)
	f.aheadOfOrigin("connect.txt")

	if r := f.exec(cloudstate.ActionConnect); r.err != nil {
		t.Fatal(r.err)
	}
	if r := f.exec(cloudstate.ActionConnect, withArgs(map[string]string{"project_type": "api"})); r.err != nil {
		t.Fatal(r.err)
	}
	f.wantArgv(
		"repo connect --home "+f.home.Dir+" --repo acme/app --name app --by ada@example.com",
		"repo connect --home "+f.home.Dir+" --repo acme/app --name app --by ada@example.com --type api",
	)
	f.wantOriginMatchesLocal("staging")
	f.wantSnapshotOfStaging()
}

func TestFailedRepoInitStopsBeforePushOrSnapshot(t *testing.T) {
	f := newActionFixture(t, actionReq)
	f.aheadOfOrigin("init.txt")
	t.Setenv("FAKE_T12_EXIT_REPO", "1")

	if r := f.exec(cloudstate.ActionInitProject); r.err == nil || r.err.Error() != "exit status 1" {
		t.Fatalf("err = %v", r.err)
	}
	f.wantNothingPublished()
}

func TestConfirmWithoutARepositoryCreatesItOnGitHubFirst(t *testing.T) {
	f := newActionFixture(t, actionReq)
	gitIn(t, f.prod, "remote", "remove", "origin")
	f.aheadOfOrigin("plan.txt")

	r := f.exec(cloudstate.ActionConfirm, func(c *workerConfig) { c.Repository = "" })
	if r.err != nil {
		t.Fatal(r.err)
	}
	if !slices.Equal(f.board.repos, []string{"app"}) {
		t.Fatalf("repositories created on GitHub = %v", f.board.repos)
	}
	f.wantArgv("confirm --home " + f.home.Dir + " --conversation " + actionReq + " --acceptor ada@example.com --name app --project-dir " + f.prod + " --github acme/app")
	if !strings.Contains(r.output(), "Created GitHub repository acme/app") {
		t.Fatalf("output:\n%s", r.output())
	}
	if got := gitIn(t, f.prod, "config", "--get", "remote.origin.url"); got != "https://github.com/acme/app.git" {
		t.Fatalf("origin = %s", got)
	}
	f.wantOriginMatchesLocal("staging")
	f.wantSnapshotOfStaging()
	if r.job.rec.Action != "confirm" {
		t.Fatalf("job action = %q", r.job.rec.Action)
	}
}

func TestConfirmNamesTheRepositoryItCouldNotCreate(t *testing.T) {
	f := newActionFixture(t, actionReq)
	r := f.exec(cloudstate.ActionConfirm, func(c *workerConfig) {
		c.Repository = ""
		c.GitHubAPI = "http://127.0.0.1:1"
	})
	if r.err == nil || !strings.HasPrefix(r.err.Error(), "creating the GitHub repository (your account)/app: ") {
		t.Fatalf("err = %v", r.err)
	}
	f.wantArgv()
}

func TestConfirmOfAnExistingRepositoryDoesNotCreateOneOrStartTheBuild(t *testing.T) {
	f := newActionFixture(t, actionReq, "t1")
	f.aheadOfOrigin("plan.txt")

	if r := f.exec(cloudstate.ActionConfirm); r.err != nil {
		t.Fatal(r.err)
	}
	if len(f.board.repos) != 0 {
		t.Fatalf("repositories created = %v", f.board.repos)
	}
	f.wantArgv("confirm --home " + f.home.Dir + " --conversation " + actionReq + " --acceptor ada@example.com --name app --project-dir " + f.prod + " --github acme/app")
	f.wantOriginMatchesLocal("staging")
	if _, ok, _ := f.cfg.State.LoadJob(cloudstate.RunSlot(actionReq)); ok {
		t.Fatal("a confirm without autostart recorded a run")
	}
	if f.board.creates != 1 || !strings.Contains(f.board.issues[0].Title, "[Plan]") {
		t.Fatalf("issues opened = %d (%q), want only the plan: the lane issues belong to the build", f.board.creates, f.board.issues[0].Title)
	}
}

func TestConfirmWithAutostartRunsTheBuildAndRecordsItUnderItsOwnSlot(t *testing.T) {
	f := newActionFixture(t, actionReq, "t1")
	f.aheadOfOrigin("plan.txt")

	r := f.exec(cloudstate.ActionConfirm, withArgs(map[string]string{"autostart": "1", "sprint": " 2 "}))
	if r.err != nil {
		t.Fatal(r.err)
	}
	f.wantArgv(
		"confirm --home "+f.home.Dir+" --conversation "+actionReq+" --acceptor ada@example.com --name app --project-dir "+f.prod+" --github acme/app",
		"run --home "+f.home.Dir+" --conversation "+actionReq+" --sprint 2",
	)
	if r.job.rec.Action != "run" {
		t.Fatalf("the job's action = %q, want run once the build starts", r.job.rec.Action)
	}
	rec := f.runRecord()
	if rec.Action != "run" || rec.RequestID != actionReq || rec.Project != "app" || rec.Repository != "acme/app" || rec.Actor != "ada@example.com" ||
		rec.RunID != 42 || rec.HTMLURL != f.cfg.HTMLURL || rec.Status != "completed" || rec.Conclusion != "success" || rec.Error != "" || rec.EndedAt == 0 {
		t.Fatalf("run record = %+v", rec)
	}
	if f.board.creates != 2 {
		t.Fatalf("issues opened = %d, want the plan and the lane", f.board.creates)
	}
	f.wantOriginMatchesLocal("staging")
	f.wantSnapshotOfStaging()
}

func TestAutostartedBuildThatFailsIsRecordedAsFailedWithItsLastOutput(t *testing.T) {
	f := newActionFixture(t, actionReq, "t1")
	t.Setenv("FAKE_T12_OUT_RUN", "boom: the engineer crashed")
	t.Setenv("FAKE_T12_EXIT_RUN", "1")

	r := f.exec(cloudstate.ActionConfirm, autostart)
	if r.err == nil || r.err.Error() != "exit status 1" {
		t.Fatalf("err = %v", r.err)
	}
	rec := f.runRecord()
	if rec.Status != "completed" || rec.Conclusion != "failure" || rec.Error != "boom: the engineer crashed" {
		t.Fatalf("run record = %+v", rec)
	}
	if !slices.Contains(rec.Lines, "boom: the engineer crashed") {
		t.Fatalf("run record lines = %q", rec.Lines)
	}
	f.wantSnapshotOfStaging()
}

func TestAutostartedBuildThatEndsAsAFactoryOutcomeIsNotARecordedFailure(t *testing.T) {
	f := newActionFixture(t, actionReq, "t1")
	t.Setenv("FAKE_T12_EXIT_RUN", strconv.Itoa(orchestrator.ExitOutcome))

	r := f.exec(cloudstate.ActionConfirm, autostart)
	if !jobfail.IsOutcome(r.err) {
		t.Fatalf("err = %v, want the factory outcome to reach the caller", r.err)
	}
	rec := f.runRecord()
	if rec.Status != "completed" || rec.Conclusion != "success" || rec.Error != "" {
		t.Fatalf("run record = %+v", rec)
	}
}

func TestAutostartedBuildWaitingOnAQuestionOpensTheIssueAndSucceeds(t *testing.T) {
	f := newActionFixture(t, actionReq, "t1")
	appendEvents(t, f.home, actionReq, ask("Which cache TTL?"))
	t.Setenv("FAKE_T12_EXIT_RUN", strconv.Itoa(orchestrator.ExitOutcome))

	r := f.exec(cloudstate.ActionConfirm, autostart)
	if r.err != nil {
		t.Fatalf("err = %v", r.err)
	}
	if !strings.Contains(r.output(), "waiting for human decision on 1 GitHub issue(s)") {
		t.Fatalf("output:\n%s", r.output())
	}
	if rec := f.runRecord(); rec.Conclusion != "success" || rec.Error != "" {
		t.Fatalf("run record = %+v", rec)
	}
	open := decisions.OpenDecisionIssues(actionReq, mustEvents(t, f.home, actionReq))
	if len(open) != 1 || open[0].Lane != "t1" {
		t.Fatalf("open decision issues = %+v", open)
	}
}

func TestAFailedPushAfterTheBuildFailsTheRunWhateverItsOutcome(t *testing.T) {
	for name, exit := range map[string]string{"clean": "0", "outcome": strconv.Itoa(orchestrator.ExitOutcome)} {
		t.Run(name, func(t *testing.T) {
			f := newActionFixture(t, actionReq, "t1")
			f.aheadOfOrigin("work.txt")
			t.Setenv("FAKE_T12_EXIT_RUN", exit)
			t.Setenv("FAKE_T12_HOOK_RUN", `git -C "$FAKE_PROD" remote set-url origin /nonexistent`)

			r := f.exec(cloudstate.ActionConfirm, autostart)
			if r.err == nil || !strings.Contains(r.err.Error(), "git fetch origin") {
				t.Fatalf("err = %v", r.err)
			}
			if !strings.Contains(r.output(), "push failed:") {
				t.Fatalf("output:\n%s", r.output())
			}
			if rec := f.runRecord(); rec.Conclusion != "failure" || !strings.Contains(rec.Error, "git fetch origin") {
				t.Fatalf("run record = %+v", rec)
			}
		})
	}
}

func TestRunPassesTheOperatorsChoicesToTheFactoryAndPublishesTheResult(t *testing.T) {
	f := newActionFixture(t, actionReq, "t1")
	f.aheadOfOrigin("work.txt")

	r := f.exec(cloudstate.ActionRun, withArgs(map[string]string{"lane": "t1", "answer": "yes", "by": "ada@example.com", "sprint": " 3 "}))
	if r.err != nil {
		t.Fatal(r.err)
	}
	f.wantArgv("run --home " + f.home.Dir + " --conversation " + actionReq + " --lane t1 --answer yes --by ada@example.com --sprint 3")
	if f.board.creates != 1 {
		t.Fatalf("lane issues opened = %d", f.board.creates)
	}
	f.wantOriginMatchesLocal("staging")
	f.wantSnapshotOfStaging()
}

func TestRunOfAPausedLaneTriesAgainUnlessAnObserverAsked(t *testing.T) {
	for by, wantAnswer := range map[string]bool{"": true, "ada@example.com": true, "observer": false} {
		t.Run("by "+by, func(t *testing.T) {
			f := newActionFixture(t, actionReq, "t1")
			appendEvents(t, f.home, actionReq,
				record.Event{Lane: "t1", Type: record.EvStepStarted, Step: orchestrator.Engineer},
				record.Event{Lane: "t1", Type: record.EvProblem, Step: orchestrator.Engineer, Detail: map[string]any{"reason": "the key is missing"}},
			)
			if r := f.exec(cloudstate.ActionRun, withArgs(map[string]string{"by": by})); r.err != nil {
				t.Fatal(r.err)
			}
			if has := strings.Contains(f.argv()[0], "--answer "+orchestrator.TryAgainText); has != wantAnswer {
				t.Fatalf("argv = %q, try-again answer expected: %v", f.argv()[0], wantAnswer)
			}
		})
	}
}

func TestRunStopsWhenTheRepositoryCannotBeReached(t *testing.T) {
	f := newActionFixture(t, actionReq, "t1")
	gitIn(t, f.prod, "remote", "set-url", "origin", "/nonexistent")

	if r := f.exec(cloudstate.ActionRun); r.err == nil || !strings.Contains(r.err.Error(), "git fetch --all --prune") {
		t.Fatalf("err = %v", r.err)
	}
	f.wantArgv()
}

func TestRunReturnsTheFactorysFailureAfterStillPublishing(t *testing.T) {
	f := newActionFixture(t, actionReq, "t1")
	f.aheadOfOrigin("work.txt")
	t.Setenv("FAKE_T12_EXIT_RUN", "1")

	if r := f.exec(cloudstate.ActionRun); r.err == nil || r.err.Error() != "exit status 1" {
		t.Fatalf("err = %v", r.err)
	}
	f.wantOriginMatchesLocal("staging")
	f.wantSnapshotOfStaging()
	if f.board.creates != 1 {
		t.Fatalf("lane issues opened = %d", f.board.creates)
	}
}

func TestRunBlockedOnAnOpenedDecisionIssueEndsWithoutAnError(t *testing.T) {
	f := newActionFixture(t, actionReq, "t1")
	appendEvents(t, f.home, actionReq, ask("Which cache TTL?"))
	t.Setenv("FAKE_T12_EXIT_RUN", "1")

	r := f.exec(cloudstate.ActionRun)
	if r.err != nil {
		t.Fatalf("err = %v", r.err)
	}
	if !strings.Contains(r.output(), "waiting for human decision on 1 GitHub issue(s)") {
		t.Fatalf("output:\n%s", r.output())
	}
}

func TestRunWithoutARepositoryCreatesItThenBuildsThroughConfirm(t *testing.T) {
	f := newActionFixture(t, actionReq, "t1")

	r := f.exec(cloudstate.ActionRun, func(c *workerConfig) {
		c.Repository = ""
		c.Args = map[string]string{"sprint": "2", "lane": "t1"}
	})
	if r.err != nil {
		t.Fatal(r.err)
	}
	if !strings.Contains(r.output(), "The project has no GitHub repository yet; creating it before the build...") {
		t.Fatalf("output:\n%s", r.output())
	}
	if !slices.Equal(f.board.repos, []string{"app"}) {
		t.Fatalf("repositories created = %v", f.board.repos)
	}
	f.wantArgv(
		"confirm --home "+f.home.Dir+" --conversation "+actionReq+" --acceptor ada@example.com --name app --project-dir "+f.prod+" --github acme/app",
		"run --home "+f.home.Dir+" --conversation "+actionReq+" --sprint 2",
	)
}

func TestReplanPassesTheNoteAndWhoAsked(t *testing.T) {
	f := newActionFixture(t, actionReq, "t1")

	r := f.exec(cloudstate.ActionReplan, withArgs(map[string]string{"note": "  drop the cart  ", "by": "ada@example.com"}))
	if r.err != nil {
		t.Fatal(r.err)
	}
	f.wantArgv("run --home " + f.home.Dir + " --conversation " + actionReq + " --replan --note drop the cart --by ada@example.com")
}

func TestReplanWithoutARepositoryRefusesInsteadOfStartingABuildThatForgetsTheNote(t *testing.T) {
	f := newActionFixture(t, actionReq, "t1")

	r := f.exec(cloudstate.ActionReplan, func(c *workerConfig) {
		c.Repository = ""
		c.Args = map[string]string{"note": "drop the cart", "by": "ada@example.com"}
	})
	if r.err == nil || !strings.Contains(r.err.Error(), "replan needs the project's GitHub repository") {
		t.Fatalf("err = %v", r.err)
	}
	f.wantArgv()
	if len(f.board.repos) != 0 {
		t.Fatalf("a replan created repositories %v", f.board.repos)
	}
}

func answeredDecision(t *testing.T, f *actionFixture, reply string) {
	t.Helper()
	appendEvents(t, f.home, f.reqID,
		record.Event{Type: record.EvProjectBound, Detail: map[string]any{"repo": f.prod, "github": "acme/app"}},
		ask("Which cache TTL?"),
	)
	waiting, err := testSync(f.board.client(), f.home, f.reqID, "", io.Discard).syncNeedDecisions(context.Background())
	if err != nil || waiting != 1 {
		t.Fatalf("opening the decision issue: waiting=%d err=%v", waiting, err)
	}
	if reply != "" {
		f.board.mu.Lock()
		f.board.replies = map[int][]fakeReply{100: {{Author: "alice", Body: reply}}}
		f.board.mu.Unlock()
	}
}

func TestPollDecisionsResumesTheLaneWithTheHumanReply(t *testing.T) {
	f := newActionFixture(t, actionReq, "t1")
	answeredDecision(t, f, "30 s")
	f.aheadOfOrigin("work.txt")

	if r := f.exec(cloudstate.ActionPollDecisions, func(c *workerConfig) { c.Project, c.Repository = "", "" }); r.err != nil {
		t.Fatal(r.err)
	}
	resolved := decisions.ResolveReply(f.board.find(100).Body, "30 s")
	f.wantArgv("run --home " + f.home.Dir + " --conversation " + actionReq + " --lane t1 --answer " + resolved + " --by github:alice")
	var answered bool
	for _, ev := range mustEvents(t, f.home, actionReq) {
		if ev.Type == decisions.EvDecisionIssueResolved && ev.Lane == "t1" && ev.Detail["by"] == "github:alice" && ev.Detail["answer"] == resolved {
			answered = true
		}
	}
	if !answered {
		t.Fatal("the reply was not recorded as a resolved decision")
	}
	if f.board.state(100) != "closed" {
		t.Fatalf("decision issue state = %s", f.board.state(100))
	}
	f.board.mu.Lock()
	acked := len(f.board.find(100).Comments) > 0 && strings.Contains(f.board.find(100).Comments[0], "Recorded decision from @alice and resuming lane `t1`")
	f.board.mu.Unlock()
	if !acked {
		t.Fatal("the issue was not acknowledged")
	}
	f.wantOriginMatchesLocal("staging")
	f.wantSnapshotOfStaging()
}

func TestPollDecisionsReturnsTheRunFailureWhenNothingIsWaitingAnymore(t *testing.T) {
	f := newActionFixture(t, actionReq, "t1")
	answeredDecision(t, f, "30 s")
	t.Setenv("FAKE_T12_EXIT_RUN", "1")

	r := f.exec(cloudstate.ActionPollDecisions, func(c *workerConfig) { c.Project, c.Repository = "", "" })
	if r.err == nil || r.err.Error() != "exit status 1" {
		t.Fatalf("err = %v", r.err)
	}
}

func TestPollDecisionsWithoutAReplyRunsNothing(t *testing.T) {
	f := newActionFixture(t, actionReq, "t1")
	answeredDecision(t, f, "")

	if r := f.exec(cloudstate.ActionPollDecisions); r.err != nil {
		t.Fatal(r.err)
	}
	f.wantArgv()
	if f.board.state(100) != "open" {
		t.Fatalf("decision issue state = %s", f.board.state(100))
	}
}

func TestReleaseMergeMergesPushesAndClosesTheDeliveredIssues(t *testing.T) {
	f := newActionFixture(t, actionReq, "t1")
	f.aheadOfOrigin("release.txt")
	gitIn(t, f.prod, "checkout", "-q", "main")
	commitFile(t, f.prod, "main.txt", "main\n", "main work")
	f.board.seed(7, "[t1] feature: t1", "story\n\n"+kanban.LaneMarker(actionReq, "t1"), "feature", kanban.StatusInReview)
	f.board.seed(8, "unrelated", "nothing to do with the factory")
	appendEvents(t, f.home, actionReq, record.Event{Type: record.EvDelivered})

	if r := f.exec(cloudstate.ActionReleaseMerge); r.err != nil {
		t.Fatal(r.err)
	}
	f.wantArgv("release merge --home " + f.home.Dir + " --conversation " + actionReq + " --by ada@example.com")
	f.wantOriginMatchesLocal("main")
	f.wantOriginMatchesLocal("staging")
	f.wantSnapshotOfStaging()
	if f.board.state(7) != "closed" || f.board.state(8) != "open" {
		t.Fatalf("issue 7 = %s, issue 8 = %s", f.board.state(7), f.board.state(8))
	}
	short := gitIn(t, f.prod, "rev-parse", "--short", "refs/heads/main")
	f.board.mu.Lock()
	defer f.board.mu.Unlock()
	if c := f.board.find(7).Comments; len(c) != 1 || !strings.Contains(c[0], "released to `main`") || !strings.Contains(c[0], short) {
		t.Fatalf("delivery comment = %q", c)
	}
	if !slices.Contains(f.board.find(7).Labels, kanban.StatusDone) {
		t.Fatalf("labels = %v", f.board.find(7).Labels)
	}
}

func TestReleaseMergeFailureStopsBeforePushing(t *testing.T) {
	f := newActionFixture(t, actionReq, "t1")
	f.aheadOfOrigin("release.txt")
	t.Setenv("FAKE_T12_EXIT_RELEASE", "1")

	if r := f.exec(cloudstate.ActionReleaseMerge); r.err == nil || r.err.Error() != "exit status 1" {
		t.Fatalf("err = %v", r.err)
	}
	f.wantNothingPublished()
}

func TestTryPublishRunsTheTrySiteCommandOnly(t *testing.T) {
	f := newActionFixture(t, actionReq, "t1")
	f.aheadOfOrigin("work.txt")

	if r := f.exec(cloudstate.ActionTryPublish); r.err != nil {
		t.Fatal(r.err)
	}
	f.wantArgv("try publish --home " + f.home.Dir + " --conversation " + actionReq + " --by ada@example.com")
	f.wantNothingPublished()
}

func TestConfigSetRunsPushesAndSnapshots(t *testing.T) {
	f := newActionFixture(t, actionReq)
	f.aheadOfOrigin("prefs.txt")

	r := f.exec(cloudstate.ActionConfigSet, withArgs(map[string]string{"key": "roles.default", "value": "claude", "why": "cheaper"}))
	if r.err != nil {
		t.Fatal(r.err)
	}
	f.wantArgv("config set --repo " + f.prod + " --home " + f.home.Dir + " --key roles.default --value claude --by ada@example.com --why cheaper")
	f.wantOriginMatchesLocal("staging")
	f.wantSnapshotOfStaging()
}

func TestConfigDecideRunsTheVerbPushesAndSnapshots(t *testing.T) {
	f := newActionFixture(t, actionReq)
	f.aheadOfOrigin("prefs.txt")

	r := f.exec(cloudstate.ActionConfigDecide, withArgs(map[string]string{"verb": "approve", "proposal": "p-1", "why": "fine"}))
	if r.err != nil {
		t.Fatal(r.err)
	}
	f.wantArgv("config approve --home " + f.home.Dir + " --proposal p-1 --by ada@example.com --why fine --operator-checked")
	f.wantOriginMatchesLocal("staging")
	f.wantSnapshotOfStaging()
}

func TestProgressReportIsWrittenAndCommentedOnRequest(t *testing.T) {
	f := newActionFixture(t, actionReq, "t1")
	f.board.seed(5, "tracker", "body")

	if r := f.exec(cloudstate.ActionProgressReport, withArgs(map[string]string{"comment_issue": "5"})); r.err != nil {
		t.Fatal(r.err)
	}
	f.wantArgv()
	raw, err := f.home.ReadFile("reports", actionReq+".md")
	if err != nil {
		t.Fatal(err)
	}
	f.board.mu.Lock()
	defer f.board.mu.Unlock()
	if c := f.board.find(5).Comments; len(c) != 1 || c[0] != string(raw) {
		t.Fatalf("comments = %q, report = %q", c, raw)
	}
}

func TestProgressReportNeedsARepository(t *testing.T) {
	f := newActionFixture(t, actionReq)
	r := f.exec(cloudstate.ActionProgressReport, func(c *workerConfig) { c.Repository, c.Project, c.RequestID = "", "", "" })
	if r.err == nil || r.err.Error() != "repository is required for progress-report" {
		t.Fatalf("err = %v", r.err)
	}
}

func TestConversationActionsNeedTheirSavedTask(t *testing.T) {
	for _, a := range []cloudstate.Action{cloudstate.ActionAsk, cloudstate.ActionAnswer, cloudstate.ActionExplain, cloudstate.ActionIssues} {
		t.Run(string(a), func(t *testing.T) {
			f := newActionFixture(t, actionReq)
			if r := f.exec(a); r.err == nil || r.err.Error() != "missing cloud ask task "+actionReq {
				t.Fatalf("err = %v", r.err)
			}
		})
	}
}

func (f *actionFixture) saveTask(task cloudstate.AskTask) {
	f.t.Helper()
	if err := os.RemoveAll(f.prod); err != nil {
		f.t.Fatal(err)
	}
	if err := f.cfg.State.SaveTask(f.cfg.JobKey, task); err != nil {
		f.t.Fatal(err)
	}
}

func (f *actionFixture) wantCloned() {
	f.t.Helper()
	if _, err := os.Stat(filepath.Join(f.prod, ".git")); err != nil {
		f.t.Fatalf("the project repository was not cloned: %v", err)
	}
}

func TestAskClonesTheTasksRepositoryBeforeTheConversationStarts(t *testing.T) {
	f := newActionFixture(t, actionReq)
	f.saveTask(cloudstate.AskTask{Kind: "ask", RequestID: actionReq, Project: "app", Repository: "acme/app", By: "ada@example.com"})

	r := f.exec(cloudstate.ActionAsk, func(c *workerConfig) { c.Project, c.Repository = "", "" })
	if r.err == nil || !strings.Contains(r.err.Error(), "the request is empty") {
		t.Fatalf("err = %v", r.err)
	}
	f.wantCloned()
	if _, ok, _ := f.cfg.State.LoadTask(actionReq); !ok {
		t.Fatal("a failed turn cleared its task")
	}
}

func TestIssuesPreparesTheRepositoryThenAsksTheConversationToUpdate(t *testing.T) {
	f := newActionFixture(t, actionReq)
	f.saveTask(cloudstate.AskTask{Kind: "issues", RequestID: actionReq, Note: "n"})

	if r := f.exec(cloudstate.ActionIssues); r.err == nil || !strings.Contains(r.err.Error(), "has no conversation yet") {
		t.Fatalf("err = %v", r.err)
	}
	f.wantCloned()
}

func TestAnswerPreparesTheRepositoryThenAnswersTheConversation(t *testing.T) {
	f := newActionFixture(t, actionReq)
	f.saveTask(cloudstate.AskTask{Kind: "answer", RequestID: actionReq, Text: "hello"})

	if r := f.exec(cloudstate.ActionAnswer); r.err == nil {
		t.Fatal("answering a conversation that was never started succeeded")
	}
	f.wantCloned()
}
