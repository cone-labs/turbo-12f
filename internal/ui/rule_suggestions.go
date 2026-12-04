package ui

import (
	"errors"
	"net/http"
	"strings"

	"github.com/huyle-gradion/turbo-12f/internal/db"
	"github.com/huyle-gradion/turbo-12f/internal/roles/deslop"
)

const maxSuggestionNameLen = 200

type rejectSuggestionInput struct {
	Why string `json:"why"`
}

func (s *Server) rejectRuleSuggestion(w http.ResponseWriter, r *http.Request, v viewer) {
	if _, _, ok := s.projectOf(w, r, v); !ok {
		return
	}
	if !v.User.Operator {
		deny(w, http.StatusForbidden, "only an Operator rejects a rule suggestion")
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
		if errors.Is(err, db.ErrTransient) || errors.Is(err, db.ErrQuota) {
			s.fail(w, err)
			return
		}
		done(w, err)
		return
	}
	okJSON(w)
}
