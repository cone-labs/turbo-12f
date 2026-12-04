package ui

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/access"
	"github.com/huyle-gradion/turbo-12f/internal/db"
	"github.com/huyle-gradion/turbo-12f/internal/rollup"
)

const (
	scopedRuleDocKind    = "rule"
	ruleScopeTeam        = "team"
	ruleScopeProject     = "project"
	ruleSeverityAdvisory = "advisory"
	ruleSeverityBlocking = "blocking"
	maxRuleBodyBytes     = 16 << 10
	maxRuleTitleLen      = 200
	maxRuleDescLen       = 4000
)

type scopedRule struct {
	ID             string `json:"id"`
	Scope          string `json:"scope"`
	ScopeID        string `json:"scopeId"`
	Title          string `json:"title"`
	Description    string `json:"description"`
	Severity       string `json:"severity"`
	Enabled        bool   `json:"enabled"`
	SourceProposal string `json:"sourceProposal,omitempty"`
	CreatedBy      string `json:"createdBy"`
	UpdatedBy      string `json:"updatedBy"`
	CreatedAt      string `json:"createdAt"`
	UpdatedAt      string `json:"updatedAt"`
}

type teamRulesPage struct {
	Team      string       `json:"team"`
	CanManage bool         `json:"canManage"`
	Rules     []scopedRule `json:"rules"`
}

type projectRulesPage struct {
	Project        string       `json:"project"`
	TeamSlug       string       `json:"teamSlug,omitempty"`
	TeamName       string       `json:"teamName,omitempty"`
	CanManage      bool         `json:"canManage"`
	InheritedRules []scopedRule `json:"inheritedRules"`
	Rules          []scopedRule `json:"rules"`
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

func rulePrefix(scope, scopeID string) string {
	return scope + "/" + scopeID + "/"
}

func ruleDocKey(scope, scopeID, id string) string {
	return rulePrefix(scope, scopeID) + id
}

func validRuleID(id string) bool {
	if id == "" || len(id) > 64 || strings.Contains(id, "/") || strings.Contains(id, "..") {
		return false
	}
	for _, r := range id {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

func newRuleID() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return "rule-" + hex.EncodeToString(b[:]), nil
}

func validRuleSeverity(s string) bool {
	return s == ruleSeverityAdvisory || s == ruleSeverityBlocking
}

func (s *Server) ruleNow() time.Time {
	if s.Access.Now != nil {
		return s.Access.Now()
	}
	return time.Now()
}

func (s *Server) listScopedRules(ctx context.Context, scope, scopeID string) ([]scopedRule, error) {
	if s.Home.DB == nil {
		return []scopedRule{}, nil
	}
	docs, err := s.Home.DB.ListDocs(ctx, scopedRuleDocKind, rulePrefix(scope, scopeID))
	if err != nil {
		return nil, err
	}
	out := make([]scopedRule, 0, len(docs))
	for _, d := range docs {
		var r scopedRule
		if err := d.Decode(&r); err != nil {
			return nil, err
		}
		if r.Scope != scope || r.ScopeID != scopeID {
			continue
		}
		out = append(out, r)
	}
	slices.SortFunc(out, func(a, b scopedRule) int {
		return cmp.Or(cmp.Compare(a.CreatedAt, b.CreatedAt), cmp.Compare(a.ID, b.ID))
	})
	return out, nil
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
	rules, err := s.listScopedRules(r.Context(), ruleScopeTeam, slug)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, teamRulesPage{Team: slug, CanManage: canManage, Rules: rules})
}

func (s *Server) createTeamRule(w http.ResponseWriter, r *http.Request, v viewer) {
	if slug, _, ok := s.teamRuleScope(w, r, v, true); ok {
		s.handleCreateRule(w, r, v, ruleScopeTeam, slug)
	}
}

func (s *Server) updateTeamRule(w http.ResponseWriter, r *http.Request, v viewer) {
	if slug, _, ok := s.teamRuleScope(w, r, v, true); ok {
		s.handleUpdateRule(w, r, v, ruleScopeTeam, slug, strings.TrimSpace(r.PathValue("id")))
	}
}

func (s *Server) deleteTeamRule(w http.ResponseWriter, r *http.Request, v viewer) {
	if slug, _, ok := s.teamRuleScope(w, r, v, true); ok {
		s.handleDeleteRule(w, r, ruleScopeTeam, slug, strings.TrimSpace(r.PathValue("id")))
	}
}

func (s *Server) projectRulesPage(w http.ResponseWriter, r *http.Request, v viewer) {
	name, _, st, ok := s.projectWithState(w, r, v)
	if !ok {
		return
	}
	rules, err := s.listScopedRules(r.Context(), ruleScopeProject, name)
	if err != nil {
		s.fail(w, err)
		return
	}
	inherited := []scopedRule{}
	var teamSlug, teamName string
	if wt, hasTeam := st.TeamOfProject(name); hasTeam {
		teamSlug = wt.Slug
		teamName = wt.Name
		inherited, err = s.listScopedRules(r.Context(), ruleScopeTeam, wt.Slug)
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
		Rules:          rules,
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
	s.handleCreateRule(w, r, v, ruleScopeProject, name)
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
	s.handleUpdateRule(w, r, v, ruleScopeProject, name, strings.TrimSpace(r.PathValue("id")))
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
	s.handleDeleteRule(w, r, ruleScopeProject, name, strings.TrimSpace(r.PathValue("id")))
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
		severity = ruleSeverityAdvisory
	}
	if title == "" {
		deny(w, http.StatusBadRequest, "title is required")
		return
	}
	if len(title) > maxRuleTitleLen {
		deny(w, http.StatusBadRequest, "title is too long")
		return
	}
	if desc == "" {
		deny(w, http.StatusBadRequest, "description is required")
		return
	}
	if len(desc) > maxRuleDescLen {
		deny(w, http.StatusBadRequest, "description is too long")
		return
	}
	if !validRuleSeverity(severity) {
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
	id, err := newRuleID()
	if err != nil {
		s.fail(w, err)
		return
	}
	now := s.ruleNow().UTC().Format(time.RFC3339)
	rule := scopedRule{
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
	if _, err := s.Home.DB.PutDoc(r.Context(), scopedRuleDocKind, ruleDocKey(scope, scopeID, id), rule, db.Any); err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, rule)
}

func (s *Server) handleUpdateRule(w http.ResponseWriter, r *http.Request, v viewer, scope, scopeID, id string) {
	if !validRuleID(id) {
		notFound(w)
		return
	}
	var in updateRuleInput
	if !decodeRuleJSON(w, r, &in) {
		return
	}
	key := ruleDocKey(scope, scopeID, id)
	doc, err := s.Home.DB.GetDoc(r.Context(), scopedRuleDocKind, key)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			notFound(w)
			return
		}
		s.fail(w, err)
		return
	}
	var rule scopedRule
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
		if len(title) > maxRuleTitleLen {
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
		if len(desc) > maxRuleDescLen {
			deny(w, http.StatusBadRequest, "description is too long")
			return
		}
		rule.Description = desc
	}
	if in.Severity != nil {
		sev := strings.TrimSpace(*in.Severity)
		if !validRuleSeverity(sev) {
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
	if _, err := s.Home.DB.PutDoc(r.Context(), scopedRuleDocKind, key, rule, doc.Rev); errors.Is(err, db.ErrRevMismatch) {
		deny(w, http.StatusConflict, "This rule changed. Reload the page and try again.")
		return
	} else if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rule)
}

func (s *Server) handleDeleteRule(w http.ResponseWriter, r *http.Request, scope, scopeID, id string) {
	if !validRuleID(id) {
		notFound(w)
		return
	}
	key := ruleDocKey(scope, scopeID, id)
	doc, err := s.Home.DB.GetDoc(r.Context(), scopedRuleDocKind, key)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			notFound(w)
			return
		}
		s.fail(w, err)
		return
	}
	var rule scopedRule
	if err := doc.Decode(&rule); err != nil {
		s.fail(w, err)
		return
	}
	if rule.Scope != scope || rule.ScopeID != scopeID {
		notFound(w)
		return
	}
	if err := s.Home.DB.DeleteDoc(r.Context(), scopedRuleDocKind, key); err != nil {
		s.fail(w, err)
		return
	}
	okJSON(w)
}

func markAppliedProposals(proposals []rollup.ProposalRow, sets ...[]scopedRule) {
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
