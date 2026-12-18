package backend

import (
	"context"
	"github.com/cone-labs/turbo-12f/internal/cloud/cloudstate"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/adapters/ghrepo"
	"github.com/cone-labs/turbo-12f/internal/cloud/ghapi"
	"github.com/cone-labs/turbo-12f/internal/record/recordtest"
)

func failingDispatchBackend(t *testing.T) *Backend {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/user":
			_, _ = w.Write([]byte(`{"login":"op"}`))
		case r.Method == http.MethodPost && strings.Contains(r.URL.Path, "/dispatches"):
			http.Error(w, `{"message":"workflow disabled"}`, http.StatusUnprocessableEntity)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return &Backend{Client: &ghapi.Client{Token: "tok", BaseURL: srv.URL}, WorkflowRepo: "cone-labs/turbo-12f"}
}

func TestConnectProjectReportsAWorkerThatCouldNotBeDispatched(t *testing.T) {
	home := recordtest.New(t)
	makeOperator(t, home, "op@example.com")
	b := failingDispatchBackend(t)
	_, err := b.ConnectProject(home, ghrepo.Repo{FullName: "acme/app", Owner: "acme", Name: "app", DefaultBranch: "main"}, "", "web-app", "op@example.com")
	if err == nil || !strings.Contains(err.Error(), "dispatching the connect worker") {
		t.Fatalf("ConnectProject err = %v, want the dispatch failure", err)
	}
}

func TestADispatchThatFailsReportsAJobRecordThatCouldNotBeMarkedFailedToo(t *testing.T) {
	home := recordtest.New(t)
	b := failingDispatchBackend(t)
	ctx := context.Background()
	for _, stmt := range []string{
		`CREATE FUNCTION refuse_job_updates() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'cloud_jobs is read-only'; END $$`,
		`CREATE TRIGGER refuse_job_updates BEFORE UPDATE ON cloud_jobs FOR EACH ROW EXECUTE FUNCTION refuse_job_updates()`,
	} {
		if _, err := home.DB.Exec(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	err := b.Dispatch(home, cloudstate.DispatchRequest{Slot: "r-1", Request: "r-1", Action: cloudstate.ActionConfirm, Project: "app", Repo: "acme/app", Actor: "op@example.com"})
	if err == nil || !strings.Contains(err.Error(), "workflow disabled") || !strings.Contains(err.Error(), "cloud_jobs is read-only") {
		t.Fatalf("Dispatch err = %v, want the dispatch failure joined with the failed save", err)
	}
}

func TestSyncPlanIssuesStopsWhenTheProjectLookupFailsInsteadOfCreatingARepository(t *testing.T) {
	var repoCreated atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/user":
			_, _ = w.Write([]byte(`{"login":"op"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/user/repos":
			repoCreated.Store(true)
			http.Error(w, `{"message":"unexpected"}`, http.StatusInternalServerError)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	home := recordtest.New(t)
	const reqID = "r-20261128-160000-ab12"
	if _, err := home.Create(reqID, map[string]any{"title": "Bakery"}); err != nil {
		t.Fatal(err)
	}
	if _, err := home.DB.Exec(context.Background(), `ALTER TABLE projects RENAME TO projects_unreadable`); err != nil {
		t.Fatal(err)
	}
	_, _, err := SyncPlanIssues(context.Background(), &ghapi.Client{Token: "tok", BaseURL: srv.URL}, home, reqID, "bakery-app", "", "op", "op@example.com")
	if err == nil || !strings.Contains(err.Error(), "looking up project bakery-app") {
		t.Fatalf("SyncPlanIssues err = %v, want the failed project lookup", err)
	}
	if repoCreated.Load() {
		t.Fatal("a failed project lookup created a GitHub repository")
	}
}

func TestSyncPlanIssuesReportsAnIssueItCreatedButCouldNotRecord(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/repos/acme/bakery/issues":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"number":1,"title":"[Plan] Bakery","state":"open","html_url":"https://github.com/acme/bakery/issues/1"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	home := recordtest.New(t)
	const reqID = "r-20261128-160000-ab13"
	if _, err := home.Create(reqID, map[string]any{"title": "Bakery"}); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		`CREATE FUNCTION refuse_events() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'events are read-only'; END $$`,
		`CREATE TRIGGER refuse_events BEFORE INSERT ON events FOR EACH ROW EXECUTE FUNCTION refuse_events()`,
	} {
		if _, err := home.DB.Exec(context.Background(), stmt); err != nil {
			t.Fatal(err)
		}
	}
	_, _, err := SyncPlanIssues(context.Background(), &ghapi.Client{Token: "tok", BaseURL: srv.URL}, home, reqID, "bakery", "acme/bakery", "acme", "op@example.com")
	if err == nil || !strings.Contains(err.Error(), "recording synced plan issue #1") {
		t.Fatalf("SyncPlanIssues err = %v, want the failed record of the created issue", err)
	}
}
