package devseed

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/huyle-gradion/turbo-12f/internal/project"
	"github.com/huyle-gradion/turbo-12f/internal/record"
)

type repoInfo struct {
	Slug        string
	Dir         string
	MainSHA     string
	StagingSHA  string
	StagingTree string
}

type repoSpec struct {
	slug        string
	projectType string
	stack       string
	repository  string
	readme      string
}

var seededRepos = []repoSpec{
	{
		slug:        ProjectBakery,
		projectType: "web-blog",
		stack:       "react-vite",
		repository:  "cone-labs/bakery-blog",
		readme:      "# Bakery Blog\n\nLocal storefront and seasonal pastry menu.\n",
	},
	{
		slug:        ProjectBilling,
		projectType: "freeform",
		stack:       "go",
		repository:  "cone-labs/billing-api",
		readme:      "# Billing API\n\nInvoice reconciliation and webhook service.\n",
	},
	{
		slug:        ProjectLabNotes,
		projectType: "web-app",
		stack:       "react-vite",
		repository:  "cone-labs/lab-notes",
		readme:      "# Lab Notes\n\nInternal experiment scratchpad.\n",
	},
}

func ensureProjectRepos(homeDir string) (map[string]repoInfo, error) {
	out := make(map[string]repoInfo, len(seededRepos))
	for _, spec := range seededRepos {
		dir := record.ProjectDir(homeDir, spec.slug)
		if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
			if err := createSeedRepo(dir, spec); err != nil {
				return nil, fmt.Errorf("devseed: repo %s: %w", spec.slug, err)
			}
		}
		info, err := inspectRepo(spec.slug, dir)
		if err != nil {
			return nil, fmt.Errorf("devseed: inspect repo %s: %w", spec.slug, err)
		}
		out[spec.slug] = info
	}
	return out, nil
}

func createSeedRepo(dir string, spec repoSpec) error {
	if err := os.MkdirAll(filepath.Join(dir, ".t12"), 0o755); err != nil {
		return err
	}
	if err := gitRun(dir, "init", "-b", project.DefaultMainBranch); err != nil {
		return err
	}
	cfg := project.Project{
		Schema:     project.SchemaVersion,
		Name:       spec.slug,
		Type:       spec.projectType,
		Stack:      spec.stack,
		Repository: spec.repository,
		Branches: project.Branches{
			Main:    project.DefaultMainBranch,
			Staging: project.DefaultStagingBranch,
		},
		Delivery: project.Delivery{
			Target: "cloudflare-workers",
		},
		Commands: project.Commands{
			Install:      []string{"npm", "ci"},
			Build:        []string{"npm", "run", "build"},
			Lint:         []string{"npm", "run", "lint"},
			Typecheck:    []string{"npm", "run", "typecheck"},
			Unit:         []string{"npm", "test"},
			UnitFiles:    []string{"npm", "test", "--", "{files}"},
			DeployDryRun: []string{"npm", "run", "build"},
		},
		Globs: project.Globs{
			Source: []string{"src/**/*.ts", "src/**/*.tsx"},
			Test:   []string{"src/**/*.test.ts", "src/**/*.test.tsx"},
		},
	}
	prefs := project.DefaultPreferences()
	if err := writeJSON(filepath.Join(dir, project.ConfigPath), cfg); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(dir, project.PreferencesPath), prefs); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte(spec.readme), 0o644); err != nil {
		return err
	}
	if err := gitRun(dir, "add", "."); err != nil {
		return err
	}
	if err := gitRun(dir, "commit", "-m", "chore: initial project scaffold"); err != nil {
		return err
	}
	if err := gitRun(dir, "checkout", "-b", project.DefaultStagingBranch); err != nil {
		return err
	}
	notes := spec.readme + "\nStaging snapshot for local factory testing.\n"
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte(notes), 0o644); err != nil {
		return err
	}
	if err := gitRun(dir, "add", "README.md"); err != nil {
		return err
	}
	if err := gitRun(dir, "commit", "-m", "feat: staging baseline"); err != nil {
		return err
	}
	return gitRun(dir, "checkout", project.DefaultMainBranch)
}

func inspectRepo(slug, dir string) (repoInfo, error) {
	mainSHA, err := gitOut(dir, "rev-parse", project.DefaultMainBranch)
	if err != nil {
		return repoInfo{}, err
	}
	stagingSHA, err := gitOut(dir, "rev-parse", project.DefaultStagingBranch)
	if err != nil {
		return repoInfo{}, err
	}
	stagingTree, err := gitOut(dir, "rev-parse", project.DefaultStagingBranch+"^{tree}")
	if err != nil {
		return repoInfo{}, err
	}
	return repoInfo{
		Slug:        slug,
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
	_, err := gitOut(dir, args...)
	return err
}

func gitOut(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Dev Seed",
		"GIT_AUTHOR_EMAIL=dev@local.test",
		"GIT_COMMITTER_NAME=Dev Seed",
		"GIT_COMMITTER_EMAIL=dev@local.test",
		"GIT_AUTHOR_DATE=2026-12-01T09:00:00Z",
		"GIT_COMMITTER_DATE=2026-12-01T09:00:00Z",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s: %w (%s)", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}
