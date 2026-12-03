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

type seededTeamSpec struct {
	slug        string
	name        string
	description string
	icon        string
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

var seededTeams = []seededTeamSpec{
	{
		slug:        TeamConeStudio,
		name:        "Cone Studio",
		description: "Primary local product studio workspace.",
		icon:        "preset:chequer",
	},
	{
		slug:        TeamSandboxLabs,
		name:        "Sandbox Labs",
		description: "Secondary workspace for testing team switching.",
		icon:        "preset:turbo",
	},
}

func seedAccess(cfg Config, repos map[string]repoInfo) (map[string]access.User, error) {
	acc := cfg.Access
	for _, u := range seededUsers {
		if _, err := acc.SignUp(u.email, access.SignUpOptions{
			Password:      DevPassword,
			FirstOperator: u.operator,
			Local:         true,
		}); err != nil {
			return nil, fmt.Errorf("devseed: signup %s: %w", u.email, err)
		}
		if _, err := acc.SaveProfile(u.email, access.UserProfile{
			DisplayName:      u.displayName,
			Role:             u.roleTitle,
			TradeoffPriority: "correctness",
			RiskTolerance:    "balanced",
			AskStyle:         "recommend",
		}, true); err != nil {
			return nil, fmt.Errorf("devseed: profile %s: %w", u.email, err)
		}
	}

	st, err := acc.Read()
	if err != nil {
		return nil, fmt.Errorf("devseed: read users: %w", err)
	}
	usersByEmail := make(map[string]access.User, len(seededUsers))
	for _, u := range st.Users {
		usersByEmail[u.Email] = u
	}

	for _, u := range seededUsers {
		userObj, ok := usersByEmail[u.email]
		if !ok {
			return nil, fmt.Errorf("devseed: missing seeded user %s", u.email)
		}
		if err := acc.SetHandle(userObj, u.handle); err != nil {
			return nil, fmt.Errorf("devseed: handle %s: %w", u.email, err)
		}
		if err := acc.SetAvatar(userObj, u.avatar); err != nil {
			return nil, fmt.Errorf("devseed: avatar %s: %w", u.email, err)
		}
		if err := acc.SavePublicProfile(u.email, access.PublicProfile{
			Bio:    u.bio,
			Pinned: u.pinned,
		}); err != nil {
			return nil, fmt.Errorf("devseed: public profile %s: %w", u.email, err)
		}
	}

	op := usersByEmail[OperatorEmail]
	alex := usersByEmail[MemberEmail]
	sam := usersByEmail[ClientEmail]
	casey := usersByEmail[RequesterEmail]

	for _, tm := range seededTeams {
		if _, err := acc.CreateTeam(op, tm.slug, tm.name, tm.description); err != nil {
			return nil, fmt.Errorf("devseed: create team %s: %w", tm.slug, err)
		}
		if err := acc.SetTeamIcon(op, tm.slug, tm.icon); err != nil {
			return nil, fmt.Errorf("devseed: icon %s: %w", tm.slug, err)
		}
	}

	if err := addAcceptedMember(acc, op, TeamConeStudio, alex, access.TeamDeveloper); err != nil {
		return nil, err
	}
	if err := addAcceptedMember(acc, op, TeamConeStudio, sam, access.TeamClient); err != nil {
		return nil, err
	}
	if err := addAcceptedMember(acc, op, TeamSandboxLabs, alex, access.TeamAdmin); err != nil {
		return nil, err
	}
	if _, _, err := acc.InviteTeamMember(op, TeamConeStudio, InviteeEmail, access.TeamDeveloper, access.InviteOptions{AllowCreate: true}); err != nil {
		return nil, fmt.Errorf("devseed: invite %s: %w", InviteeEmail, err)
	}
	if _, err := acc.RequestTeamAccess(casey, TeamConeStudio); err != nil {
		return nil, fmt.Errorf("devseed: join request %s: %w", RequesterEmail, err)
	}

	connectedAt := cfg.Now.Add(-21 * 24 * time.Hour).UTC().Format(time.RFC3339)
	for _, s := range seededRepos {
		ri := repos[s.slug]
		if err := cfg.Home.RegisterProject(record.ConnectedProject{
			Name:          s.slug,
			Team:          s.team,
			RepoDir:       ri.Dir,
			Repository:    s.repository,
			DefaultBranch: project.DefaultMainBranch,
			StagingBranch: project.DefaultStagingBranch,
			ConnectedAt:   connectedAt,
			ConnectedBy:   OperatorEmail,
		}); err != nil {
			return nil, fmt.Errorf("devseed: register project %s: %w", s.slug, err)
		}
		if err := acc.AssignProjectToTeam(op, s.slug, s.team); err != nil {
			return nil, fmt.Errorf("devseed: assign project %s to %s: %w", s.slug, s.team, err)
		}
	}
	return usersByEmail, nil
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
