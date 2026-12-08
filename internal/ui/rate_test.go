package ui

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/access"
	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

func rate(t *testing.T, srv *Server, v viewer, id string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/c/"+id+"/rate", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetPathValue("id", id)
	rec := httptest.NewRecorder()
	srv.rateMessage(rec, req, v)
	return rec
}

func TestRateMessageKeepsEachPersonsLatestRatingPerReply(t *testing.T) {
	srv, id := ownersServer(t)
	err := rolecontext.SeedState(srv.Home, id, rolecontext.SeedInput{
		Turns: 1,
		Messages: []rolecontext.SeedMessage{
			{From: "person", Turn: 1, Text: "Add a basket"},
			{From: "factory", Turn: 1, Text: "What should it hold?"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	ada := viewer{User: access.User{Email: "ada@example.com"}}

	for _, form := range []url.Values{{"turn": {"1"}, "rating": {"up"}}, {"turn": {"1"}, "rating": {"down"}}} {
		if rec := rate(t, srv, ada, id, form); rec.Code != http.StatusOK {
			t.Fatalf("rate %v: %d %s", form, rec.Code, rec.Body)
		}
	}
	events, err := srv.Home.Events(id)
	if err != nil {
		t.Fatal(err)
	}
	if got := ratingsBy(events, "ada@example.com")[1]; got != "down" {
		t.Fatalf("ada's rating = %q, want her latest, down", got)
	}
	if got := ratingsBy(events, "grace@example.com")[1]; got != "" {
		t.Fatalf("another person sees ada's rating %q", got)
	}

	if rec := rate(t, srv, ada, id, url.Values{"turn": {"1"}, "rating": {""}}); rec.Code != http.StatusOK {
		t.Fatalf("clear: %d %s", rec.Code, rec.Body)
	}
	events, _ = srv.Home.Events(id)
	if got := ratingsBy(events, "ada@example.com")[1]; got != "" {
		t.Fatalf("rating after clearing = %q, want none", got)
	}
}

func TestRateMessageRefusesWhatIsNotAReply(t *testing.T) {
	srv, id := ownersServer(t)
	err := rolecontext.SeedState(srv.Home, id, rolecontext.SeedInput{
		Turns: 1,
		Messages: []rolecontext.SeedMessage{
			{From: "person", Turn: 1, Text: "Add a basket"},
			{From: "factory", Turn: 1, Text: "What should it hold?"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	ada := viewer{User: access.User{Email: "ada@example.com"}}
	for name, tc := range map[string]struct {
		form url.Values
		code int
	}{
		"unknown rating": {url.Values{"turn": {"1"}, "rating": {"meh"}}, http.StatusBadRequest},
		"not a number":   {url.Values{"turn": {"one"}, "rating": {"up"}}, http.StatusBadRequest},
		"no such reply":  {url.Values{"turn": {"7"}, "rating": {"up"}}, http.StatusNotFound},
	} {
		if rec := rate(t, srv, ada, id, tc.form); rec.Code != tc.code {
			t.Errorf("%s: status %d, want %d (%s)", name, rec.Code, tc.code, rec.Body)
		}
	}
	events, _ := srv.Home.Events(id)
	if got := ratingsBy(events, "ada@example.com"); len(got) != 0 {
		t.Fatalf("a refused rating was recorded: %v", got)
	}
}
