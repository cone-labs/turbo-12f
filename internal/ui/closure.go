package ui

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/access"
	"github.com/huyle-gradion/turbo-12f/internal/closure"
	"github.com/huyle-gradion/turbo-12f/internal/db"
	"github.com/huyle-gradion/turbo-12f/internal/rules"
)

type closurePage struct {
	closure.Answer
	CanPromote bool `json:"can_promote"`
}

type promoteInput struct {
	Kind  string `json:"kind"`
	Title string `json:"title"`
}

// closureTeam is the team whose rules a request's lessons can join, or "".
func closureTeam(st access.State, a reqAccess) string {
	if wt, ok := st.TeamOfProject(a.Project); ok {
		return wt.Slug
	}
	return a.DraftTeam
}

func canPromote(st access.State, v viewer, team string) bool {
	return team != "" && st.TeamRole(v.User, team) != access.TeamClient && st.CanManageTeam(v.User, team)
}

func (s *Server) closurePage(w http.ResponseWriter, r *http.Request, v viewer) {
	a, ok := s.requestOf(w, r, v)
	if !ok {
		return
	}
	rep, found, err := closure.Load(r.Context(), s.Home.DB, a.ID)
	if err != nil {
		s.fail(w, err)
		return
	}
	if !found {
		notFound(w)
		return
	}
	st, err := s.Access.Read()
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, closurePage{Answer: rep.Answer, CanPromote: canPromote(st, v, closureTeam(st, a))})
}

func (s *Server) promoteClosure(w http.ResponseWriter, r *http.Request, v viewer) {
	a, ok := s.requestOf(w, r, v)
	if !ok {
		return
	}
	st, err := s.Access.Read()
	if err != nil {
		s.fail(w, err)
		return
	}
	team := closureTeam(st, a)
	switch {
	case team == "":
		deny(w, http.StatusBadRequest, "this project has no team: add it to a team to save team rules")
		return
	case st.TeamRole(v.User, team) == access.TeamClient:
		deny(w, http.StatusForbidden, teamOnlyMessage)
		return
	case !st.CanManageTeam(v.User, team):
		deny(w, http.StatusForbidden, "only a team admin can manage team rules")
		return
	}
	var in promoteInput
	if !decodeRuleJSON(w, r, &in) {
		return
	}
	rep, found, err := closure.Load(r.Context(), s.Home.DB, a.ID)
	if err != nil {
		s.fail(w, err)
		return
	}
	if !found {
		notFound(w)
		return
	}
	var items []closure.Item
	switch in.Kind {
	case "project_rule":
		items = rep.ProjectRules
	case "factory_lesson":
		items = rep.FactoryLessons
	default:
		deny(w, http.StatusBadRequest, "kind must be project_rule or factory_lesson")
		return
	}
	// The report is rewritten after every release, so the item is found by the title the person saw, never by position.
	i := slices.IndexFunc(items, func(it closure.Item) bool { return rules.NormalTitle(it.Title) == rules.NormalTitle(in.Title) })
	if strings.TrimSpace(in.Title) == "" || i < 0 {
		deny(w, http.StatusConflict, "the closure report no longer has this item; reload it")
		return
	}
	it := items[i]
	existing, err := rules.List(r.Context(), s.Home.DB, rules.ScopeTeam, team)
	if err != nil {
		s.fail(w, err)
		return
	}
	if slices.ContainsFunc(existing, func(x rules.Rule) bool { return rules.NormalTitle(x.Title) == rules.NormalTitle(it.Title) }) {
		deny(w, http.StatusConflict, "the team already has this rule")
		return
	}
	now := s.ruleNow().UTC().Format(time.RFC3339)
	rule := rules.Rule{
		ID: rules.TitleID(it.Title), Scope: rules.ScopeTeam, ScopeID: team, Title: it.Title, Description: it.Description,
		Severity: rules.SeverityAdvisory, Enabled: true, SourceProposal: "closure:" + a.ID,
		CreatedBy: v.User.Email, UpdatedBy: v.User.Email, CreatedAt: now, UpdatedAt: now,
	}
	if _, err := rules.Put(r.Context(), s.Home.DB, rule, db.Absent); errors.Is(err, db.ErrRevMismatch) {
		deny(w, http.StatusConflict, "the team already has this rule")
		return
	} else if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, rule)
}
