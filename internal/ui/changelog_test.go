package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestChangelogTopReleaseMatchesCurrentVersion(t *testing.T) {
	if len(factoryReleases) == 0 {
		t.Fatal("factoryReleases is empty")
	}
	if factoryReleases[0].Version != CurrentVersion {
		t.Fatalf("top release version = %q, want CurrentVersion %q", factoryReleases[0].Version, CurrentVersion)
	}
	var s Server
	rec := httptest.NewRecorder()
	s.changelogPage(rec, httptest.NewRequest(http.MethodGet, "/api/changelog", nil), viewer{})
	if rec.Code != http.StatusOK {
		t.Fatalf("changelogPage status = %d", rec.Code)
	}
	var page changelogPage
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatalf("decode changelog: %v", err)
	}
	if page.Version != CurrentVersion || len(page.Releases) == 0 || page.Releases[0].Version != CurrentVersion {
		t.Fatalf("unexpected changelog payload: %+v", page)
	}
}

func TestChangelogAndSessionReturnCurrentVersion(t *testing.T) {
	f := newAccountFixture(t)
	sid, _, err := f.acc.SignInPassword(f.op.Email, "operator-pass-123")
	if err != nil {
		t.Fatal(err)
	}
	cookie := &http.Cookie{Name: CookieName, Value: sid}
	h := f.srv.Handler()

	// Unauthenticated request to /api/changelog is rejected.
	unauth := httptest.NewRecorder()
	h.ServeHTTP(unauth, httptest.NewRequest(http.MethodGet, "/api/changelog", nil))
	if unauth.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated /api/changelog: got %d, want 401", unauth.Code)
	}

	// Signed-in request returns CurrentVersion and a matching top release entry.
	req := httptest.NewRequest(http.MethodGet, "/api/changelog", nil)
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/changelog: got %d (%s)", rec.Code, rec.Body.String())
	}
	var page changelogPage
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatalf("decode changelog: %v", err)
	}
	if page.Version != CurrentVersion {
		t.Fatalf("changelog version = %q, want %q", page.Version, CurrentVersion)
	}
	if len(page.Releases) == 0 || page.Releases[0].Version != CurrentVersion {
		t.Fatalf("top release version = %+v, want %q", page.Releases, CurrentVersion)
	}

	// Signed-in /api/session exposes matching releaseVersion.
	sreq := httptest.NewRequest(http.MethodGet, "/api/session", nil)
	sreq.AddCookie(cookie)
	srec := httptest.NewRecorder()
	h.ServeHTTP(srec, sreq)
	if srec.Code != http.StatusOK {
		t.Fatalf("GET /api/session: got %d", srec.Code)
	}
	var sess signedInSession
	if err := json.Unmarshal(srec.Body.Bytes(), &sess); err != nil {
		t.Fatalf("decode session: %v", err)
	}
	if sess.ReleaseVersion != CurrentVersion {
		t.Fatalf("session releaseVersion = %q, want %q", sess.ReleaseVersion, CurrentVersion)
	}
}
