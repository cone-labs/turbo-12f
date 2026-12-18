package ui

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/cone-labs/turbo-12f/internal/access"
	"github.com/cone-labs/turbo-12f/internal/adapters/ghissue"
	"github.com/cone-labs/turbo-12f/internal/record"
	"github.com/cone-labs/turbo-12f/internal/rollup"
	"github.com/cone-labs/turbo-12f/internal/safego"
	"github.com/cone-labs/turbo-12f/internal/uistate"
)

type reqAccess struct {
	ID, Project string
	DraftTeam   string
	Role        string
	Caps        access.Caps
}

var ownConversation = access.Caps{Run: true, Answer: true, Notes: true, SignOff: true}

var reqIDRe = regexp.MustCompile(`^r-[0-9]{8}-[0-9]{6}-[0-9a-f]{4}$`)

var errNoRequest = errors.New("no such conversation")

func (s *Server) requestOf(w http.ResponseWriter, r *http.Request, v viewer) (reqAccess, bool) {
	a, err := s.accessTo(r.PathValue("id"), v)
	if errors.Is(err, errNoRequest) {
		notFound(w)
		return reqAccess{}, false
	}
	if err != nil {
		s.fail(w, err)
		return reqAccess{}, false
	}
	return a, true
}

func (s *Server) recheckViewer(session, id string) (reqAccess, bool) {
	u, ok, err := s.Access.User(session)
	if err != nil || !ok {
		return reqAccess{}, false
	}
	a, err := s.accessTo(id, viewer{User: u, Session: session})
	return a, err == nil
}

func (s *Server) resolveProjectForConversation(id, boundRepo string, repoMap map[string]any) string {
	var slug string
	if repoMap != nil {
		slug, _ = repoMap["slug"].(string)
		slug = strings.TrimSpace(slug)
	}
	connected, _ := s.Home.ConnectedProjects()
	snaps := s.cloudSnapshotProjects()
	cleanBound := ""
	if boundRepo != "" {
		cleanBound = filepath.Clean(boundRepo)
	}
	if cleanBound != "" {
		for _, cp := range connected {
			if cp.Name != "" && cp.RepoDir != "" && filepath.Clean(cp.RepoDir) == cleanBound {
				return cp.Name
			}
		}
		if base := filepath.Base(cleanBound); base != "" && base != "." && base != string(filepath.Separator) && !record.ReservedProjectNames[base] {
			for _, cp := range connected {
				if cp.Name == base {
					return cp.Name
				}
			}
		}
	}
	if slug != "" {
		for _, cp := range connected {
			if cp.Name != "" && cp.Repository != "" && strings.EqualFold(cp.Repository, slug) {
				return cp.Name
			}
		}
		if name, _, ok := matchSnapshotProject(snaps, slug, ""); ok {
			return name
		}
	}
	if name := s.Home.ConversationProject(id); name != "" {
		return name
	}
	if s.Cloud != nil {
		if slug != "" {
			if tail := repoSlugTail(slug); tail != "" {
				return tail
			}
		}
		if cleanBound != "" {
			if base := filepath.Base(cleanBound); base != "" && base != "." && base != string(filepath.Separator) && !record.ReservedProjectNames[base] {
				return base
			}
		}
	}
	return ""
}

func (s *Server) accessTo(id string, v viewer) (reqAccess, error) {
	if !reqIDRe.MatchString(id) {
		return reqAccess{}, errNoRequest
	}
	var (
		exists    bool
		existsErr error
		st        access.State
		stErr     error
		events    []record.Event
		eventsErr error
		meta      uistate.ConvMeta
		metaErr   error
		wg        sync.WaitGroup
	)
	safego.GoErr(&wg, &existsErr, "request exists", func() { exists = s.Home.RequestExists(id) })
	safego.GoErr(&wg, &stErr, "access state", func() { st, stErr = s.Access.Read() })
	safego.GoErr(&wg, &eventsErr, "request events", func() { events, eventsErr = s.Home.Events(id) })
	safego.GoErr(&wg, &metaErr, "conversation meta", func() { meta, metaErr = s.state().Meta(s.ctx(), id) })
	wg.Wait()
	if existsErr != nil {
		return reqAccess{}, existsErr
	}
	if !exists {
		return reqAccess{}, errNoRequest
	}
	if stErr != nil {
		return reqAccess{}, stErr
	}
	if eventsErr != nil {
		return reqAccess{}, eventsErr
	}
	if metaErr != nil {
		return reqAccess{}, metaErr
	}
	sum := rollup.SummarizeEvents(id, events)
	project, projectErr := access.ProjectFromEvents(s.Home, id, events)
	if projectErr != nil {
		if errors.Is(projectErr, os.ErrNotExist) {
			project = ""
		} else {
			return reqAccess{}, projectErr
		}
	}
	if project == "" {
		project = s.resolveProjectForConversation(id, sum.BoundRepo, sum.Repository)
	}
	var vis access.ProjectVisibility
	if project != "" {
		var visErr error
		vis, visErr = s.Access.ProjectVisibility(project)
		if visErr != nil {
			return reqAccess{}, visErr
		}
	}
	if !st.CanSeeConversation(v.User, project, meta.Team, sum.Opener, sum.State, vis) {
		return reqAccess{}, errNoRequest
	}
	if project != "" {
		role := st.RoleIn(v.User, project)
		return reqAccess{ID: id, Project: project, Role: role, Caps: access.CapsOf(role)}, nil
	}
	if access.IsAcceptor(v.User, sum.Opener) {
		return reqAccess{ID: id, DraftTeam: meta.Team, Caps: ownConversation}, nil
	}
	teamRole := st.TeamRole(v.User, meta.Team)
	return reqAccess{ID: id, DraftTeam: meta.Team, Role: teamRole, Caps: access.CapsOf(teamRole)}, nil
}

type projectInventory struct {
	active          map[string]string
	archived        map[string]record.ConnectedProject
	connectedByName map[string]record.ConnectedProject
	projectRepos    map[string]string
	repoDirToName   map[string]string
	repoSlugToName  map[string]string
	entryProject    map[string]string
}

func matchSnapshotProject(snaps map[string]record.ConnectedProject, repo, name string) (string, record.ConnectedProject, bool) {
	if repo != "" {
		for _, n := range slices.Sorted(maps.Keys(snaps)) {
			if strings.EqualFold(snaps[n].Repository, repo) {
				return n, snaps[n], true
			}
		}
	}
	if name != "" {
		if snap, ok := snaps[name]; ok {
			return name, snap, true
		}
	}
	return "", record.ConnectedProject{}, false
}

func (s *Server) cloudSnapshotProjects() map[string]record.ConnectedProject {
	out := map[string]record.ConnectedProject{}
	if s.Cloud == nil {
		return out
	}
	matches, err := filepath.Glob(filepath.Join(s.Home.Dir, "projects", "*", "config.json"))
	if err != nil {
		return out
	}
	for _, p := range matches {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var snap struct {
			Name       string `json:"name"`
			Repository string `json:"repository"`
			Branches   struct {
				Main    string `json:"main"`
				Staging string `json:"staging"`
			} `json:"branches"`
		}
		if err := json.Unmarshal(data, &snap); err != nil {
			continue
		}
		name := cmp.Or(strings.TrimSpace(snap.Name), filepath.Base(filepath.Dir(p)))
		repoSlug := strings.TrimSpace(snap.Repository)
		if name == "" || repoSlug == "" || record.ReservedProjectNames[name] {
			continue
		}
		out[name] = record.ConnectedProject{
			Name:          name,
			RepoDir:       filepath.Dir(p),
			Repository:    repoSlug,
			DefaultBranch: strings.TrimSpace(snap.Branches.Main),
			StagingBranch: strings.TrimSpace(snap.Branches.Staging),
		}
	}
	return out
}

func repoSlugTail(slug string) string {
	_, tail, ok := strings.Cut(strings.TrimSpace(slug), "/")
	if !ok {
		return ""
	}
	tail = strings.TrimSpace(tail)
	if tail == "" || strings.Contains(tail, "/") || record.ReservedProjectNames[tail] {
		return ""
	}
	return tail
}

func (s *Server) buildProjectInventory(entries []*homeReqEntry, connected []record.ConnectedProject) projectInventory {
	inv := projectInventory{
		active:          map[string]string{},
		archived:        map[string]record.ConnectedProject{},
		connectedByName: map[string]record.ConnectedProject{},
		projectRepos:    map[string]string{},
		repoDirToName:   map[string]string{},
		repoSlugToName:  map[string]string{},
		entryProject:    map[string]string{},
	}
	archivedRepos := map[string]struct{}{}
	snaps := s.cloudSnapshotProjects()

	for _, cp := range connected {
		if cp.Name == "" {
			continue
		}
		if cp.RepoDir != "" {
			inv.repoDirToName[filepath.Clean(cp.RepoDir)] = cp.Name
		}
		if cp.Archived {
			inv.archived[cp.Name] = cp
			if cp.RepoDir != "" {
				archivedRepos[filepath.Clean(cp.RepoDir)] = struct{}{}
			}
			continue
		}
		if s.Cloud != nil && cp.Repository == "" {
			if snap, ok := snaps[cp.Name]; ok && snap.Repository != "" {
				cp.Repository = snap.Repository
				cp.DefaultBranch = cmp.Or(cp.DefaultBranch, snap.DefaultBranch)
				cp.StagingBranch = cmp.Or(cp.StagingBranch, snap.StagingBranch)
			} else {
				continue
			}
		}
		inv.connectedByName[cp.Name] = cp
		inv.active[cp.Name] = cmp.Or(cp.RepoDir, record.ProjectDir(s.Home.Dir, cp.Name))
		if cp.Repository != "" {
			inv.projectRepos[cp.Name] = cp.Repository
			inv.repoSlugToName[strings.ToLower(cp.Repository)] = cp.Name
		}
	}

	if s.Cloud != nil {
		for name, snap := range snaps {
			if _, isArch := inv.archived[name]; isArch {
				continue
			}
			if _, ok := inv.active[name]; !ok {
				inv.active[name] = cmp.Or(snap.RepoDir, record.ProjectDir(s.Home.Dir, name))
			}
			if _, ok := inv.connectedByName[name]; !ok {
				inv.connectedByName[name] = snap
			}
			if inv.projectRepos[name] == "" && snap.Repository != "" {
				inv.projectRepos[name] = snap.Repository
				inv.repoSlugToName[strings.ToLower(snap.Repository)] = name
			}
		}
	}

	repoNames := map[string]struct {
		name string
		isOK bool
	}{}
	resolveRepo := func(repo string) (string, bool) {
		if repo == "" {
			return "", false
		}
		if res, ok := repoNames[repo]; ok {
			return res.name, res.isOK
		}
		name, ok := s.projectNameForRepo(repo)
		repoNames[repo] = struct {
			name string
			isOK bool
		}{name: name, isOK: ok}
		return name, ok
	}

	for _, e := range entries {
		name := ""
		if e.boundRepo != "" {
			cleanRepo := filepath.Clean(e.boundRepo)
			if _, isArchivedRepo := archivedRepos[cleanRepo]; isArchivedRepo {
				continue
			}
			if n, ok := resolveRepo(e.boundRepo); ok && n != "" {
				name = n
			} else if n := inv.repoDirToName[cleanRepo]; n != "" {
				name = n
			} else if e.repository != nil && e.repository.Slug != "" {
				name = inv.repoSlugToName[strings.ToLower(e.repository.Slug)]
			}
			if name == "" && e.stateProject != "" {
				name = e.stateProject
			}
			if name == "" {
				if base := filepath.Base(cleanRepo); base != "" && base != "." && base != string(filepath.Separator) && !record.ReservedProjectNames[base] {
					if _, known := inv.active[base]; known {
						name = base
					} else if _, isArch := inv.archived[base]; isArch {
						name = base
					} else if s.Cloud != nil {
						name = base
					}
				}
			}
		} else if s.Cloud != nil {
			if e.repository != nil && e.repository.Slug != "" {
				name = inv.repoSlugToName[strings.ToLower(e.repository.Slug)]
			}
			if name == "" && e.stateProject != "" {
				name = e.stateProject
			}
			if name == "" && e.repository != nil && e.repository.Slug != "" {
				name = repoSlugTail(e.repository.Slug)
			}
		} else if e.stateProject != "" {
			name = e.stateProject
		} else if e.repository != nil && e.repository.Slug != "" {
			name = inv.repoSlugToName[strings.ToLower(e.repository.Slug)]
		}

		if name != "" {
			inv.entryProject[e.id] = name
			if _, isArch := inv.archived[name]; !isArch {
				shouldRegister := e.boundRepo != "" || (s.Cloud != nil && ((e.repository != nil && e.repository.Slug != "") || e.stateProject != ""))
				if shouldRegister {
					inv.active[name] = cmp.Or(inv.active[name], e.boundRepo, record.ProjectDir(s.Home.Dir, name))
				}
				if e.repository != nil && e.repository.Slug != "" {
					if inv.projectRepos[name] == "" {
						inv.projectRepos[name] = e.repository.Slug
						inv.repoSlugToName[strings.ToLower(e.repository.Slug)] = name
					}
					if _, ok := inv.connectedByName[name]; !ok && s.Cloud != nil {
						inv.connectedByName[name] = record.ConnectedProject{
							Name:          name,
							RepoDir:       inv.active[name],
							Repository:    e.repository.Slug,
							DefaultBranch: e.repository.DefaultBranch,
						}
					}
				}
			}
		}
	}
	return inv
}

func (s *Server) allProjects() (active map[string]string, archived map[string]record.ConnectedProject, err error) {
	var convs []uistate.Conversation
	var connected []record.ConnectedProject
	var convErr, connErr error
	var wg sync.WaitGroup
	safego.GoErr(&wg, &convErr, "conversations", func() { convs, convErr = s.state().Conversations(s.ctx()) })
	safego.GoErr(&wg, &connErr, "connected projects", func() { connected, connErr = s.Home.ConnectedProjects() })
	wg.Wait()
	if err := errors.Join(convErr, connErr); err != nil {
		return nil, nil, err
	}
	entries, err := s.entriesOf(convs)
	if err != nil {
		return nil, nil, err
	}
	inv := s.buildProjectInventory(entries, connected)
	return inv.active, inv.archived, nil
}

func (s *Server) projects() (map[string]string, error) {
	active, _, err := s.allProjects()
	return active, err
}

func (s *Server) readIssue(ref string) (ghissue.Issue, error) {
	if s.ReadIssue != nil {
		return s.ReadIssue(ref)
	}
	return ghissue.Read(ref)
}

func (s *Server) logWarnings(scope string, warnings []error) {
	if s.Log == nil {
		return
	}
	for _, w := range warnings {
		fmt.Fprintf(s.Log, "t12 ui: %s: %v\n", scope, w)
	}
}
