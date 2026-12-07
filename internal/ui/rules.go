package ui

import (
	"cmp"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/access"
	"github.com/huyle-gradion/turbo-12f/internal/db"
	"github.com/huyle-gradion/turbo-12f/internal/rollup"
	"github.com/huyle-gradion/turbo-12f/internal/rules"
)

const maxRuleBodyBytes = 16 << 10

type teamRulesPage struct {
	Team      string       `json:"team"`
	CanManage bool         `json:"canManage"`
	Rules     []rules.Rule `json:"rules"`
}

type projectRulesPage struct {
	Project        string       `json:"project"`
	TeamSlug       string       `json:"teamSlug,omitempty"`
	TeamName       string       `json:"teamName,omitempty"`
	CanManage      bool         `json:"canManage"`
	InheritedRules []rules.Rule `json:"inheritedRules"`
	Rules          []rules.Rule `json:"rules"`
}

type createRuleInput struct {
	Title          string `json:"title"`
	Description    string `json:"description"`
	Severity       string `json:"severity"`
	Enabled        *bool  `json:"enabled"`
	SourceProposal string `json:"sourceProposal"`
}

type updateRuleInput struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Severity    *string `json:"severity"`
	Enabled     *bool   `json:"enabled"`
}

func (s *Server) ruleNow() time.Time {
	if s.Access.Now != nil {
		return s.Access.Now()
	}
	return time.Now()
}

func decodeRuleJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxRuleBodyBytes)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		deny(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

func (s *Server) teamRuleScope(w http.ResponseWriter, r *http.Request, v viewer, requireManage bool) (string, bool, bool) {
	slug := strings.TrimSpace(r.PathValue("team"))
	st, err := s.Access.Read()
	if err != nil {
		s.fail(w, err)
		return "", false, false
	}
	if _, ok := st.Workspaces[slug]; !ok || !st.CanSeeTeam(v.User, slug) {
		notFound(w)
		return "", false, false
	}
	if st.TeamRole(v.User, slug) == access.TeamClient {
		deny(w, http.StatusForbidden, teamOnlyMessage)
		return "", false, false
	}
	canManage := st.CanManageTeam(v.User, slug)
	if requireManage && !canManage {
		deny(w, http.StatusForbidden, "only a team admin can manage team rules")
		return "", false, false
	}
	return slug, canManage, true
}

func (s *Server) teamRulesPage(w http.ResponseWriter, r *http.Request, v viewer) {
	slug, canManage, ok := s.teamRuleScope(w, r, v, false)
	if !ok {
		return
	}
	list, err := rules.List(r.Context(), s.Home.DB, rules.ScopeTeam, slug)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, teamRulesPage{Team: slug, CanManage: canManage, Rules: list})
}

func (s *Server) createTeamRule(w http.ResponseWriter, r *http.Request, v viewer) {
	if slug, _, ok := s.teamRuleScope(w, r, v, true); ok {
		s.handleCreateRule(w, r, v, rules.ScopeTeam, slug)
	}
}

func (s *Server) updateTeamRule(w http.ResponseWriter, r *http.Request, v viewer) {
	if slug, _, ok := s.teamRuleScope(w, r, v, true); ok {
		s.handleUpdateRule(w, r, v, rules.ScopeTeam, slug, strings.TrimSpace(r.PathValue("id")))
	}
}

func (s *Server) deleteTeamRule(w http.ResponseWriter, r *http.Request, v viewer) {
	if slug, _, ok := s.teamRuleScope(w, r, v, true); ok {
		s.handleDeleteRule(w, r, rules.ScopeTeam, slug, strings.TrimSpace(r.PathValue("id")))
	}
}

func (s *Server) projectRulesPage(w http.ResponseWriter, r *http.Request, v viewer) {
	name, _, st, ok := s.projectWithState(w, r, v)
	if !ok {
		return
	}
	list, err := rules.List(r.Context(), s.Home.DB, rules.ScopeProject, name)
	if err != nil {
		s.fail(w, err)
		return
	}
	inherited := []rules.Rule{}
	var teamSlug, teamName string
	if wt, hasTeam := st.TeamOfProject(name); hasTeam {
		teamSlug = wt.Slug
		teamName = wt.Name
		inherited, err = rules.List(r.Context(), s.Home.DB, rules.ScopeTeam, wt.Slug)
		if err != nil {
			s.fail(w, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, projectRulesPage{
		Project:        name,
		TeamSlug:       teamSlug,
		TeamName:       teamName,
		CanManage:      st.CanManageProject(v.User, name),
		InheritedRules: inherited,
		Rules:          list,
	})
}

func (s *Server) createProjectRule(w http.ResponseWriter, r *http.Request, v viewer) {
	name, _, st, ok := s.projectWithState(w, r, v)
	if !ok {
		return
	}
	if !st.CanManageProject(v.User, name) {
		deny(w, http.StatusForbidden, "only a team admin can manage project rules")
		return
	}
	s.handleCreateRule(w, r, v, rules.ScopeProject, name)
}

func (s *Server) updateProjectRule(w http.ResponseWriter, r *http.Request, v viewer) {
	name, _, st, ok := s.projectWithState(w, r, v)
	if !ok {
		return
	}
	if !st.CanManageProject(v.User, name) {
		deny(w, http.StatusForbidden, "only a team admin can manage project rules")
		return
	}
	s.handleUpdateRule(w, r, v, rules.ScopeProject, name, strings.TrimSpace(r.PathValue("id")))
}

func (s *Server) deleteProjectRule(w http.ResponseWriter, r *http.Request, v viewer) {
	name, _, st, ok := s.projectWithState(w, r, v)
	if !ok {
		return
	}
	if !st.CanManageProject(v.User, name) {
		deny(w, http.StatusForbidden, "only a team admin can manage project rules")
		return
	}
	s.handleDeleteRule(w, r, rules.ScopeProject, name, strings.TrimSpace(r.PathValue("id")))
}

func (s *Server) handleCreateRule(w http.ResponseWriter, r *http.Request, v viewer, scope, scopeID string) {
	var in createRuleInput
	if !decodeRuleJSON(w, r, &in) {
		return
	}
	title := strings.TrimSpace(in.Title)
	desc := strings.TrimSpace(in.Description)
	severity := strings.TrimSpace(in.Severity)
	if severity == "" {
		severity = rules.SeverityAdvisory
	}
	if title == "" {
		deny(w, http.StatusBadRequest, "title is required")
		return
	}
	if len(title) > rules.MaxTitleLen {
		deny(w, http.StatusBadRequest, "title is too long")
		return
	}
	if desc == "" {
		deny(w, http.StatusBadRequest, "description is required")
		return
	}
	if len(desc) > rules.MaxDescLen {
		deny(w, http.StatusBadRequest, "description is too long")
		return
	}
	if !rules.ValidSeverity(severity) {
		deny(w, http.StatusBadRequest, "severity must be advisory or blocking")
		return
	}
	sourceProposal := strings.TrimSpace(in.SourceProposal)
	if len(sourceProposal) > maxSuggestionNameLen {
		deny(w, http.StatusBadRequest, "sourceProposal is too long")
		return
	}
	enabled := true
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	id, err := rules.NewID()
	if err != nil {
		s.fail(w, err)
		return
	}
	now := s.ruleNow().UTC().Format(time.RFC3339)
	rule := rules.Rule{
		ID:             id,
		Scope:          scope,
		ScopeID:        scopeID,
		Title:          title,
		Description:    desc,
		Severity:       severity,
		Enabled:        enabled,
		SourceProposal: sourceProposal,
		CreatedBy:      v.User.Email,
		UpdatedBy:      v.User.Email,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if _, err := rules.Put(r.Context(), s.Home.DB, rule, db.Any); err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, rule)
}

func (s *Server) handleUpdateRule(w http.ResponseWriter, r *http.Request, v viewer, scope, scopeID, id string) {
	if !rules.ValidID(id) {
		notFound(w)
		return
	}
	var in updateRuleInput
	if !decodeRuleJSON(w, r, &in) {
		return
	}
	key := rules.Key(scope, scopeID, id)
	doc, err := s.Home.DB.GetDoc(r.Context(), rules.DocKind, key)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			notFound(w)
			return
		}
		s.fail(w, err)
		return
	}
	var rule rules.Rule
	if err := doc.Decode(&rule); err != nil {
		s.fail(w, err)
		return
	}
	if rule.Scope != scope || rule.ScopeID != scopeID {
		notFound(w)
		return
	}
	if in.Title != nil {
		title := strings.TrimSpace(*in.Title)
		if title == "" {
			deny(w, http.StatusBadRequest, "title is required")
			return
		}
		if len(title) > rules.MaxTitleLen {
			deny(w, http.StatusBadRequest, "title is too long")
			return
		}
		rule.Title = title
	}
	if in.Description != nil {
		desc := strings.TrimSpace(*in.Description)
		if desc == "" {
			deny(w, http.StatusBadRequest, "description is required")
			return
		}
		if len(desc) > rules.MaxDescLen {
			deny(w, http.StatusBadRequest, "description is too long")
			return
		}
		rule.Description = desc
	}
	if in.Severity != nil {
		sev := strings.TrimSpace(*in.Severity)
		if !rules.ValidSeverity(sev) {
			deny(w, http.StatusBadRequest, "severity must be advisory or blocking")
			return
		}
		rule.Severity = sev
	}
	if in.Enabled != nil {
		rule.Enabled = *in.Enabled
	}
	rule.UpdatedBy = v.User.Email
	rule.UpdatedAt = s.ruleNow().UTC().Format(time.RFC3339)
	if _, err := s.Home.DB.PutDoc(r.Context(), rules.DocKind, key, rule, doc.Rev); errors.Is(err, db.ErrRevMismatch) {
		deny(w, http.StatusConflict, "This rule changed. Reload the page and try again.")
		return
	} else if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rule)
}

func (s *Server) handleDeleteRule(w http.ResponseWriter, r *http.Request, scope, scopeID, id string) {
	if !rules.ValidID(id) {
		notFound(w)
		return
	}
	key := rules.Key(scope, scopeID, id)
	doc, err := s.Home.DB.GetDoc(r.Context(), rules.DocKind, key)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			notFound(w)
			return
		}
		s.fail(w, err)
		return
	}
	var rule rules.Rule
	if err := doc.Decode(&rule); err != nil {
		s.fail(w, err)
		return
	}
	if rule.Scope != scope || rule.ScopeID != scopeID {
		notFound(w)
		return
	}
	if err := s.Home.DB.DeleteDoc(r.Context(), rules.DocKind, key); err != nil {
		s.fail(w, err)
		return
	}
	okJSON(w)
}

func markAppliedProposals(proposals []rollup.ProposalRow, sets ...[]rules.Rule) {
	applied := map[string]bool{}
	for _, list := range sets {
		for _, r := range list {
			if r.SourceProposal != "" {
				applied[r.SourceProposal] = true
			}
		}
	}
	if len(applied) == 0 {
		return
	}
	for i, p := range proposals {
		if p.Status != "proposed" && p.Status != "pending" {
			continue
		}
		key := cmp.Or(p.Name, p.Rule, p.Kind)
		if applied[key] {
			proposals[i].Status = "applied"
		}
	}
}
