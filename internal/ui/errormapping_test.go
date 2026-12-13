package ui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/adapters/ghcli"
	"github.com/cone-labs/turbo-12f/internal/db"
	"github.com/cone-labs/turbo-12f/internal/projectenv"
	"github.com/cone-labs/turbo-12f/internal/record"
)

func TestInfrastructureErrorsAreNotAnsweredAsConflicts(t *testing.T) {
	s := &Server{Log: &bytes.Buffer{}}
	cases := []struct {
		name   string
		err    error
		status int
	}{
		{"domain error", errors.New("nothing is paused"), http.StatusConflict},
		{"transient", fmt.Errorf("claim: %w", db.ErrTransient), http.StatusServiceUnavailable},
		{"quota", fmt.Errorf("claim: %w", db.ErrQuota), http.StatusServiceUnavailable},
		{"deadline", fmt.Errorf("claim: %w", context.DeadlineExceeded), http.StatusGatewayTimeout},
	}
	for _, c := range cases {
		t.Run("reply/"+c.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			s.reply(rec, c.err)
			if rec.Code != c.status {
				t.Fatalf("status = %d, want %d: %s", rec.Code, c.status, rec.Body)
			}
		})
		t.Run("action/"+c.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			s.writeActionResult(rec, conflictErr(c.err))
			if rec.Code != c.status {
				t.Fatalf("status = %d, want %d: %s", rec.Code, c.status, rec.Body)
			}
		})
		t.Run("denyOrFail/"+c.name, func(t *testing.T) {
			want := c.status
			if c.name == "domain error" {
				want = http.StatusBadRequest
			}
			rec := httptest.NewRecorder()
			s.denyOrFail(rec, c.err, http.StatusBadRequest)
			if rec.Code != want {
				t.Fatalf("status = %d, want %d: %s", rec.Code, want, rec.Body)
			}
		})
	}
	rec := httptest.NewRecorder()
	s.denyOrFail(rec, &db.Error{Message: "boom", Code: "XX000"}, http.StatusBadRequest)
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "XX000") {
		t.Fatalf("a database error reached the caller as %d %s", rec.Code, rec.Body)
	}
}

func TestProjectEnvironmentWithoutAKeyAnswersUnavailable(t *testing.T) {
	t.Setenv(projectenv.KeyEnv, "")
	f := newAccountFixture(t)
	if err := f.srv.Home.RegisterProject(record.ConnectedProject{Name: "shop", Repository: "acme/shop", RepoDir: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	f.srv.Log = &bytes.Buffer{}
	rec := postForm(f.srv.projectEnvSet, "/api/projects/shop/env", viewer{User: f.op},
		url.Values{"name": {"API_TOKEN"}, "value": {"x"}, "environments": {"production"}}, map[string]string{"project": "shop"})
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
}

func TestGitHubCallFailuresThatAreNotFromGitHubAreBadGatewayWithoutTheirText(t *testing.T) {
	s := &Server{Log: &bytes.Buffer{}}
	rec := httptest.NewRecorder()
	s.denyGitHubCall(rec, fmt.Errorf("read: %w", db.ErrTransient))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("a database failure answered %d: %s", rec.Code, rec.Body)
	}
	rec = httptest.NewRecorder()
	s.denyGitHubCall(rec, errors.New("exec: gh: file not found"))
	if rec.Code != http.StatusBadGateway || strings.Contains(rec.Body.String(), "exec") {
		t.Fatalf("an unclassified failure answered %d: %s", rec.Code, rec.Body)
	}
	rec = httptest.NewRecorder()
	s.denyGitHubCall(rec, &ghcli.Error{Kind: ghcli.KindNotFound, Msg: "no such repository"})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("a GitHub not-found answered %d: %s", rec.Code, rec.Body)
	}
	if err := githubCallError(errors.New("exec failed")); errors.As(err, new(*actionError)) {
		t.Fatalf("an unclassified failure became an action error: %v", err)
	}
}

func TestMissingFilesAre404ButOtherReadFailuresAreNot(t *testing.T) {
	s := &Server{Log: &bytes.Buffer{}}
	for _, c := range []struct {
		err    error
		status int
	}{
		{fmt.Errorf("blob: %w", record.ErrNoFile), http.StatusNotFound},
		{db.ErrNotFound, http.StatusNotFound},
		{db.ErrTransient, http.StatusServiceUnavailable},
		{errors.New("blob was changed"), http.StatusInternalServerError},
	} {
		rec := httptest.NewRecorder()
		s.notFoundOrFail(rec, c.err)
		if rec.Code != c.status {
			t.Errorf("%v: status = %d, want %d", c.err, rec.Code, c.status)
		}
	}
}

func TestAnOversizedFormIsTooLargeNotBadRequest(t *testing.T) {
	body := strings.NewReader("text=" + strings.Repeat("a", 64))
	req := httptest.NewRequest(http.MethodPost, "/", body)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	req.Body = http.MaxBytesReader(rec, req.Body, 8)
	_, _, _, err := parseRequestForm(rec, req, "could not read submission")
	if err == nil {
		t.Fatal("an oversized form parsed")
	}
	denyForm(rec, err)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body)
	}
	rec = httptest.NewRecorder()
	denyForm(rec, errors.New("could not read submission: bad"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestNoSignInLinkIsLoggedWhenTheFactoryRunsInTheCloud(t *testing.T) {
	for _, c := range []struct {
		name     string
		cloud    CloudBackend
		wantLink bool
	}{
		{"local", nil, true},
		{"cloud", stubCloudBackend{}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			var log bytes.Buffer
			s := &Server{Log: &log, Cloud: c.cloud, BaseURL: "https://t12.example.com"}
			s.send("ada@example.com", "Your sign-in link", "Open this link:\n\n"+s.linkURL("SECRET-TOKEN")+"\n")
			if got := strings.Contains(log.String(), "SECRET-TOKEN"); got != c.wantLink {
				t.Fatalf("link in log = %v, want %v: %q", got, c.wantLink, log.String())
			}
			if !strings.Contains(log.String(), "ada@example.com") {
				t.Fatalf("the log does not say who was not mailed: %q", log.String())
			}
		})
	}
}
