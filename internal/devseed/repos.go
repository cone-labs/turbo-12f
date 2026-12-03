package devseed

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/gitio"
	"github.com/huyle-gradion/turbo-12f/internal/project"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/spec"
)

type repoInfo struct {
	Spec        repoSpec
	Dir         string
	MainSHA     string
	StagingSHA  string
	StagingTree string
}

type repoSpec struct {
	slug        string
	team        string
	projectType string
	stack       string
	repository  string
	readme      string
	commands    project.Commands
	globs       project.Globs
	changes     func() []spec.Change
}

var (
	webCommands = project.Commands{
		Install:      []string{"npm", "ci"},
		Build:        []string{"npm", "run", "build"},
		Lint:         []string{"npm", "run", "lint"},
		Typecheck:    []string{"npm", "run", "typecheck"},
		Unit:         []string{"npm", "test"},
		UnitFiles:    []string{"npm", "test", "--", "{files}"},
		DeployDryRun: []string{"npm", "run", "build"},
	}
	webGlobs = project.Globs{
		Source: []string{"src/**/*.ts", "src/**/*.tsx"},
		Test:   []string{"src/**/*.test.ts", "src/**/*.test.tsx"},
	}
	goCommands = project.Commands{
		Install:      []string{"go", "mod", "download"},
		Build:        []string{"go", "build", "./..."},
		Lint:         []string{"go", "vet", "./..."},
		Typecheck:    []string{"go", "vet", "./..."},
		Unit:         []string{"go", "test", "./..."},
		UnitFiles:    []string{"go", "test", "{files}"},
		DeployDryRun: []string{"go", "build", "./..."},
	}
	goGlobs = project.Globs{
		Source: []string{"**/*.go"},
		Test:   []string{"**/*_test.go"},
	}
)

var seededRepos = []repoSpec{
	{
		slug:        ProjectBakery,
		team:        TeamConeStudio,
		projectType: "web-blog",
		stack:       "react-vite",
		repository:  "cone-labs/bakery-blog",
		readme:      "# Bakery Blog\n\nLocal storefront and seasonal pastry menu.\n",
		commands:    webCommands,
		globs:       webGlobs,
		changes: func() []spec.Change {
			return []spec.Change{
				bakeryAllergenChange(ConvBuilding),
				bakeryCateringChange(ConvSignoff),
			}
		},
	},
	{
		slug:        ProjectBilling,
		team:        TeamConeStudio,
		projectType: "freeform",
		stack:       "go",
		repository:  "cone-labs/billing-api",
		readme:      "# Billing API\n\nInvoice reconciliation and webhook service.\n",
		commands:    goCommands,
		globs:       goGlobs,
		changes: func() []spec.Change {
			return []spec.Change{
				billingWebhookChange(ConvDelivered),
			}
		},
	},
	{
		slug:        ProjectLabNotes,
		team:        TeamSandboxLabs,
		projectType: "web-app",
		stack:       "react-vite",
		repository:  "cone-labs/lab-notes",
		readme:      "# Lab Notes\n\nInternal experiment scratchpad.\n",
		commands:    webCommands,
		globs:       webGlobs,
	},
}

func ensureProjectRepos(homeDir string) (map[string]repoInfo, error) {
	out := make(map[string]repoInfo, len(seededRepos))
	for _, s := range seededRepos {
		dir := record.ProjectDir(homeDir, s.slug)
		info, err := inspectRepo(s, dir)
		if err != nil {
			if err := os.RemoveAll(dir); err != nil {
				return nil, fmt.Errorf("devseed: clean broken repo %s: %w", s.slug, err)
			}
			if err := createSeedRepo(dir, s); err != nil {
				return nil, fmt.Errorf("devseed: repo %s: %w", s.slug, err)
			}
			info, err = inspectRepo(s, dir)
			if err != nil {
				return nil, fmt.Errorf("devseed: inspect repo %s: %w", s.slug, err)
			}
		}
		out[s.slug] = info
	}
	return out, nil
}

func createSeedRepo(dir string, s repoSpec) error {
	parent := filepath.Dir(dir)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	tmpDir, err := os.MkdirTemp(parent, ".devseed-"+s.slug+"-*")
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		if !ok {
			_ = os.RemoveAll(tmpDir)
		}
	}()

	if err := os.MkdirAll(filepath.Join(tmpDir, ".t12"), 0o755); err != nil {
		return err
	}
	if err := gitRun(tmpDir, "init", "-b", project.DefaultMainBranch); err != nil {
		return err
	}
	cfg := project.Project{
		Schema:     project.SchemaVersion,
		Name:       s.slug,
		Type:       s.projectType,
		Stack:      s.stack,
		Repository: s.repository,
		Branches: project.Branches{
			Main:    project.DefaultMainBranch,
			Staging: project.DefaultStagingBranch,
		},
		Delivery: project.Delivery{
			Target: "cloudflare-workers",
		},
		Commands: s.commands,
		Globs:    s.globs,
	}
	if err := writeJSON(filepath.Join(tmpDir, project.ConfigPath), cfg); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(tmpDir, project.PreferencesPath), project.DefaultPreferences()); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "README.md"), []byte(s.readme), 0o644); err != nil {
		return err
	}
	if err := gitRun(tmpDir, "add", "."); err != nil {
		return err
	}
	if err := gitRun(tmpDir, "commit", "-m", "chore: initial project scaffold"); err != nil {
		return err
	}
	if err := gitRun(tmpDir, "checkout", "-b", project.DefaultStagingBranch); err != nil {
		return err
	}
	notes := s.readme + "\nStaging snapshot for local factory testing.\n"
	if err := os.WriteFile(filepath.Join(tmpDir, "README.md"), []byte(notes), 0o644); err != nil {
		return err
	}
	if s.changes != nil {
		for _, ch := range s.changes() {
			if _, err := spec.Write(tmpDir, ch); err != nil {
				return fmt.Errorf("write spec %s: %w", ch.ID, err)
			}
		}
	}
	if err := gitRun(tmpDir, "add", "."); err != nil {
		return err
	}
	if err := gitRun(tmpDir, "commit", "-m", "feat: staging baseline"); err != nil {
		return err
	}
	if err := gitRun(tmpDir, "checkout", project.DefaultMainBranch); err != nil {
		return err
	}
	if err := os.Rename(tmpDir, dir); err != nil {
		return err
	}
	ok = true
	return nil
}

func inspectRepo(s repoSpec, dir string) (repoInfo, error) {
	if !gitio.Exec.IsRepo(dir) {
		return repoInfo{}, fmt.Errorf("%s is not a git repository", dir)
	}
	mainSHA, err := gitio.Exec.RevParse(dir, project.DefaultMainBranch)
	if err != nil {
		return repoInfo{}, err
	}
	stagingSHA, err := gitio.Exec.RevParse(dir, project.DefaultStagingBranch)
	if err != nil {
		return repoInfo{}, err
	}
	stagingTree, err := gitio.Exec.RevParse(dir, project.DefaultStagingBranch+"^{tree}")
	if err != nil {
		return repoInfo{}, err
	}
	return repoInfo{
		Spec:        s,
		Dir:         dir,
		MainSHA:     mainSHA,
		StagingSHA:  stagingSHA,
		StagingTree: stagingTree,
	}, nil
}

func writeJSON(path string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	return os.WriteFile(path, raw, 0o644)
}

func gitRun(dir string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	argv := append([]string{"-C", dir}, gitio.Hardened...)
	argv = append(argv, "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false")
	argv = append(argv, args...)
	cmd := exec.CommandContext(ctx, "git", argv...)
	cmd.Env = append(os.Environ(),
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=Dev Seed",
		"GIT_AUTHOR_EMAIL=dev@local.test",
		"GIT_COMMITTER_NAME=Dev Seed",
		"GIT_COMMITTER_EMAIL=dev@local.test",
		"GIT_AUTHOR_DATE=2026-12-01T09:00:00Z",
		"GIT_COMMITTER_DATE=2026-12-01T09:00:00Z",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git %s: %w (%s)", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}
