package ui

import (
	"errors"
	"fmt"
	"github.com/cone-labs/turbo-12f/internal/cloud/cloudstate"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/cone-labs/turbo-12f/internal/access"
	"github.com/cone-labs/turbo-12f/internal/project"
)

var plainKeys = []string{"autonomy.level", "autonomy.auto_resolve_technical", "tools.docs", "capacity.agent_slots", "budgets.diff_cap_lines", "qc.unit_timeout_s", "merge_policy.mode", "budgets.retry_tokens_per_task", "roles.default.model", "roles.default.thinking"}

type waiting struct {
	Name  string `json:"name"`
	Key   string `json:"key"`
	Value string `json:"value"`
	By    string `json:"by"`
	Why   string `json:"why"`
}

func (s *Server) projectWithState(w http.ResponseWriter, r *http.Request, v viewer) (string, string, access.State, bool) {
	name := r.PathValue("project")
	projects, archived, err := s.allProjects()
	if err != nil {
		s.fail(w, err)
		return "", "", access.State{}, false
	}
	repo, ok := projects[name]
	if !ok {
		if cp, isArch := archived[name]; isArch {
			repo = cp.RepoDir
			ok = true
		}
	}
	st, err := s.Access.Read()
	if err != nil {
		s.fail(w, err)
		return "", "", access.State{}, false
	}
	if st.RoleIn(v.User, name) == "" || !ok {
		notFound(w)
		return "", "", access.State{}, false
	}
	return name, repo, st, true
}

func (s *Server) projectOf(w http.ResponseWriter, r *http.Request, v viewer) (string, string, bool) {
	name, repo, _, ok := s.projectWithState(w, r, v)
	return name, repo, ok
}

func stagingConfig(repo string) (project.Config, error) {
	cfg, err := project.StagingConfig(repo)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return project.Config{}, errors.New(project.ConfigPath + " missing on staging")
		}
		if errors.Is(err, project.ErrConfigCheck) {
			return cfg, fmt.Errorf("staging's settings fail their check: %w", err)
		}
		return cfg, fmt.Errorf("reading staging's settings: %w", err)
	}
	return cfg, nil
}

func (s *Server) waitingChanges(repo string) ([]waiting, error) {
	changes, err := project.ConfigChanges(s.Home)
	if err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(repo)
	if err != nil {
		return nil, err
	}
	var out []waiting
	for name, c := range changes {
		if c.Status == "proposed" && (c.Repo == abs || (s.Cloud != nil && filepath.Base(c.Repo) == filepath.Base(abs))) {
			out = append(out, waiting{Name: name, Key: c.Key, Value: c.Value, By: c.By, Why: c.Why})
		}
	}
	slices.SortFunc(out, func(a, b waiting) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

type fieldView struct {
	Key      string   `json:"key"`
	File     string   `json:"file"`
	Kind     string   `json:"kind"`
	Help     string   `json:"help"`
	Enum     []string `json:"enum"`
	Min      int      `json:"min"`
	Max      int      `json:"max"`
	Safety   bool     `json:"safety"`
	Required bool     `json:"required"`
	Value    string   `json:"value"`
	Set      bool     `json:"set"`
}

type prefsPage struct {
	jobView
	Project      string      `json:"project"`
	Archived     bool        `json:"archived,omitempty"`
	ArchivedAt   string      `json:"archivedAt,omitempty"`
	Detailed     bool        `json:"detailed"`
	Fields       []fieldView `json:"fields"`
	Fixed        []string    `json:"fixed"`
	Waiting      []waiting   `json:"waiting"`
	SoleOperator bool        `json:"soleOperator"`
	CanManage    bool        `json:"canManage,omitempty"`
	EditableFile string      `json:"editableFile"`
}

func projectAdmins(st access.State, project string) int {
	n := 0
	for _, u := range st.Users {
		if st.CanManageProject(u, project) {
			n++
		}
	}
	return n
}

func (s *Server) prefsPage(w http.ResponseWriter, r *http.Request, v viewer) {
	name, repo, ok := s.projectOf(w, r, v)
	if !ok {
		return
	}
	var cfg project.Config
	var err error
	if s.Cloud != nil {
		var repoSlug, branch string
		if cp, found, _ := s.Home.FindProjectByName(name); found {
			repoSlug = cp.Repository
			branch = cp.StagingBranch
		}
		var hasCfg bool
		cfg, hasCfg, err = s.Cloud.ReadProjectConfig(s.Home, name, repoSlug, branch)
		if err == nil && !hasCfg {
			err = errors.New(project.ConfigPath + " missing on staging")
		}
	} else {
		cfg, err = stagingConfig(repo)
	}
	if err != nil {
		s.fail(w, err)
		return
	}
	fields, err := cfg.Fields()
	if err != nil {
		s.fail(w, err)
		return
	}
	if !detailed(r) {
		fields = slices.DeleteFunc(fields, func(f project.Field) bool {
			return f.File != project.PreferencesPath || !slices.Contains(plainKeys, f.Key)
		})
	}
	changes, err := s.waitingChanges(repo)
	if err != nil {
		s.fail(w, err)
		return
	}
	st, err := s.Access.Read()
	if err != nil {
		s.fail(w, err)
		return
	}
	jb := s.cloudJob(cloudstate.ProjectSlot(name))
	page := prefsPage{jobView: jobView{Busy: jb.isRunning, Failed: jb.failed, FailedLines: jb.failureLines()}, Project: name, Detailed: detailed(r),
		Fields: make([]fieldView, 0, len(fields)), Fixed: project.FixedRules, Waiting: []waiting{},
		SoleOperator: projectAdmins(st, name) == 1, CanManage: st.CanManageProject(v.User, name), EditableFile: project.PreferencesPath}
	if cp, found, _ := s.Home.FindProjectByName(name); found && cp.Archived {
		page.Archived = true
		page.ArchivedAt = cp.ArchivedAt
	}
	if page.Fixed == nil {
		page.Fixed = []string{}
	}
	if changes != nil {
		page.Waiting = changes
	}
	for _, f := range fields {
		page.Fields = append(page.Fields, fieldView{Key: f.Key, File: f.File, Kind: f.Kind, Help: f.Help, Enum: f.Enum, Min: f.Min,
			Max: f.Max, Safety: f.Safety, Required: f.Required, Value: f.Value, Set: f.Set})
	}
	writeJSON(w, http.StatusOK, page)
}

func (s *Server) setPref(w http.ResponseWriter, r *http.Request, v viewer) {
	name, repo, st, ok := s.projectWithState(w, r, v)
	if !ok {
		return
	}
	if !st.CanManageProject(v.User, name) {
		deny(w, http.StatusForbidden, lacks(st.RoleIn(v.User, name), "change the project's settings", "Admin"))
		return
	}
	key, value, why := r.PostFormValue("key"), strings.TrimSpace(r.PostFormValue("value")), strings.TrimSpace(r.PostFormValue("why"))
	if why == "" {
		s.reply(w, errors.New("say why, for the decision record"))
		return
	}
	if s.Cloud != nil {
		repoSlug := ""
		if cp, found, _ := s.Home.FindProjectByName(name); found {
			repoSlug = cp.Repository
		}
		s.reply(w, s.Cloud.Dispatch(s.Home, cloudstate.DispatchRequest{
			Slot: cloudstate.ProjectSlot(name), Action: cloudstate.ActionConfigSet, Project: name, Repo: repoSlug, Actor: v.User.Email,
			Args: map[string]string{"key": key, "value": value, "why": why},
		}))
		return
	}
	s.reply(w, s.start(localSlot(cloudstate.ProjectSlot(name)).as(v.User.Email), "", jobSlot{}, "config", "set", "--repo", repo, "--home", s.Home.Dir,
		"--key", key, "--value", value, "--by", v.User.Email, "--why", why))
}

func (s *Server) decidePref(w http.ResponseWriter, r *http.Request, v viewer) {
	name, repo, st, ok := s.projectWithState(w, r, v)
	if !ok {
		return
	}
	if !st.CanManageProject(v.User, name) {
		deny(w, http.StatusForbidden, lacks(st.RoleIn(v.User, name), "decide a safety-group change", "Admin"))
		return
	}
	verb, proposal, why := r.PostFormValue("decision"), r.PostFormValue("proposal"), strings.TrimSpace(r.PostFormValue("why"))
	if verb != "approve" && verb != "reject" {
		deny(w, http.StatusBadRequest, "approve or reject")
		return
	}
	changes, err := s.waitingChanges(repo)
	if err != nil {
		s.fail(w, err)
		return
	}
	i := slices.IndexFunc(changes, func(c waiting) bool { return c.Name == proposal })
	if i < 0 {
		notFound(w)
		return
	}
	if why == "" {
		s.reply(w, errors.New("say why, for the decision record"))
		return
	}
	if changes[i].By == v.User.Email && verb == "approve" {
		if projectAdmins(st, name) > 1 {
			s.reply(w, errors.New("another Admin approves a safety-group change you made"))
			return
		}
		if r.PostFormValue("confirm") != "1" {
			s.reply(w, errors.New("you are the only Admin: tick the box to confirm your own safety-group change"))
			return
		}
	}
	if s.Cloud != nil {
		repoSlug := ""
		if cp, found, _ := s.Home.FindProjectByName(name); found {
			repoSlug = cp.Repository
		}
		s.reply(w, s.Cloud.Dispatch(s.Home, cloudstate.DispatchRequest{
			Slot: cloudstate.ProjectSlot(name), Action: cloudstate.ActionConfigDecide, Project: name, Repo: repoSlug, Actor: v.User.Email,
			Args: map[string]string{"verb": verb, "proposal": proposal, "why": why},
		}))
		return
	}
	s.reply(w, s.start(localSlot(cloudstate.ProjectSlot(name)).as(v.User.Email), "", jobSlot{}, "config", verb, "--home", s.Home.Dir, "--proposal", proposal,
		"--by", v.User.Email, "--why", why, "--operator-checked"))
}
