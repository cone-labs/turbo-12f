package ui_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/connections"
	"github.com/huyle-gradion/turbo-12f/internal/projectenv"
)

func TestMain(m *testing.M) {
	_ = os.Setenv(projectenv.KeyEnv, projectenv.GenerateKey())
	_ = os.Setenv("T12_SHARED_CREDENTIALS", "1")
	os.Exit(m.Run())
}

func (a *app) connectFake(session string) {
	a.t.Helper()
	u, ok, err := a.acc.User(session)
	if err != nil || !ok {
		a.t.Fatalf("no account behind session: %v %v", ok, err)
	}
	store := connections.Open(a.home)
	if err := store.Save(u.Email, connections.Agy, map[string]string{connections.FieldGeminiKey: "AIza-fake-" + strings.Repeat("k", 20)}, "", time.Time{}); err != nil {
		a.t.Fatal(err)
	}
	if err := store.Save(u.Email, connections.Omp, map[string]string{connections.FieldAnthropicKey: "sk-ant-fake-" + strings.Repeat("k", 20)}, "", time.Time{}); err != nil {
		a.t.Fatal(err)
	}
}

func (a *app) disconnectAI(email string) {
	a.t.Helper()
	for _, kind := range []string{connections.Agy, connections.Omp} {
		if _, err := connections.Open(a.home).Delete(email, kind); err != nil {
			a.t.Fatal(err)
		}
	}
}

func (a *app) connectGitHub(session string) {
	a.t.Helper()
	u, ok, err := a.acc.User(session)
	if err != nil || !ok {
		a.t.Fatalf("no account behind session: %v %v", ok, err)
	}
	if err := connections.Open(a.home).SaveGitHub(u.Email, strings.Split(u.Email, "@")[0], connections.GitHubToken{AccessToken: "ghu_fake_" + strings.Repeat("x", 20)}); err != nil {
		a.t.Fatal(err)
	}
}
