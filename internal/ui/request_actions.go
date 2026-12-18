package ui

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/cone-labs/turbo-12f/internal/cloud/cloudstate"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/cone-labs/turbo-12f/internal/adapters/ghissue"
	"github.com/cone-labs/turbo-12f/internal/db"
	"github.com/cone-labs/turbo-12f/internal/imginput"
	"github.com/cone-labs/turbo-12f/internal/mergepolicy"
	"github.com/cone-labs/turbo-12f/internal/orchestrator"
	"github.com/cone-labs/turbo-12f/internal/record"
	rolecontext "github.com/cone-labs/turbo-12f/internal/roles/context"
	"github.com/cone-labs/turbo-12f/internal/roles/release"
	"github.com/cone-labs/turbo-12f/internal/roles/strategist"
	"github.com/cone-labs/turbo-12f/internal/rollup"
)

type actionError struct {
	status int
	err    error
}

func (e *actionError) Error() string {
	if e.err != nil {
		return e.err.Error()
	}
	return http.StatusText(e.status)
}

func (e *actionError) Unwrap() error { return e.err }

func forbid(msg string) error {
	return &actionError{status: http.StatusForbidden, err: errors.New(msg)}
}

func badRequest(msg string) error {
	return &actionError{status: http.StatusBadRequest, err: errors.New(msg)}
}

func conflictErr(err error) error {
	if err == nil {
		return nil
	}
	return &actionError{status: http.StatusConflict, err: err}
}

func (s *Server) notFoundOrFail(w http.ResponseWriter, err error) {
	if errors.Is(err, record.ErrNoFile) || errors.Is(err, db.ErrNotFound) {
		notFound(w)
		return
	}
	s.fail(w, err)
}

func (s *Server) denyOrFail(w http.ResponseWriter, err error, status int) {
	var dbErr *db.Error
	if infrastructureFailure(err) || errors.As(err, &dbErr) {
		s.fail(w, err)
		return
	}
	deny(w, status, err.Error())
}

func (s *Server) writeActionResult(w http.ResponseWriter, err error) {
	if err == nil {
		okJSON(w)
		return
	}
	if errors.Is(err, errNoRequest) {
		notFound(w)
		return
	}
	if ae, ok := errors.AsType[*actionError](err); ok {
		if ae.status == 0 || ae.status == http.StatusInternalServerError || infrastructureFailure(ae.err) {
			s.fail(w, ae.err)
			return
		}
		deny(w, ae.status, ae.Error())
		return
	}
	s.fail(w, err)
}

func (s *Server) answerRequest(v viewer, id, text string, decide, isObserver bool) error {
	a, err := s.accessTo(id, v)
	if err != nil {
		return err
	}
	if msg := s.mayWrite(a); msg != "" {
		return forbid(msg)
	}
	return s.submitAnswer(a, v, turnSubmission{text: text, shouldDecide: decide}, isObserver)
}

func (s *Server) submitAnswer(a reqAccess, v viewer, sub turnSubmission, isObserver bool) error {
	sub.text = strings.TrimSpace(sub.text)
	if sub.shouldDecide {
		sub.text = "Decide for me."
	}
	if s.Chat != nil && !isObserver && sub.text != "" && len(sub.images) == 0 {
		return s.submitChatAnswer(a, v, sub)
	}
	if err := s.requireAI(v.User.Email); err != nil {
		return err
	}
	if sub.text == "" && len(sub.images) == 0 {
		return conflictErr(errors.New("write an answer first"))
	}
	return s.deliverAnswer(a, v, sub, isObserver)
}

func (s *Server) deliverAnswer(a reqAccess, v viewer, sub turnSubmission, isObserver bool) error {
	paths, cleanup, err := stageUploadImages(sub.images)
	if err != nil {
		return err
	}
	by := v.User.Email
	if isObserver {
		by = "observer"
	}
	if s.Cloud != nil {
		if cleanup != nil {
			defer cleanup()
		}
		return conflictErr(s.Cloud.RunAsk(s.Home, CloudAskInput{
			RequestID:  a.ID,
			Text:       sub.text,
			First:      false,
			By:         by,
			Images:     paths,
			RedrawMock: sub.shouldRedrawMock,
			Mode:       sub.mode,
		}))
	}
	args := []string{"ask", "--home", s.Home.Dir, "--request", a.ID, "--by", by}
	if sub.text != "" {
		args = append(args, "--answer", sub.text)
	}
	if sub.shouldRedrawMock {
		args = append(args, "--redraw-mock")
	}
	if sub.mode != "" {
		args = append(args, "--mode", string(sub.mode))
	}
	for _, p := range paths {
		args = append(args, "--image", p)
	}
	cmdErr := s.startWithCleanup(actionSlot(a.ID).as(v.User.Email), "", jobSlot{}, cleanup, args...)
	if cmdErr != nil && cleanup != nil {
		cleanup()
	}
	return conflictErr(cmdErr)
}

func (s *Server) answer(w http.ResponseWriter, r *http.Request, v viewer) {
	a, ok := s.requestOf(w, r, v)
	if !ok {
		return
	}
	if msg := s.mayWrite(a); msg != "" {
		deny(w, http.StatusForbidden, msg)
		return
	}
	sub, err := parseTurnSubmission(w, r)
	if err != nil {
		denyForm(w, err)
		return
	}
	s.writeActionResult(w, s.submitAnswer(a, v, sub, false))
}

var slugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,40}$`)

func (s *Server) confirmRequest(v viewer, id, name string, autostart bool) error {
	a, err := s.accessTo(id, v)
	if err != nil {
		return err
	}
	if !a.Caps.Answer {
		return forbid(a.cannot("confirm this conversation", "Developer"))
	}
	c, err := rolecontext.View(s.Home, a.ID)
	if err != nil {
		return err
	}
	if err := s.requireAI(v.User.Email); err != nil {
		return err
	}
	projectName, dir := c.Project, c.ProjectDir
	if dir == "" {
		if s.Cloud != nil && c.Repository != "" {
			if cp, ok, _ := s.Home.FindProjectByRepo(c.Repository); ok {
				projectName = cp.Name
				dir = cp.RepoDir
				if a.DraftTeam != "" {
					st, err := s.Access.Read()
					if err != nil {
						return err
					}
					team, found := st.TeamOfProject(cp.Name)
					if !found || team.Slug != a.DraftTeam || !st.CapsIn(v.User, cp.Name).Run {
						return conflictErr(errors.New("this repository is connected outside the draft's team"))
					}
				}
			}
		}
		if dir == "" {
			if err := s.requireGitHub(v.User.Email); err != nil {
				return err
			}
			projectName = strings.TrimSpace(name)
			if projectName == "" {
				projectName, _ = s.resolvedDraftRepoName(a.ID)
			}
			if !slugRe.MatchString(projectName) || record.ReservedProjectNames[projectName] {
				return conflictErr(errors.New("name the project in lower-case letters, digits and dashes, like bakery-blog (not a reserved folder name)"))
			}
			st, serr := s.Access.Read()
			if serr != nil {
				return serr
			}
			if terr := s.refuseTakenName(st, v.User, projectName); terr != nil {
				return terr
			}
			if _, registered, _ := s.Home.FindProjectByName(projectName); registered {
				return conflictErr(fmt.Errorf("a project called %s already exists, and this conversation would rewrite it: "+
					"to change that project, start the conversation inside it; otherwise choose another name", projectName))
			}
			dir = record.ProjectDir(s.Home.Dir, projectName)
			if cerr := s.claimNewProject(v.User, projectName, a.DraftTeam); cerr != nil {
				return conflictErr(cerr)
			}
		}
	}
	if s.Cloud != nil {
		repoSlug := c.Repository
		if repoSlug == "" && projectName != "" {
			if cp, ok, _ := s.Home.FindProjectByName(projectName); ok {
				repoSlug = cp.Repository
			}
		}
		syncCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		syncedRepo, _, syncErr := s.Cloud.SyncBoardPlan(syncCtx, s.Home, a.ID, projectName, repoSlug, v.User.Email)
		cancel()
		if syncErr != nil {
			fmt.Fprintf(s.Log, "t12 ui: sync plan to GitHub for %s: %v\n", a.ID, syncErr)
		} else if syncedRepo != "" {
			repoSlug = syncedRepo
		}
		autostartFlag := ""
		if autostart && a.Caps.Run {
			autostartFlag = "1"
		}
		return conflictErr(s.Cloud.Dispatch(s.Home, cloudstate.DispatchRequest{
			Slot: a.ID, Request: a.ID, Action: cloudstate.ActionConfirm, Project: projectName, Repo: repoSlug, Actor: v.User.Email,
			Args: map[string]string{"autostart": autostartFlag},
		}))
	}
	confirmArgs := []string{"confirm", "--home", s.Home.Dir, "--request", a.ID, "--acceptor", v.User.Email, "--project-dir", dir, "--name", projectName}
	if c.Repository != "" {
		confirmArgs = append(confirmArgs, "--github", c.Repository)
	}
	var onSuccess func()
	if autostart && a.Caps.Run {
		onSuccess = func() {
			if err := s.startBuild(v.User.Email, a.ID, "", false); err != nil {
				fmt.Fprintf(s.Log, "t12 ui: auto-start build for %s: %v\n", a.ID, err)
				s.jobs.mu.Lock()
				if s.jobs.byID == nil {
					s.jobs.byID = map[string]*job{}
				}
				s.jobs.byID[cloudstate.RunSlot(a.ID)] = &job{failed: err.Error()}
				s.jobs.mu.Unlock()
			}
		}
	}
	return conflictErr(s.startWithCallbacks(actionSlot(a.ID).as(v.User.Email), "", jobSlot{}, nil, nil, onSuccess, confirmArgs...))
}

func (s *Server) resolvedDraftRepoName(id string) (name string, confirmed bool) {
	events, err := s.Home.Events(id)
	if err != nil {
		return "", false
	}
	return rollup.RepoName(events)
}

func (s *Server) setRepoName(w http.ResponseWriter, r *http.Request, v viewer) {
	a, ok := s.requestOf(w, r, v)
	if !ok {
		return
	}
	if !a.Caps.Answer {
		deny(w, http.StatusForbidden, a.cannot("set the repository name", "Developer"))
		return
	}
	c, err := rolecontext.View(s.Home, a.ID)
	if err != nil {
		s.fail(w, err)
		return
	}
	if c.Confirmed != "" {
		deny(w, http.StatusConflict, "this conversation is already confirmed")
		return
	}
	name := strings.TrimSpace(r.PostFormValue("name"))
	if !slugRe.MatchString(name) || record.ReservedProjectNames[name] {
		deny(w, http.StatusBadRequest, "name the repository in lower-case letters, digits and dashes, like bakery-blog (not a reserved folder name)")
		return
	}
	detail := map[string]any{"name": name, "by": v.User.Email}
	if owner := strings.TrimSpace(r.PostFormValue("owner")); owner != "" {
		allowed, oerr := s.mayCreateIn(r.Context(), v, owner)
		if oerr != nil {
			s.denyGitHub(w, oerr)
			return
		}
		if !allowed {
			deny(w, http.StatusBadRequest, "create the repository in your own GitHub account or an organisation you belong to where the GitHub App is installed")
			return
		}
		detail["owner"] = owner
	}
	if _, err := s.Home.Append(a.ID, record.Event{Type: record.EvRepoNameConfirmed, Detail: detail}); err != nil {
		s.fail(w, err)
		return
	}
	okJSON(w, fields{"name": name})
}

func (s *Server) rateMessage(w http.ResponseWriter, r *http.Request, v viewer) {
	a, ok := s.requestOf(w, r, v)
	if !ok {
		return
	}
	if !a.Caps.Answer {
		deny(w, http.StatusForbidden, a.cannot("rate replies", "Developer"))
		return
	}
	turn, err := strconv.Atoi(r.PostFormValue("turn"))
	rating := r.PostFormValue("rating")
	if err != nil || (rating != "up" && rating != "down" && rating != "") {
		deny(w, http.StatusBadRequest, "rate a reply with up, down, or empty to clear it")
		return
	}
	c, err := rolecontext.View(s.Home, a.ID)
	if err != nil {
		s.fail(w, err)
		return
	}
	if !slices.ContainsFunc(c.Messages, func(m rolecontext.Message) bool { return m.From == "factory" && m.Turn == turn }) {
		deny(w, http.StatusNotFound, "there is no factory reply for that turn")
		return
	}
	if _, err := s.Home.Append(a.ID, record.Event{Type: record.EvMessageRated, Detail: map[string]any{"turn": turn, "rating": rating, "by": v.User.Email}}); err != nil {
		s.fail(w, err)
		return
	}
	okJSON(w, fields{"turn": turn, "rating": rating})
}

func (s *Server) approveMockUI(w http.ResponseWriter, r *http.Request, v viewer) {
	a, ok := s.requestOf(w, r, v)
	if !ok {
		return
	}
	if !a.Caps.Answer {
		deny(w, http.StatusForbidden, a.cannot("approve the Mock UI", "Developer"))
		return
	}
	detail := map[string]any{"by": v.User.Email}
	if raw := strings.TrimSpace(r.PostFormValue("tokens")); raw != "" {
		var tok map[string]string
		if json.Unmarshal([]byte(raw), &tok) == nil && len(tok) > 0 {
			detail["tokens"] = tok
		}
	}
	if _, err := s.Home.Append(a.ID, record.Event{Type: rolecontext.EvMockApproved, Detail: detail}); err != nil {
		s.fail(w, err)
		return
	}
	okJSON(w)
}

func (s *Server) confirm(w http.ResponseWriter, r *http.Request, v viewer) {
	s.writeActionResult(w, s.confirmRequest(v, r.PathValue("id"), r.PostFormValue("name"), r.PostFormValue("autostart") == "1"))
}

func (s *Server) resolveRequestGitHubTarget(a reqAccess) (projectName, repoSlug string) {
	projectName = a.Project
	if c, err := rolecontext.View(s.Home, a.ID); err == nil {
		if projectName == "" {
			projectName = c.Project
		}
		repoSlug = c.Repository
	}
	if projectName == "" {
		projectName, _ = s.resolvedDraftRepoName(a.ID)
	}
	if repoSlug == "" {
		if events, err := s.Home.Events(a.ID); err == nil {
			for _, ev := range events {
				switch ev.Type {
				case "github-repo-linked":
					if slug, _ := ev.Detail["repo"].(string); strings.TrimSpace(slug) != "" {
						repoSlug = strings.TrimSpace(slug)
					}
				case record.EvProjectBound:
					if gh, _ := ev.Detail["github"].(string); strings.TrimSpace(gh) != "" {
						repoSlug = strings.TrimSpace(gh)
					}
				}
			}
		}
	}
	if repoSlug == "" && projectName != "" {
		if cp, ok, _ := s.Home.FindProjectByName(projectName); ok {
			repoSlug = cp.Repository
		}
	}
	return projectName, repoSlug
}

func (s *Server) syncGitHubBoard(w http.ResponseWriter, r *http.Request, v viewer) {
	a, ok := s.requestOf(w, r, v)
	if !ok {
		return
	}
	if !a.Caps.Run {
		deny(w, http.StatusForbidden, a.cannot("sync this board to GitHub", "Developer"))
		return
	}
	if s.Cloud == nil {
		deny(w, http.StatusBadRequest, "GitHub board sync requires cloud mode with GITHUB_TOKEN configured")
		return
	}
	projectName, repoSlug := s.resolveRequestGitHubTarget(a)
	if projectName == "" && repoSlug == "" {
		deny(w, http.StatusConflict, "confirm or set a repository name before syncing to GitHub")
		return
	}
	_, projectKnown, err := s.Home.FindProjectByName(projectName)
	if err != nil {
		s.fail(w, err)
		return
	}
	if a.DraftTeam != "" && projectKnown {
		st, err := s.Access.Read()
		if err != nil {
			s.fail(w, err)
			return
		}
		team, found := st.TeamOfProject(projectName)
		if !found || team.Slug != a.DraftTeam || !st.CapsIn(v.User, projectName).Run {
			deny(w, http.StatusConflict, "this project is connected outside the draft's team")
			return
		}
	}
	repo, issues, err := s.Cloud.SyncBoardPlan(r.Context(), s.Home, a.ID, projectName, repoSlug, v.User.Email)
	if err != nil {
		s.fail(w, err)
		return
	}
	if !projectKnown && projectName != "" {
		if _, nowKnown, _ := s.Home.FindProjectByName(projectName); nowKnown {
			if cerr := s.claimNewProject(v.User, projectName, a.DraftTeam); cerr != nil {
				s.fail(w, cerr)
				return
			}
		}
	}
	writeJSON(w, http.StatusOK, fields{
		"ok":     true,
		"repo":   repo,
		"url":    "https://github.com/" + repo,
		"issues": issues,
	})
}

func (s *Server) changeRequest(v viewer, id string, changes []record.DecisionChange) (string, error) {
	a, err := s.accessTo(id, v)
	if err != nil {
		return "", err
	}
	if !a.Caps.Answer {
		return "", forbid(a.cannot("change what was chosen", "Developer"))
	}
	ds, err := s.Home.Decisions(a.ID)
	if err != nil {
		return "", err
	}
	if _, err := record.ChangeMessage(ds, changes); err != nil {
		return "", badRequest(err.Error())
	}
	if s.actionBusy(a.ID) || s.buildBusy(a.ID) {
		return "", conflictErr(errors.New("the factory is still working on the last action for this conversation; wait for it"))
	}
	if err := s.requireAI(v.User.Email); err != nil {
		return "", err
	}
	newID := record.NewRequestID(time.Now())
	if s.Cloud != nil {
		newID, err := s.Cloud.RunChange(s.Home, a.ID, v.User.Email, changes, newID)
		return newID, conflictErr(err)
	}
	args := []string{"change", "--home", s.Home.Dir, "--request", a.ID, "--by", v.User.Email, "--id", newID}
	for _, c := range changes {
		args = append(args, "--decision", c.Decision, "--to", strings.TrimSpace(c.To))
	}
	return "", conflictErr(s.command(v.User.Email, a.ID, args...))
}

func (s *Server) change(w http.ResponseWriter, r *http.Request, v viewer) {
	s.writeChange(w, v, r.PathValue("id"), []record.DecisionChange{{Decision: r.PostFormValue("decision"), To: r.PostFormValue("to")}})
}

func (s *Server) changes(w http.ResponseWriter, r *http.Request, v viewer) {
	r.Body = http.MaxBytesReader(w, r.Body, maxAuthBodyBytes)
	var body struct {
		Changes []record.DecisionChange `json:"changes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		deny(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	s.writeChange(w, v, r.PathValue("id"), body.Changes)
}

func (s *Server) writeChange(w http.ResponseWriter, v viewer, id string, changes []record.DecisionChange) {
	newID, err := s.changeRequest(v, id, changes)
	if err != nil {
		s.writeActionResult(w, err)
		return
	}
	out := fields{"ok": true}
	if newID != "" {
		out["new_request"] = newID
	}
	writeJSON(w, http.StatusOK, out)
}

var laneRe = regexp.MustCompile(`^t[0-9]+(-[0-9]+)*$`)

func (s *Server) approveRequestLane(v viewer, id, lane, sendBack string, isObserver bool) error {
	a, err := s.accessTo(id, v)
	if err != nil {
		return err
	}
	if !a.Caps.Answer {
		return forbid(a.cannot("give this OK", "Developer"))
	}
	if !laneRe.MatchString(lane) {
		return badRequest("no such lane")
	}
	if s.Cloud != nil {
		if strings.TrimSpace(sendBack) == "" && !a.Caps.Manage {
			if err := s.refuseOperatorOnlyOK(a, lane, v.User.Email); err != nil {
				return err
			}
		}
		return conflictErr(s.Cloud.RunApprove(s.Home, a.ID, lane, v.User.Email, "", strings.TrimSpace(sendBack), isObserver))
	}
	args := []string{"approve", "--home", s.Home.Dir, "--request", a.ID, "--lane", lane, "--by", v.User.Email}
	if text := strings.TrimSpace(sendBack); text != "" {
		args = append(args, "--send-back", text)
		if isObserver {
			args = append(args, "--observer")
		}
	}
	return conflictErr(s.command(v.User.Email, a.ID, args...))
}

func (s *Server) refuseOperatorOnlyOK(a reqAccess, lane, email string) error {
	events, err := s.Home.Events(a.ID)
	if err != nil {
		return err
	}
	var approvers []string
	if cp, ok, _ := s.Home.FindProjectByName(a.Project); ok {
		if cfg, ok, err := s.Cloud.ReadProjectConfig(s.Home, cp.Name, cp.Repository, cmp.Or(cp.StagingBranch, cp.DefaultBranch)); err == nil && ok {
			approvers = cfg.Preferences.MergePolicy.Approvers
		}
	}
	for _, m := range mergepolicy.WaitingOn(events, lane) {
		if m.Approver == mergepolicy.ByOperator && !slices.Contains(approvers, email) {
			return forbid(fmt.Sprintf("%s needs the OK of a project Admin or a listed approver", m.Rule))
		}
	}
	return nil
}

func (s *Server) buildRequest(v viewer, id, hint string, isObserver bool) error {
	return s.buildRequestLane(v, id, "", hint, isObserver)
}

func (s *Server) buildRequestLane(v viewer, id, lane, hint string, isObserver bool) error {
	a, err := s.accessTo(id, v)
	if err != nil {
		return err
	}
	if !a.Caps.Run {
		return forbid(a.cannot("start the build", "Developer"))
	}
	if ok, err := s.bound(a.ID); err != nil || !ok {
		return conflictErr(errors.New("confirm the conversation first"))
	}
	if lane = strings.TrimSpace(lane); lane != "" {
		tasks, err := orchestrator.Tasks(s.Home, a.ID)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(tasks, func(t strategist.Task) bool { return t.ID == lane }) {
			return badRequest("that part is not in this conversation")
		}
	}
	return conflictErr(s.startBuildLane(v.User.Email, a.ID, lane, strings.TrimSpace(hint), isObserver))
}

func (s *Server) replan(w http.ResponseWriter, r *http.Request, v viewer) {
	r.Body = http.MaxBytesReader(w, r.Body, maxAuthBodyBytes)
	if err := r.ParseForm(); err != nil {
		deny(w, http.StatusBadRequest, "could not read form data")
		return
	}
	s.writeActionResult(w, s.replanRequest(v, r.PathValue("id"), r.PostFormValue("note")))
}

func validateReplanEvents(events []record.Event, tasks []strategist.Task, note string, busy bool) error {
	if strings.TrimSpace(note) == "" {
		return badRequest("say what the Strategist should change")
	}
	if busy {
		return conflictErr(errors.New("stop or wait for the current build to finish before re-planning"))
	}
	bound := false
	done := map[string]bool{}
	for _, e := range events {
		switch e.Type {
		case record.EvProjectBound:
			bound = true
		case record.EvDelivered:
			return conflictErr(errors.New("this conversation has already been released"))
		case record.EvLaneDone, orchestrator.EvLaneSplit:
			if e.Lane != "" {
				done[e.Lane] = true
			}
		}
	}
	if !bound {
		return conflictErr(errors.New("confirm the conversation first"))
	}
	if len(tasks) == 0 {
		return conflictErr(errors.New("no lanes to re-plan yet"))
	}
	unfinished := false
	for _, t := range tasks {
		if !done[t.ID] {
			unfinished = true
			break
		}
	}
	if !unfinished {
		return conflictErr(errors.New("all lanes are already merged"))
	}
	return nil
}

func (s *Server) replanRequest(v viewer, id, note string) error {
	a, err := s.accessTo(id, v)
	if err != nil {
		return err
	}
	if !a.Caps.Run {
		return forbid(a.cannot("re-plan the lanes", "Developer"))
	}
	events, err := s.Home.Events(a.ID)
	if err != nil {
		return err
	}
	tasks, err := orchestrator.Tasks(s.Home, a.ID)
	if err != nil {
		return err
	}
	note = strings.TrimSpace(note)
	if err := validateReplanEvents(events, tasks, note, s.buildBusy(a.ID) || s.actionBusy(a.ID)); err != nil {
		return err
	}
	if err := s.requireAI(v.User.Email); err != nil {
		return conflictErr(err)
	}
	if s.Cloud != nil {
		var prodName, repoSlug string
		if b, ok := s.cloudBound(a.ID); ok {
			prodName = b.Project.Name
			repoSlug = b.GitHub
		}
		return conflictErr(s.Cloud.Dispatch(s.Home, cloudstate.DispatchRequest{
			Slot: cloudstate.RunSlot(a.ID), Request: a.ID, Action: cloudstate.ActionReplan, Project: prodName, Repo: repoSlug, Actor: v.User.Email,
			Args: map[string]string{"note": note, "by": v.User.Email},
		}))
	}
	err = s.start(buildSlot(a.ID).as(v.User.Email), "", actionSlot(a.ID),
		"run", "--home", s.Home.Dir, "--request", a.ID, "--replan", "--note", note, "--by", v.User.Email)
	if errors.Is(err, errBlocked) {
		err = errors.New("the factory is still working on the last action for this conversation; try again when it has ended")
	}
	return conflictErr(err)
}

func (s *Server) releaseRequest(v viewer, id, verb, why string) error {
	a, err := s.accessTo(id, v)
	if err != nil {
		return err
	}
	if !a.Caps.SignOff {
		return forbid(a.cannot("sign off or release", "PM"))
	}
	if err := s.requireRunComplete(a.ID); err != nil {
		return err
	}
	if s.Cloud != nil {
		g, _, b, err := s.releaseGateFor(context.Background(), a.ID)
		if err != nil {
			return conflictErr(err)
		}
		switch verb {
		case "signoff":
			return conflictErr(s.Cloud.RunReleaseHoldOrSignoff(s.Home, a.ID, "signoff", v.User.Email, "", b.Project.Name, g.Tree))
		case "hold":
			why = strings.TrimSpace(why)
			if why == "" {
				return conflictErr(errors.New("say why the conversation waits"))
			}
			return conflictErr(s.Cloud.RunReleaseHoldOrSignoff(s.Home, a.ID, "hold", v.User.Email, why, b.Project.Name, g.Tree))
		case "merge":
			signoffs, err := release.LedgerOf(s.Home, b.Project.Name).SignOffs()
			if err != nil {
				return err
			}
			if !g.Green || len(signoffs) == 0 || signoffs[len(signoffs)-1].By != v.User.Email {
				return conflictErr(errors.New("the Release button is for the last acceptor to sign off, once the gate is green"))
			}
			if s.buildBusy(a.ID) {
				return conflictErr(errors.New("the build of this conversation is still running; release when it has ended"))
			}
			return conflictErr(s.Cloud.Dispatch(s.Home, cloudstate.DispatchRequest{
				Slot: a.ID, Request: a.ID, Action: cloudstate.ActionReleaseMerge, Project: b.Project.Name, Repo: b.GitHub, Actor: v.User.Email,
			}))
		default:
			return badRequest("unknown release action")
		}
	}
	args := []string{"release", verb, "--home", s.Home.Dir, "--request", a.ID, "--by", v.User.Email}
	switch verb {
	case "signoff":
	case "hold":
		why = strings.TrimSpace(why)
		if why == "" {
			return conflictErr(errors.New("say why the conversation waits"))
		}
		args = append(args, "--why", why)
	case "merge":
		g, _, b, err := release.GateFor(s.Home, a.ID)
		if err != nil {
			return err
		}
		signoffs, err := release.LedgerOf(s.Home, b.Project.Name).SignOffs()
		if err != nil {
			return err
		}
		if !g.Green || len(signoffs) == 0 || signoffs[len(signoffs)-1].By != v.User.Email {
			return conflictErr(errors.New("the Release button is for the last acceptor to sign off, once the gate is green"))
		}
	default:
		return badRequest("unknown release action")
	}
	var blockedBy jobSlot
	if verb == "merge" {
		blockedBy = buildSlot(a.ID)
	}
	err = s.start(actionSlot(a.ID).as(v.User.Email), "", blockedBy, args...)
	if errors.Is(err, errBlocked) {
		err = errors.New("the build of this conversation is still running; release when it has ended")
	}
	return conflictErr(err)
}

func denyForm(w http.ResponseWriter, err error) {
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		deny(w, http.StatusRequestEntityTooLarge, "the message or images are too large")
		return
	}
	deny(w, http.StatusBadRequest, err.Error())
}

func parseRequestForm(w http.ResponseWriter, r *http.Request, formErrPrefix string) (url.Values, []*multipart.FileHeader, func(), error) {
	if strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "multipart/form-data") {
		r.Body = http.MaxBytesReader(w, r.Body, maxMultipartBody)
		if err := r.ParseMultipartForm(8 << 20); err != nil {
			return nil, nil, nil, fmt.Errorf("%s: %w", formErrPrefix, err)
		}
		if r.MultipartForm == nil {
			return url.Values{}, nil, nil, nil
		}
		var files []*multipart.FileHeader
		files = append(files, r.MultipartForm.File["images"]...)
		files = append(files, r.MultipartForm.File["image"]...)
		cleanup := func() { _ = r.MultipartForm.RemoveAll() }
		return url.Values(r.MultipartForm.Value), files, cleanup, nil
	}
	if err := r.ParseForm(); err != nil {
		return nil, nil, nil, fmt.Errorf("%s: %w", formErrPrefix, err)
	}
	return r.PostForm, nil, nil, nil
}

func (s *Server) stagingDir() string { return filepath.Join(s.Home.Dir, "staged") }

func stageCommandBytes(dir, filename string, data []byte) (string, func(), error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", nil, err
	}
	stagedPath := filepath.Join(dir, filename)
	if err := os.WriteFile(stagedPath, data, 0o600); err != nil {
		return "", nil, err
	}
	return stagedPath, func() { _ = os.Remove(stagedPath) }, nil
}

func stageCommandJSON(dir, filename string, v any) (string, func(), error) {
	payload, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", nil, err
	}
	return stageCommandBytes(dir, filename, payload)
}

func cleanNonEmptyStrings(raws []string) []string {
	out := make([]string, 0, len(raws))
	for _, r := range raws {
		if s := strings.TrimSpace(r); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func (s *Server) updateRequestIssues(w http.ResponseWriter, r *http.Request, v viewer) {
	a, ok := s.requestOf(w, r, v)
	if !ok {
		return
	}
	if !a.Caps.Run {
		deny(w, http.StatusForbidden, a.cannot("update the issues", "Developer"))
		return
	}
	if err := s.requireAI(v.User.Email); err != nil {
		s.writeActionResult(w, err)
		return
	}
	c, err := rolecontext.View(s.Home, a.ID)
	if err != nil {
		s.fail(w, err)
		return
	}
	if c.Confirmed != "" {
		deny(w, http.StatusConflict, "this conversation is already confirmed; start a new conversation instead")
		return
	}
	form, _, cleanupForm, err := parseRequestForm(w, r, "could not read issue update form")
	if err != nil {
		denyForm(w, err)
		return
	}
	if cleanupForm != nil {
		defer cleanupForm()
	}
	rawRefs := cleanNonEmptyStrings(form["issue"])
	note := strings.TrimSpace(form.Get("note"))

	maxN := s.maxIssues(c.ProjectDir)
	if c.ProjectDir == "" && c.MaxIssues > 0 {
		maxN = c.MaxIssues
	}
	refs, rerr := ghissue.ParseRefs(rawRefs, c.Repository, maxN)
	if rerr != nil {
		deny(w, http.StatusBadRequest, rerr.Error())
		return
	}

	existing := make(map[string]ghissue.Issue, len(c.Issues))
	for _, att := range c.Issues {
		existing[strings.ToLower(att.Ref)] = ghissue.Issue{
			Ref: att.Ref, URL: att.URL, Title: att.Title, State: att.State, Author: att.Author, Labels: slices.Clone(att.Labels),
		}
	}
	nextIssues := make([]ghissue.Issue, 0, len(refs))
	for _, ref := range refs {
		key := strings.ToLower(ref.String())
		if cur, ok := existing[key]; ok {
			nextIssues = append(nextIssues, cur)
			continue
		}
		fetched, ferr := s.readIssue(ref.String())
		if ferr != nil {
			s.denyGitHubCall(w, ferr)
			return
		}
		nextIssues = append(nextIssues, fetched)
	}

	if s.Cloud != nil {
		s.reply(w, s.Cloud.UpdateIssues(s.Home, a.ID, nextIssues, note, v.User.Email, c.Repository, maxN))
		return
	}
	args := []string{"request", "issues", "--home", s.Home.Dir, "--request", a.ID, "--by", v.User.Email}
	var cleanup func()
	if len(refs) == 0 {
		args = append(args, "--clear")
	} else {
		stagedPath, cleanStaged, serr := stageCommandJSON(s.stagingDir(), a.ID+"-"+record.NewRequestID(time.Now())+".issues.json", nextIssues)
		if serr != nil {
			s.fail(w, serr)
			return
		}
		cleanup = cleanStaged
		args = append(args, "--issues-file", stagedPath)
	}
	if note != "" {
		args = append(args, "--note", note)
	}
	cmdErr := s.startWithCleanup(actionSlot(a.ID).as(v.User.Email), "", jobSlot{}, cleanup, args...)
	if cmdErr != nil && cleanup != nil {
		cleanup()
	}
	s.reply(w, cmdErr)
}

const maxMultipartBody = int64(imginput.MaxPerTurn*imginput.MaxBytes) + (1 << 20)

type turnSubmission struct {
	text             string
	issues           []string
	project          string
	team             string
	repo             string
	harness          string
	model            string
	thinking         string
	shouldDecide     bool
	shouldRedrawMock bool
	mode             rolecontext.Mode
	images           []imginput.Input
}

func parseTurnSubmission(w http.ResponseWriter, r *http.Request) (turnSubmission, error) {
	var sub turnSubmission
	form, headers, cleanupForm, err := parseRequestForm(w, r, "could not read submission")
	if err != nil {
		return sub, err
	}
	if cleanupForm != nil {
		defer cleanupForm()
	}
	sub.text = strings.TrimSpace(form.Get("text"))
	sub.issues = cleanNonEmptyStrings(form["issue"])
	sub.project = form.Get("project")
	sub.team = strings.TrimSpace(form.Get("team"))
	sub.repo = strings.TrimSpace(form.Get("repo"))
	sub.harness = strings.TrimSpace(form.Get("harness"))
	sub.model = strings.TrimSpace(form.Get("model"))
	sub.thinking = strings.TrimSpace(form.Get("thinking"))
	sub.shouldDecide = form.Get("decide") == "1"
	sub.shouldRedrawMock = form.Get("redraw_mock") == "1"
	if raw := strings.TrimSpace(form.Get("mode")); raw != "" {
		if sub.mode, err = rolecontext.ParseMode(raw); err != nil {
			return sub, err
		}
	}
	if len(headers) > 0 {
		if err := imginput.ValidateBatchCount(len(headers)); err != nil {
			return sub, err
		}
		for _, fh := range headers {
			if fh.Size > imginput.MaxBytes {
				return sub, fmt.Errorf("%s exceeds 5 MiB limit (%d bytes)", fh.Filename, fh.Size)
			}
			f, err := fh.Open()
			if err != nil {
				return sub, fmt.Errorf("open image %q: %w", fh.Filename, err)
			}
			data, rerr := io.ReadAll(io.LimitReader(f, imginput.MaxBytes+1))
			_ = f.Close()
			if rerr != nil {
				return sub, fmt.Errorf("read image %q: %w", fh.Filename, rerr)
			}
			validated, verr := imginput.ValidateBytes(fh.Filename, data)
			if verr != nil {
				return sub, verr
			}
			sub.images = append(sub.images, validated)
		}
	}
	return sub, nil
}

func stageUploadImages(imgs []imginput.Input) ([]string, func(), error) {
	if len(imgs) == 0 {
		return nil, nil, nil
	}
	dir, err := os.MkdirTemp("", "t12-upload-*")
	if err != nil {
		return nil, nil, err
	}
	paths := make([]string, 0, len(imgs))
	for i, img := range imgs {
		sub := filepath.Join(dir, fmt.Sprintf("%02d", i+1))
		if err := os.MkdirAll(sub, 0o700); err != nil {
			_ = os.RemoveAll(dir)
			return nil, nil, err
		}
		p := filepath.Join(sub, img.Name)
		if err := os.WriteFile(p, img.Data, 0o600); err != nil {
			_ = os.RemoveAll(dir)
			return nil, nil, err
		}
		paths = append(paths, p)
	}
	return paths, func() { _ = os.RemoveAll(dir) }, nil
}
