package devseed

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/access"
	"github.com/huyle-gradion/turbo-12f/internal/db"
	"github.com/huyle-gradion/turbo-12f/internal/feedbackdb"
	"github.com/huyle-gradion/turbo-12f/internal/record"
)

const (
	DevPassword = "dev-pass-1234"

	OperatorEmail  = "dev@local.test"
	MemberEmail    = "alex@local.test"
	ClientEmail    = "sam@local.test"
	RequesterEmail = "casey@local.test"
	InviteeEmail   = "jordan@local.test"

	TeamConeStudio  = "cone-studio"
	TeamSandboxLabs = "sandbox-labs"

	ProjectBakery   = "bakery-blog"
	ProjectBilling  = "billing-api"
	ProjectLabNotes = "lab-notes"

	ConvAsking    = "r-20261201-090000-0001"
	ConvMockUI    = "r-20261201-090000-0002"
	ConvBuilding  = "r-20261201-090000-0003"
	ConvSignoff   = "r-20261201-090000-0004"
	ConvDelivered = "r-20261201-090000-0005"
	ConvDrafting  = "r-20261201-090000-0006"

	SeedApprovalID = "1796120000000000000-000001"

	sentinelKind = "devseed"
	sentinelKey  = "v1"
)

type Config struct {
	Home     record.Home
	Access   access.Store
	Feedback *feedbackdb.Store
	Now      time.Time
}

type Result struct {
	AlreadySeeded bool
	Users         int
	Teams         int
	Projects      int
	Conversations int
	BoardIssues   int
	EnvVars       int
	FeedbackItems int
}

type sentinelDoc struct {
	Version  int    `json:"version"`
	SeededAt string `json:"seeded_at"`
}

func Seed(ctx context.Context, cfg Config) (Result, error) {
	if cfg.Home.DB == nil {
		return Result{}, errors.New("devseed: Home.DB is nil")
	}
	if cfg.Now.IsZero() {
		cfg.Now = time.Now().UTC()
	}
	if cfg.Access.DB == nil {
		cfg.Access = access.Open(cfg.Home.DB)
	}

	seeded, err := isAlreadySeeded(ctx, cfg)
	if err != nil {
		return Result{}, err
	}
	if seeded {
		if _, err := ensureProjectRepos(cfg.Home.Dir); err != nil {
			return Result{}, err
		}
		if err := refreshUndecidedApproval(cfg); err != nil {
			return Result{}, err
		}
		if _, err := seedScopedRules(ctx, cfg); err != nil {
			return Result{}, err
		}
		return Result{AlreadySeeded: true}, nil
	}

	repos, err := ensureProjectRepos(cfg.Home.Dir)
	if err != nil {
		return Result{}, err
	}
	users, err := seedAccess(cfg, repos)
	if err != nil {
		return Result{}, err
	}
	convCount, err := seedConversations(ctx, cfg, repos, users[OperatorEmail])
	if err != nil {
		return Result{}, err
	}
	boardCount, envCount, feedbackCount, err := seedExtras(ctx, cfg)
	if err != nil {
		return Result{}, err
	}
	if _, err := seedRuleSuggestions(cfg); err != nil {
		return Result{}, err
	}
	if _, err := seedScopedRules(ctx, cfg); err != nil {
		return Result{}, err
	}
	if _, err := cfg.Home.DB.PutDoc(ctx, sentinelKind, sentinelKey, sentinelDoc{
		Version:  1,
		SeededAt: cfg.Now.UTC().Format(time.RFC3339),
	}, 0); err != nil {
		return Result{}, fmt.Errorf("devseed: write sentinel: %w", err)
	}
	return Result{
		Users:         len(seededUsers),
		Teams:         len(seededTeams),
		Projects:      len(seededRepos),
		Conversations: convCount,
		BoardIssues:   boardCount,
		EnvVars:       envCount,
		FeedbackItems: feedbackCount,
	}, nil
}

func isAlreadySeeded(ctx context.Context, cfg Config) (bool, error) {
	_, err := cfg.Home.DB.GetDoc(ctx, sentinelKind, sentinelKey)
	if err == nil {
		return true, nil
	}
	if !errors.Is(err, db.ErrNotFound) {
		return false, fmt.Errorf("devseed: read sentinel: %w", err)
	}
	st, err := cfg.Access.Read()
	if err != nil {
		return false, err
	}
	for _, u := range st.Users {
		if u.Email == OperatorEmail {
			return false, errors.New("devseed: database has partial seed data without completion sentinel; run scripts/dev.sh --reset to re-seed fresh")
		}
	}
	return false, nil
}

func MintDevLoginLink(acc access.Store, baseURL string) (string, error) {
	token, ok, err := acc.ReplaceSignInLink(OperatorEmail)
	if err != nil {
		return "", err
	}
	if !ok || token == "" {
		return "", fmt.Errorf("devseed: could not mint sign-in link for %s", OperatorEmail)
	}
	return strings.TrimRight(baseURL, "/") + "/link?t=" + url.QueryEscape(token), nil
}
