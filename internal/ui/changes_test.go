package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/projectenv/projectenvtest"
	"github.com/cone-labs/turbo-12f/internal/record"
)

type changeCloudBackend struct {
	stubCloudBackend
	isBusy bool
	calls  [][]record.DecisionChange
}

func (c *changeCloudBackend) JobStatus(record.Home, string) (CloudJobStatus, bool) {
	return CloudJobStatus{Running: c.isBusy}, c.isBusy
}

func (c *changeCloudBackend) RunChange(_ record.Home, _, _ string, changes []record.DecisionChange, newID string) (string, error) {
	c.calls = append(c.calls, changes)
	return newID, nil
}

func TestChangesValidatesAndSendsOneBatch(t *testing.T) {
	projectenvtest.UseKey(t)
	f := newAccountFixture(t)
	connectAI(t, f, "op@example.com")
	cloud := &changeCloudBackend{}
	srv, home := f.srv, f.srv.Home
	srv.Cloud = cloud
	const reqID = "r-20261206-100000-aa01"
	if _, err := home.Create(reqID, map[string]any{"title": "Shop", "opened_by": "person:op@example.com"}); err != nil {
		t.Fatal(err)
	}
	for _, d := range []record.Decision{
		{ID: "d-db", Question: "Which database?", Choice: "SQLite", Changeable: true},
		{ID: "d-theme", Question: "Theme?", Choice: "Light", Changeable: true},
		{ID: "d-fixed", Question: "License?", Choice: "MIT"},
	} {
		d.Request, d.Kind, d.Reason, d.By = reqID, "ask", "default", "factory:context-creator"
		if _, err := home.WriteDecision(d); err != nil {
			t.Fatal(err)
		}
	}
	v := viewer{User: f.op}
	post := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/c/"+reqID+"/changes", strings.NewReader(body))
		req.SetPathValue("id", reqID)
		rec := httptest.NewRecorder()
		srv.changes(rec, req, v)
		return rec
	}

	many := make([]record.DecisionChange, record.MaxChanges+1)
	for i := range many {
		many[i] = record.DecisionChange{Decision: "d-db", To: "PostgreSQL"}
	}
	tooMany, _ := json.Marshal(map[string]any{"changes": many})
	for name, body := range map[string]string{
		"invalid json": `{`,
		"empty list":   `{"changes":[]}`,
		"too many":     string(tooMany),
		"empty to":     `{"changes":[{"decision":"d-db","to":"PostgreSQL"},{"decision":"d-theme","to":"  "}]}`,
		"unknown":      `{"changes":[{"decision":"d-nope","to":"x"}]}`,
		"unchangeable": `{"changes":[{"decision":"d-fixed","to":"GPL"}]}`,
	} {
		if rec := post(body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status=%d body=%s, want 400", name, rec.Code, rec.Body.String())
		}
	}
	if len(cloud.calls) != 0 {
		t.Fatalf("invalid batches reached the backend: %+v", cloud.calls)
	}

	cloud.isBusy = true
	if rec := post(`{"changes":[{"decision":"d-db","to":"PostgreSQL"}]}`); rec.Code != http.StatusConflict {
		t.Fatalf("busy: status=%d body=%s, want 409", rec.Code, rec.Body.String())
	}
	cloud.isBusy = false

	rec := post(`{"changes":[{"decision":"d-db","to":"PostgreSQL"},{"decision":"d-theme","to":"Dark"}]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("batch: status=%d body=%s", rec.Code, rec.Body.String())
	}
	var out struct {
		OK         bool   `json:"ok"`
		NewRequest string `json:"new_request"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || !out.OK || out.NewRequest == "" {
		t.Fatalf("batch response = %s (%v)", rec.Body.String(), err)
	}
	want := []record.DecisionChange{{Decision: "d-db", To: "PostgreSQL"}, {Decision: "d-theme", To: "Dark"}}
	if len(cloud.calls) != 1 || !slices.Equal(cloud.calls[0], want) {
		t.Fatalf("backend calls = %+v, want one call with %+v", cloud.calls, want)
	}

	form := url.Values{"decision": {"d-theme"}, "to": {"Dark"}}
	req := httptest.NewRequest(http.MethodPost, "/api/c/"+reqID+"/change", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetPathValue("id", reqID)
	rec = httptest.NewRecorder()
	srv.change(rec, req, v)
	if rec.Code != http.StatusOK || len(cloud.calls) != 2 || !slices.Equal(cloud.calls[1], want[1:]) {
		t.Fatalf("/change status=%d body=%s calls=%+v", rec.Code, rec.Body.String(), cloud.calls)
	}
}
