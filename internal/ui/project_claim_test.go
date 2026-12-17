package ui

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/connections"
	"github.com/cone-labs/turbo-12f/internal/record"
	rolecontext "github.com/cone-labs/turbo-12f/internal/roles/context"
)

func TestDraftConfirmRefusesAProjectNameThatAlreadyExists(t *testing.T) {
	f := newChatFixture(t, false, func(home record.Home, in CloudAskInput) error {
		return rolecontext.Open(home, in.RequestID, in.Text, rolecontext.Options{Person: in.By})
	})
	if err := connections.Open(f.srv.Home).SaveGitHub(f.v.User.Email, "ada", connections.GitHubToken{AccessToken: "ghu_" + strings.Repeat("b", 20)}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.srv.Access.ClaimProject(f.v.User, "snowball-fight", ""); err != nil {
		t.Fatal(err)
	}
	if err := f.srv.Home.RegisterProject(record.ConnectedProject{
		Name:       "snowball-fight",
		RepoDir:    record.ProjectDir(f.srv.Home.Dir, "snowball-fight"),
		Repository: "ada/snowball-fight",
	}); err != nil {
		t.Fatal(err)
	}
	rec := postForm(f.srv.startRequest, "/api/conversations", f.v, url.Values{"text": {"Build a memory game"}}, nil)
	var started struct{ ID string }
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &started) != nil || started.ID == "" {
		t.Fatalf("start = %d %s", rec.Code, rec.Body)
	}

	err := f.srv.confirmRequest(f.v, started.ID, "snowball-fight", false)
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("a new conversation confirmed into an existing project of the same name: %v", err)
	}
	if err := f.srv.confirmRequest(f.v, started.ID, "memory-game", false); err != nil {
		t.Fatalf("a free name is refused: %v", err)
	}
}

func TestSuggestedProjectNameSkipsRegisteredProjects(t *testing.T) {
	f := newChatFixture(t, false)
	for _, name := range []string{"snowball-fight", "snowball-fight-2"} {
		if err := f.srv.Home.RegisterProject(record.ConnectedProject{Name: name, Repository: "ada/" + name}); err != nil {
			t.Fatal(err)
		}
	}
	for in, want := range map[string]string{
		"snowball-fight": "snowball-fight-3",
		"memory-game":    "memory-game",
		"":               "",
	} {
		if got := f.srv.freeProjectName(in); got != want {
			t.Errorf("freeProjectName(%q) = %q, want %q", in, got, want)
		}
	}
}
