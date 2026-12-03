package devseed

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/access"
	"github.com/huyle-gradion/turbo-12f/internal/approvals"
	"github.com/huyle-gradion/turbo-12f/internal/db/dbtest"
	"github.com/huyle-gradion/turbo-12f/internal/feedbackdb"
	"github.com/huyle-gradion/turbo-12f/internal/metrics"
	"github.com/huyle-gradion/turbo-12f/internal/project"
	"github.com/huyle-gradion/turbo-12f/internal/projectenv"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
	"github.com/huyle-gradion/turbo-12f/internal/roles/release"
)

func openTestEnv(t *testing.T) (context.Context, Config) {
	t.Helper()
	t.Setenv(projectenv.KeyEnv, projectenv.GenerateKey())
	client := dbtest.New(t)
	homeDir := t.TempDir() + "/home"
	if err := os.MkdirAll(homeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	h, err := record.Open(client, homeDir)
	if err != nil {
		t.Fatal(err)
	}
	acc := access.Open(client)
	fb := feedbackdb.New(client, nil)
	return context.Background(), Config{
		Home:     h,
		Access:   acc,
		Feedback: fb,
		Now:      time.Now().UTC(),
	}
}

func TestSeedAccessReposAndIdempotency(t *testing.T) {
	ctx, cfg := openTestEnv(t)

	res, err := Seed(ctx, cfg)
	if err != nil {
		t.Fatalf("Seed: %v", err)
	}
	if res.AlreadySeeded {
		t.Fatal("first Seed reported AlreadySeeded=true")
	}
	if res.Users < 4 || res.Teams != 2 || res.Projects != 3 {
		t.Fatalf("unexpected counts: %+v", res)
	}

	_, op, err := cfg.Access.SignInPassword(OperatorEmail, DevPassword)
	if err != nil {
		t.Fatalf("operator sign-in: %v", err)
	}
	if !op.Operator || op.Handle != "dev" || op.NeedsOnboarding {
		t.Fatalf("unexpected operator user: %+v", op)
	}
	_, member, err := cfg.Access.SignInPassword(MemberEmail, DevPassword)
	if err != nil {
		t.Fatalf("member sign-in: %v", err)
	}
	if member.Operator || member.Handle != "alex" || member.NeedsOnboarding {
		t.Fatalf("unexpected member user: %+v", member)
	}
	_, clientUser, err := cfg.Access.SignInPassword(ClientEmail, DevPassword)
	if err != nil {
		t.Fatalf("client sign-in: %v", err)
	}
	if clientUser.Operator || clientUser.Handle != "sam" || clientUser.NeedsOnboarding {
		t.Fatalf("unexpected client user: %+v", clientUser)
	}

	st, err := cfg.Access.Read()
	if err != nil {
		t.Fatalf("access.Read: %v", err)
	}
	cone, ok := st.Workspaces[TeamConeStudio]
	if !ok {
		t.Fatalf("missing workspace %s", TeamConeStudio)
	}
	if cone.Members[OperatorEmail] != access.TeamAdmin || cone.Members[MemberEmail] != "developer" || cone.Members[ClientEmail] != "client" {
		t.Fatalf("unexpected cone-studio members: %+v", cone.Members)
	}
	if len(cone.Invites) != 1 {
		t.Fatalf("expected 1 pending invite on cone-studio, got %+v", cone.Invites)
	}
	reqs := st.TeamRequests(TeamConeStudio)
	if len(reqs) != 1 || reqs[0].Email != RequesterEmail {
		t.Fatalf("expected pending join request from %s, got %+v", RequesterEmail, reqs)
	}
	sandbox, ok := st.Workspaces[TeamSandboxLabs]
	if !ok || sandbox.Members[OperatorEmail] != access.TeamAdmin || sandbox.Members[MemberEmail] != access.TeamAdmin {
		t.Fatalf("unexpected sandbox-labs workspace: %+v", sandbox)
	}

	connected, err := cfg.Home.ConnectedProjects()
	if err != nil {
		t.Fatalf("ConnectedProjects: %v", err)
	}
	if len(connected) != 3 {
		t.Fatalf("expected 3 connected projects, got %d", len(connected))
	}
	if _, _, err := project.LoadRepo(record.ProjectDir(cfg.Home.Dir, ProjectBakery)); err != nil {
		t.Fatalf("project.LoadRepo(%s): %v", ProjectBakery, err)
	}

	loginURL, err := MintDevLoginLink(cfg.Access, "http://127.0.0.1:5198")
	if err != nil {
		t.Fatalf("MintDevLoginLink: %v", err)
	}
	if !strings.HasPrefix(loginURL, "http://127.0.0.1:5198/link?t=") {
		t.Fatalf("unexpected login URL: %q", loginURL)
	}

	// Simulate user edit + deleted local scratch repo, then re-seed.
	if err := cfg.Access.SavePublicProfile(OperatorEmail, access.PublicProfile{Bio: "custom dev bio", Pinned: []string{ProjectBakery}}); err != nil {
		t.Fatalf("SavePublicProfile: %v", err)
	}
	bakeryDir := record.ProjectDir(cfg.Home.Dir, ProjectBakery)
	if err := os.RemoveAll(bakeryDir); err != nil {
		t.Fatal(err)
	}

	res2, err := Seed(ctx, cfg)
	if err != nil {
		t.Fatalf("second Seed: %v", err)
	}
	if !res2.AlreadySeeded {
		t.Fatal("second Seed should report AlreadySeeded=true")
	}
	if _, _, err := project.LoadRepo(bakeryDir); err != nil {
		t.Fatalf("second Seed did not recreate deleted repo: %v", err)
	}
	pub, err := cfg.Access.ReadPublicProfile(OperatorEmail)
	if err != nil {
		t.Fatalf("ReadPublicProfile: %v", err)
	}
	if pub.Bio != "custom dev bio" {
		t.Fatalf("second Seed clobbered user bio: got %q", pub.Bio)
	}
}

func TestSeedConversationsVerifyAndApprovalRefresh(t *testing.T) {
	ctx, cfg := openTestEnv(t)

	res, err := Seed(ctx, cfg)
	if err != nil {
		t.Fatalf("Seed: %v", err)
	}
	if res.Conversations != 5 {
		t.Fatalf("expected 5 conversations, got %d", res.Conversations)
	}

	allConvs := []string{ConvAsking, ConvMockUI, ConvBuilding, ConvSignoff, ConvDelivered}
	for _, id := range allConvs {
		if !cfg.Home.RequestExists(id) {
			t.Fatalf("conversation %s does not exist", id)
		}
		if problems := cfg.Home.Verify(id); len(problems) != 0 {
			t.Fatalf("conversation %s failed Verify: %v", id, problems)
		}
	}

	asking, err := rolecontext.View(cfg.Home, ConvAsking)
	if err != nil {
		t.Fatalf("View(%s): %v", ConvAsking, err)
	}
	if len(asking.Questions) < 2 {
		t.Fatalf("expected >= 2 open questions on %s, got %d", ConvAsking, len(asking.Questions))
	}

	mockConv, err := rolecontext.View(cfg.Home, ConvMockUI)
	if err != nil {
		t.Fatalf("View(%s): %v", ConvMockUI, err)
	}
	if mockConv.MockUI == nil || len(mockConv.MockUI.Screens) < 2 {
		t.Fatalf("expected >= 2 mock screens on %s, got %+v", ConvMockUI, mockConv.MockUI)
	}
	comments, err := rolecontext.MockComments(cfg.Home, ConvMockUI)
	if err != nil || len(comments) < 1 {
		t.Fatalf("expected >= 1 mock comment on %s, got %d (err=%v)", ConvMockUI, len(comments), err)
	}

	hasPending := func() bool {
		pending, err := approvals.Pending(cfg.Home)
		if err != nil {
			t.Fatalf("approvals.Pending: %v", err)
		}
		for _, a := range pending {
			if a.ID == SeedApprovalID {
				return true
			}
		}
		return false
	}
	if !hasPending() {
		t.Fatalf("expected pending approval %s after initial seed", SeedApprovalID)
	}

	tl, err := metrics.NewStore(cfg.Home.DB).Timeline(ctx, ConvBuilding, cfg.Now)
	if err != nil {
		t.Fatalf("Timeline(%s): %v", ConvBuilding, err)
	}
	if len(tl.Spans) < 3 {
		t.Fatalf("expected >= 3 timeline spans on %s, got %d", ConvBuilding, len(tl.Spans))
	}

	repos, err := ensureProjectRepos(cfg.Home.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := release.LedgerOf(cfg.Home, ProjectBakery).LoadChecks(repos[ProjectBakery].StagingTree); err != nil || !ok {
		t.Fatalf("expected release checks for %s tree %s (ok=%v, err=%v)", ProjectBakery, repos[ProjectBakery].StagingTree, ok, err)
	}

	// Simulate the approval aging past the 30-minute WaitTimeout, then restart (re-seed).
	if _, err := cfg.Home.DB.ExecIdem(ctx, `UPDATE approvals SET asked_at = $1 WHERE id = $2`, time.Now().Add(-2*time.Hour).UTC(), SeedApprovalID); err != nil {
		t.Fatalf("backdate approval: %v", err)
	}
	if hasPending() {
		t.Fatal("expected backdated approval to expire before refresh")
	}
	cfg.Now = time.Now().UTC()
	res2, err := Seed(ctx, cfg)
	if err != nil {
		t.Fatalf("second Seed: %v", err)
	}
	if !res2.AlreadySeeded {
		t.Fatal("expected AlreadySeeded=true on second run")
	}
	if !hasPending() {
		t.Fatal("expected undecided seeded approval to be refreshed on restart")
	}

	// Once decided by a user, a restart must NOT reopen it.
	if err := approvals.Decide(cfg.Home, SeedApprovalID, approvals.Decision{
		Decision: approvals.Allow,
		By:       OperatorEmail,
	}); err != nil {
		t.Fatalf("approvals.Decide: %v", err)
	}
	if _, err := Seed(ctx, cfg); err != nil {
		t.Fatalf("third Seed: %v", err)
	}
	if hasPending() {
		t.Fatal("re-seeding must not reopen an already-decided approval")
	}
}
