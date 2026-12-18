package ui

import (
	"context"
	"github.com/cone-labs/turbo-12f/internal/cloud/cloudstate"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/cone-labs/turbo-12f/internal/trysite"
)

type trySiteView struct {
	trysite.Status
	Busy          bool `json:"busy"`
	CanPublish    bool `json:"canPublish"`
	TTLMinutes    int  `json:"ttlMinutes"`
	IntervalHours int  `json:"intervalHours"`
}

func (s *Server) trySiteOfProject(project string, canPublish bool) *trySiteView {
	if s.Cloud == nil || project == "" {
		return nil
	}
	limits, err := trysite.LimitsFromEnv(os.Getenv)
	if err != nil {
		return nil
	}
	st, err := trysite.Open(s.Home.DB).StatusOf(context.Background(), project)
	if err != nil {
		return nil
	}
	view := &trySiteView{Status: st, CanPublish: canPublish, TTLMinutes: int(limits.TTL / time.Minute), IntervalHours: int(trysite.ProjectInterval / time.Hour)}
	if j := s.cloudJob(trysite.Slot(project)); j.isRunning {
		view.Busy = true
		view.State, view.URL, view.Reason = trysite.Building, "", ""
	} else if j.failed != "" && j.startedAt > st.At.Unix() {
		view.State, view.URL, view.Reason = trysite.Failed, "", j.failed
	}
	return view
}

func (s *Server) trySiteOf(a reqAccess, bound bool) *trySiteView {
	if !bound {
		return nil
	}
	return s.trySiteOfProject(a.Project, a.Caps.Notes || a.Caps.Run)
}

func (s *Server) tryPublish(w http.ResponseWriter, r *http.Request, v viewer) {
	a, ok := s.requestOf(w, r, v)
	if !ok {
		return
	}
	if s.Cloud == nil {
		deny(w, http.StatusConflict, "free test sites are published by the cloud factory")
		return
	}
	if !a.Caps.Run {
		deny(w, http.StatusForbidden, a.cannot("publish the test site", "Developer"))
		return
	}
	if ok, err := s.bound(a.ID); err != nil || !ok {
		deny(w, http.StatusConflict, "the conversation has no project yet")
		return
	}
	b, ok := s.cloudBound(a.ID)
	if !ok {
		deny(w, http.StatusConflict, "the conversation has no project yet")
		return
	}
	if err := s.requireRunComplete(a.ID); err != nil {
		s.writeActionResult(w, err)
		return
	}
	limits, err := trysite.LimitsFromEnv(os.Getenv)
	if err != nil {
		s.fail(w, err)
		return
	}
	store := trysite.Open(s.Home.DB)
	cooldown, refusal, err := store.Check(context.Background(), a.Project, limits)
	if err != nil {
		s.fail(w, err)
		return
	}
	if cooldown != nil {
		w.Header().Set("Retry-After", strconv.Itoa(max(1, int(time.Until(cooldown.FreesAt).Seconds()))))
		deny(w, http.StatusTooManyRequests, cooldown.Reason)
		return
	}
	if refusal != nil {
		if err := store.RecordRefusal(context.Background(), a.Project, a.ID, v.User.Email, refusal.Reason); err != nil {
			s.fail(w, err)
			return
		}
		deny(w, http.StatusConflict, refusal.Reason)
		return
	}
	s.reply(w, s.Cloud.Dispatch(s.Home, cloudstate.DispatchRequest{
		Slot: trysite.Slot(a.Project), Request: a.ID, Action: cloudstate.ActionTryPublish, Project: a.Project, Repo: b.GitHub, Actor: v.User.Email,
	}))
}
