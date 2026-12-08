package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/access"
	"github.com/huyle-gradion/turbo-12f/internal/orchestrator"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/roles/release"
	"github.com/huyle-gradion/turbo-12f/internal/rollup"
)

type buildingCloud struct {
	*capturingCloudBackend
	building bool
}

func (b *buildingCloud) JobStatus(_ record.Home, key string) (CloudJobStatus, bool) {
	if b.building && key == runJob(tryReq) {
		return CloudJobStatus{Running: true}, true
	}
	return CloudJobStatus{}, false
}

func mergeLane(t *testing.T, f accountFixture, lane string) {
	t.Helper()
	if _, err := f.srv.Home.Append(tryReq, record.Event{Type: record.EvStepDone, Lane: lane, Step: orchestrator.Merge, Detail: map[string]any{"by": "orchestrator"}}); err != nil {
		t.Fatal(err)
	}
}

func twoPartFixture(t *testing.T) (accountFixture, *buildingCloud) {
	t.Helper()
	f, base := tryFixture(t)
	base.stagingTree = "tree-abc123"
	cloud := &buildingCloud{capturingCloudBackend: base}
	f.srv.Cloud = cloud
	home := f.srv.Home
	for _, lane := range []string{"t1", "t2"} {
		if _, err := home.Append(tryReq, record.Event{Type: orchestrator.EvTaskAdded, Lane: lane, Detail: map[string]any{"title": "Part " + lane, "sprint": 1}}); err != nil {
			t.Fatal(err)
		}
	}
	mergeLane(t, f, "t1")
	if _, err := home.Append(tryReq, record.Event{Type: record.EvStepDone, Step: orchestrator.Merge, Detail: map[string]any{"by": "orchestrator"}}); err != nil {
		t.Fatal(err)
	}
	if err := release.LedgerOf(home, "cloud-snap").SaveChecks(release.Checks{Tree: "tree-abc123", Commit: "deadbeef", At: 1700000050, Checks: []release.Check{{Name: "unit", Verdict: string(record.Pass)}}}); err != nil {
		t.Fatal(err)
	}
	return f, cloud
}

func signOffNotified(t *testing.T, f accountFixture, v viewer) bool {
	t.Helper()
	tasks, err := rollup.Tasks(f.srv.Home, tryReq)
	if err != nil {
		t.Fatal(err)
	}
	st, err := f.srv.Access.Read()
	if err != nil {
		t.Fatal(err)
	}
	row := requestRow{ID: tryReq, Title: "Dashboard", Project: "cloud-snap"}
	items, err := f.srv.inboxFor(st, v, row, "person:op@example.com", tasks, "acme/cloud-snap", false, map[string]gateEntry{})
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range f.srv.buildNotifications(access.NotificationState{}, items, nil, nil, nil) {
		if n.Request == tryReq && n.What == "It is on the test site: try it, then sign off" {
			return true
		}
	}
	return false
}

func getPage[T any](t *testing.T, h handler, path string, v viewer) T {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.SetPathValue("id", tryReq)
	rec := httptest.NewRecorder()
	h(rec, req, v)
	var page T
	if rec.Code != http.StatusOK {
		t.Fatalf("%s = %d %s", path, rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	return page
}

func releaseOf(t *testing.T, f accountFixture, v viewer) releasePage {
	t.Helper()
	return getPage[releasePage](t, f.srv.releasePage, "/api/c/"+tryReq+"/release", v)
}

func conversationOf(t *testing.T, f accountFixture, v viewer) conversationPage {
	t.Helper()
	return getPage[conversationPage](t, f.srv.conversationPage, "/api/c/"+tryReq+"/conversation", v)
}

func TestSignOffIsOfferedOnlyOnceEveryPartIsBuiltAndTheFactoryIsDone(t *testing.T) {
	f, cloud := twoPartFixture(t)
	op := viewerOf(f, t, "op@example.com")
	signoff := f.srv.releaseAction("signoff")
	sign := func() (int, string) {
		rec := postForm(signoff, "/api/c/"+tryReq+"/signoff", op, url.Values{}, map[string]string{"id": tryReq})
		if rec.Code == http.StatusOK {
			return rec.Code, ""
		}
		return rec.Code, errorOf(t, rec)
	}

	// Part 1 is on the test site, part 2 is not built: nothing to sign off yet.
	if signOffNotified(t, f, op) {
		t.Fatal("the sign-off notification was sent while part 2 was still unbuilt")
	}
	if rp := releaseOf(t, f, op); rp.RunComplete || rp.CanSignOff || rp.CanHold || rp.CanRelease {
		t.Fatalf("release page offers actions mid-build: %+v", rp)
	}
	if cp := conversationOf(t, f, op); cp.RunComplete || cp.ReleaseActions != (releaseActionsView{}) {
		t.Fatalf("conversation offers actions mid-build: complete=%v %+v", cp.RunComplete, cp.ReleaseActions)
	}
	if code, msg := sign(); code != http.StatusConflict || !strings.Contains(msg, "not every part is built") {
		t.Fatalf("sign-off with an unbuilt part = %d %q", code, msg)
	}
	hold := postForm(f.srv.releaseAction("hold"), "/api/c/"+tryReq+"/hold", op, url.Values{"why": {"wait"}}, map[string]string{"id": tryReq})
	if hold.Code != http.StatusConflict {
		t.Fatalf("hold with an unbuilt part = %d %s", hold.Code, hold.Body.String())
	}

	// Every part is built, but the factory still runs: still not time.
	mergeLane(t, f, "t2")
	cloud.building = true
	if signOffNotified(t, f, op) {
		t.Fatal("notified while the factory is building")
	}
	if code, msg := sign(); code != http.StatusConflict || !strings.Contains(msg, "still building") {
		t.Fatalf("sign-off while building = %d %q", code, msg)
	}

	// Done: the notification arrives and the action is open.
	cloud.building = false
	if !signOffNotified(t, f, op) {
		t.Fatal("no sign-off notification once the run is complete")
	}
	if rp := releaseOf(t, f, op); !rp.RunComplete || !rp.CanSignOff {
		t.Fatalf("release page after completion: %+v", rp)
	}

	// Signing off clears it.
	if code, msg := sign(); code != http.StatusOK {
		t.Fatalf("sign-off = %d %q", code, msg)
	}
	if signOffNotified(t, f, op) {
		t.Fatal("the sign-off notification is still listed after signing off")
	}
}
