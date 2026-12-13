package ui

import (
	"net/http"
	"strings"

	"github.com/cone-labs/turbo-12f/internal/roles/deslop"
)

const maxSuggestionNameLen = 200

type rejectSuggestionInput struct {
	Why string `json:"why"`
}

func (s *Server) rejectRuleSuggestion(w http.ResponseWriter, r *http.Request, v viewer) {
	projectName, _, st, ok := s.projectWithState(w, r, v)
	if !ok {
		return
	}
	if !st.CanManageProject(v.User, projectName) {
		deny(w, http.StatusForbidden, lacks(st.RoleIn(v.User, projectName), "reject a rule suggestion", "Admin"))
		return
	}
	name := strings.TrimSpace(r.PathValue("name"))
	if name == "" || len(name) > maxSuggestionNameLen {
		deny(w, http.StatusBadRequest, "a suggestion name is required")
		return
	}
	var in rejectSuggestionInput
	if !decodeRuleJSON(w, r, &in) {
		return
	}
	why := strings.TrimSpace(in.Why)
	if why == "" {
		why = "Rejected from the project overview."
	}
	if _, err := deslop.DecideGuardrail(s.Home, name, false, v.User.Email, why); err != nil {
		s.reply(w, err)
		return
	}
	okJSON(w)
}
