package access

import (
	"errors"
	"slices"
	"strings"

	"github.com/huyle-gradion/turbo-12f/internal/db"
)

const docProjectVisibility = "project-visibility"

const (
	StageDraft    = "draft"
	StageBuilding = "building"
	StageDone     = "done"
)

// ProjectVisibility controls which roles can see conversations in a project for each lifecycle stage.
// Admin is always allowed in every stage so a project can never lock out its administrators.
// The conversation opener can always see their own conversation within a project or team they belong to.
type ProjectVisibility struct {
	Draft    []string `json:"draft"`
	Building []string `json:"building"`
	Done     []string `json:"done"`
}

func DefaultProjectVisibility() ProjectVisibility {
	return ProjectVisibility{
		Draft:    []string{TeamAdmin, TeamPM, TeamBA},
		Building: []string{TeamAdmin, TeamPM, TeamBA, TeamDeveloper, TeamClient},
		Done:     []string{TeamAdmin, TeamPM, TeamBA, TeamDeveloper, TeamClient},
	}
}

// StageOf maps a raw conversation status string (e.g. "asking", "building", "done: on staging")
// into one of the three visibility stages: draft, building, or done.
func StageOf(state string) string {
	s := strings.ToLower(strings.TrimSpace(state))
	switch {
	case s == "", s == "asking", s == "draft":
		return StageDraft
	case s == "confirmed", s == "building", s == "blocked":
		return StageBuilding
	default:
		return StageDone
	}
}

func normalizeStageRoles(roles []string, fallback []string) []string {
	src := roles
	if src == nil {
		src = fallback
	}
	seen := map[string]bool{TeamAdmin: true}
	for _, raw := range src {
		r := strings.ToLower(strings.TrimSpace(raw))
		if validTeamRole(r) {
			seen[r] = true
		}
	}
	out := make([]string, 0, len(seen))
	for _, r := range teamRoles {
		if seen[r] {
			out = append(out, r)
		}
	}
	return out
}

func (v ProjectVisibility) Normalize() ProjectVisibility {
	def := DefaultProjectVisibility()
	return ProjectVisibility{
		Draft:    normalizeStageRoles(v.Draft, def.Draft),
		Building: normalizeStageRoles(v.Building, def.Building),
		Done:     normalizeStageRoles(v.Done, def.Done),
	}
}

func (v ProjectVisibility) Allows(stage, role string) bool {
	if role == "" {
		return false
	}
	if role == TeamAdmin {
		return true
	}
	norm := v.Normalize()
	switch stage {
	case StageDraft:
		return slices.Contains(norm.Draft, role)
	case StageBuilding:
		return slices.Contains(norm.Building, role)
	case StageDone:
		return slices.Contains(norm.Done, role)
	default:
		return slices.Contains(norm.Done, role)
	}
}

func (v ProjectVisibility) IsZero() bool {
	return v.Draft == nil && v.Building == nil && v.Done == nil
}

// CanSeeDraftInTeam reports whether u can see an unbound draft conversation or draft project
// belonging to teamSlug. The opener can always see their own draft; Admin, PM, and BA can see
// any draft in their team.
func (st State) CanSeeDraftInTeam(u User, teamSlug, opener string) bool {
	if IsAcceptor(u, opener) {
		return teamSlug == "" || st.CanSeeTeam(u, teamSlug)
	}
	if teamSlug != "" {
		switch st.TeamRole(u, teamSlug) {
		case TeamAdmin, TeamPM, TeamBA:
			return true
		}
	}
	return false
}

// CanSeeConversation is the single source of truth for both high-level listings and detail views.
// If this returns false, the conversation must be hidden from both high-level lists and detail endpoints.
func (st State) CanSeeConversation(u User, project, teamSlug, opener, state string, vis ProjectVisibility) bool {
	if project != "" {
		role := st.RoleIn(u, project)
		if role == "" {
			return false
		}
		if IsAcceptor(u, opener) {
			return true
		}
		return vis.Allows(StageOf(state), role)
	}
	return st.CanSeeDraftInTeam(u, teamSlug, opener)
}

func (s Store) ProjectVisibility(project string) (ProjectVisibility, error) {
	project = strings.TrimSpace(project)
	if project == "" || s.DB == nil {
		return DefaultProjectVisibility(), nil
	}
	doc, err := s.DB.GetDoc(bg(), docProjectVisibility, project)
	if errors.Is(err, db.ErrNotFound) {
		return DefaultProjectVisibility(), nil
	}
	if err != nil {
		return DefaultProjectVisibility(), err
	}
	var vis ProjectVisibility
	if err := doc.Decode(&vis); err != nil {
		return DefaultProjectVisibility(), err
	}
	return vis.Normalize(), nil
}

func (s Store) AllProjectVisibilities() (map[string]ProjectVisibility, error) {
	out := map[string]ProjectVisibility{}
	if s.DB == nil {
		return out, nil
	}
	docs, err := s.DB.ListDocs(bg(), docProjectVisibility, "")
	if err != nil {
		return nil, err
	}
	for _, doc := range docs {
		var vis ProjectVisibility
		if err := doc.Decode(&vis); err != nil {
			continue
		}
		out[doc.Key] = vis.Normalize()
	}
	return out, nil
}

func (s Store) SetProjectVisibility(project string, vis ProjectVisibility) (ProjectVisibility, error) {
	project = strings.TrimSpace(project)
	if project == "" {
		return DefaultProjectVisibility(), inputError("project name is required")
	}
	norm := vis.Normalize()
	if s.DB == nil {
		return norm, nil
	}
	if _, err := s.DB.PutDoc(bg(), docProjectVisibility, project, norm, db.Any); err != nil {
		return DefaultProjectVisibility(), err
	}
	return norm, nil
}
