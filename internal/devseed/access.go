package devseed

import (
	"fmt"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/access"
	"github.com/huyle-gradion/turbo-12f/internal/project"
	"github.com/huyle-gradion/turbo-12f/internal/record"
)

type seededUserSpec struct {
	email       string
	displayName string
	roleTitle   string
	handle      string
	avatar      string
	bio         string
	pinned      []string
	operator    bool
}

var seededUsers = []seededUserSpec{
	{
		email:       OperatorEmail,
		displayName: "Dev Operator",
		roleTitle:   "Factory Operator",
		handle:      "dev",
		avatar:      "preset:orchid-kerb",
		bio:         "Local factory operator testing UI, lanes, and release gates.",
		pinned:      []string{ProjectBakery, ProjectBilling},
		operator:    true,
	},
	{
		email:       MemberEmail,
		displayName: "Alex Rivera",
		roleTitle:   "Staff Engineer",
		handle:      "alex",
		avatar:      "preset:apex",
		bio:         "Builds backend services and reviews release readiness.",
		pinned:      []string{ProjectBilling},
	},
	{
		email:       ClientEmail,
		displayName: "Sam Chen",
		roleTitle:   "Bakery Owner",
		handle:      "sam",
		avatar:      "preset:podium",
		bio:         "Runs the neighborhood bakery and approves storefront changes.",
		pinned:      []string{ProjectBakery},
	},
	{
		email:       RequesterEmail,
		displayName: "Casey Lin",
		roleTitle:   "Product Designer",
		handle:      "casey",
		avatar:      "preset:slipstream",
		bio:         "Requesting access to Cone Studio for UI reviews.",
	},
}

func seedAccess(cfg Config, repos map[string]repoInfo) error {
	acc := cfg.Access
	usersByEmail := make(map[string]access.User, len(seededUsers))

	for _, u := range seededUsers {
		_, err := acc.SignUp(u.email, access.SignUpOptions{
			Password:      DevPassword,
			FirstOperator: u.operator,
			Local:         true,
		})
		if err != nil {
			return fmt.Errorf("devseed: signup %s: %w", u.email, err)
		}
		if _, err := acc.SaveProfile(u.email, access.UserProfile{
			DisplayName:      u.displayName,
			Role:             u.roleTitle,
			TradeoffPriority: "correctness",
			RiskTolerance:    "balanced",
			AskStyle:         "recommend",
		}, true); err != nil {
			return fmt.Errorf("devseed: profile %s: %w", u.email, err)
		}
		_, userObj, err := acc.SignInPassword(u.email, DevPassword)
		if err != nil {
			return fmt.Errorf("devseed: signin %s: %w", u.email, err)
		}
		if err := acc.SetHandle(userObj, u.handle); err != nil {
			return fmt.Errorf("devseed: handle %s: %w", u.email, err)
		}
		if err := acc.SetAvatar(userObj, u.avatar); err != nil {
			return fmt.Errorf("devseed: avatar %s: %w", u.email, err)
		}
		if err := acc.SavePublicProfile(u.email, access.PublicProfile{
			Bio:    u.bio,
			Pinned: u.pinned,
		}); err != nil {
			return fmt.Errorf("devseed: public profile %s: %w", u.email, err)
		}
		usersByEmail[u.email] = userObj
	}

	op := usersByEmail[OperatorEmail]
	alex := usersByEmail[MemberEmail]
	sam := usersByEmail[ClientEmail]
	casey := usersByEmail[RequesterEmail]

	if _, err := acc.CreateTeam(op, TeamConeStudio, "Cone Studio", "Primary local product studio workspace."); err != nil {
		return fmt.Errorf("devseed: create team %s: %w", TeamConeStudio, err)
	}
	if err := acc.SetTeamIcon(op, TeamConeStudio, "preset:chequer"); err != nil {
		return fmt.Errorf("devseed: icon %s: %w", TeamConeStudio, err)
	}
	if _, err := acc.CreateTeam(op, TeamSandboxLabs, "Sandbox Labs", "Secondary workspace for testing team switching."); err != nil {
		return fmt.Errorf("devseed: create team %s: %w", TeamSandboxLabs, err)
	}
	if err := acc.SetTeamIcon(op, TeamSandboxLabs, "preset:turbo"); err != nil {
		return fmt.Errorf("devseed: icon %s: %w", TeamSandboxLabs, err)
	}

	// Add alex (developer) and sam (client) to cone-studio; alex (admin) to sandbox-labs.
	if err := addAcceptedMember(acc, op, TeamConeStudio, alex, "developer"); err != nil {
		return err
	}
	if err := addAcceptedMember(acc, op, TeamConeStudio, sam, "client"); err != nil {
		return err
	}
	if err := addAcceptedMember(acc, op, TeamSandboxLabs, alex, access.TeamAdmin); err != nil {
		return err
	}

	// Pending invite for jordan@local.test on cone-studio.
	if _, _, err := acc.InviteTeamMember(op, TeamConeStudio, InviteeEmail, "developer", access.InviteOptions{AllowCreate: true}); err != nil {
		return fmt.Errorf("devseed: invite %s: %w", InviteeEmail, err)
	}

	// Pending join request from casey@local.test for cone-studio.
	if _, err := acc.RequestTeamAccess(casey, TeamConeStudio); err != nil {
		return fmt.Errorf("devseed: join request %s: %w", RequesterEmail, err)
	}

	// Register connected projects and assign each to its owning team.
	projectTeams := map[string]string{
		ProjectBakery:   TeamConeStudio,
		ProjectBilling:  TeamConeStudio,
		ProjectLabNotes: TeamSandboxLabs,
	}
	repoSlugs := map[string]string{
		ProjectBakery:   "cone-labs/bakery-blog",
		ProjectBilling:  "cone-labs/billing-api",
		ProjectLabNotes: "cone-labs/lab-notes",
	}
	connectedAt := cfg.Now.Add(-21 * 24 * time.Hour).UTC().Format(time.RFC3339)
	for _, spec := range seededRepos {
		ri := repos[spec.slug]
		team := projectTeams[spec.slug]
		if err := cfg.Home.RegisterProject(record.ConnectedProject{
			Name:          spec.slug,
			Team:          team,
			RepoDir:       ri.Dir,
			Repository:    repoSlugs[spec.slug],
			DefaultBranch: project.DefaultMainBranch,
			StagingBranch: project.DefaultStagingBranch,
			ConnectedAt:   connectedAt,
			ConnectedBy:   OperatorEmail,
		}); err != nil {
			return fmt.Errorf("devseed: register project %s: %w", spec.slug, err)
		}
		if err := acc.AssignProjectToTeam(op, spec.slug, team); err != nil {
			return fmt.Errorf("devseed: assign project %s to %s: %w", spec.slug, team, err)
		}
	}
	return nil
}

func addAcceptedMember(acc access.Store, by access.User, teamSlug string, target access.User, role string) error {
	_, inv, err := acc.InviteTeamMember(by, teamSlug, target.Email, role, access.InviteOptions{})
	if err != nil {
		return fmt.Errorf("devseed: invite %s to %s: %w", target.Email, teamSlug, err)
	}
	if err := acc.RespondToTeamInvite(target, teamSlug, inv.ID, true); err != nil {
		return fmt.Errorf("devseed: accept %s in %s: %w", target.Email, teamSlug, err)
	}
	return nil
}
