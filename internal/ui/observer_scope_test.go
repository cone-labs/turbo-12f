package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/observer"
	"github.com/huyle-gradion/turbo-12f/internal/record"
)

func observerPageOf(t *testing.T, f accountFixture, v viewer) observerView {
	t.Helper()
	rec := httptest.NewRecorder()
	f.srv.observerPage(rec, httptest.NewRequest(http.MethodGet, "/api/observer", nil), v)
	if rec.Code != http.StatusOK {
		t.Fatalf("observerPage = %d %s", rec.Code, rec.Body.String())
	}
	var page observerView
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	return page
}

// The Observer is one switch for the factory. Someone who can see nothing it watches must read it as off, with no
// name behind it: showing "on, switched on by a stranger" next to "watching 0" was the bug.
func TestTheObserverReadsAsOffToSomeoneWhoSeesNothingItWatches(t *testing.T) {
	f := newAccountFixture(t)
	f.addUser(t, "sam@example.com")
	if err := f.srv.Home.RegisterProject(record.ConnectedProject{Name: "alpha", Repository: "acme/alpha", RepoDir: "/tmp/worker/projects/alpha"}); err != nil {
		t.Fatal(err)
	}
	if err := observer.WriteSetting(f.srv.Home, observer.Setting{On: true, By: "op@example.com", Since: time.Now().UTC().Format(time.RFC3339), Projects: []string{"alpha"}}); err != nil {
		t.Fatal(err)
	}

	op := observerPageOf(t, f, viewerOf(f, t, "op@example.com"))
	if !op.On || op.By != "op@example.com" || len(op.Projects) != 1 {
		t.Fatalf("the operator sees what it watches: %+v", op)
	}

	sam := observerPageOf(t, f, viewerOf(f, t, "sam@example.com"))
	if sam.On || sam.By != "" || sam.Since != "" || sam.Status != observer.Off || len(sam.Projects) != 0 || len(sam.Conversations) != 0 {
		t.Fatalf("someone who sees none of its targets reads it as off and learns nobody's name: %+v", sam)
	}
}
