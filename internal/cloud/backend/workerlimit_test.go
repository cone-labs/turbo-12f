package backend

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/cone-labs/turbo-12f/tests/support/repo"
)

func TestTheWorkflowTimeoutIsTheWorkerRunLimitTheCredentialOutlives(t *testing.T) {
	raw, err := os.ReadFile(repo.Path(".github", "workflows", "t12-worker.yml"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^\s+timeout-minutes:\s*(\d+)\s*$`).FindSubmatch(raw)
	if m == nil {
		t.Fatal("t12-worker.yml has no timeout-minutes")
	}
	want := fmt.Sprint(int(workerRunLimit.Minutes()))
	if string(m[1]) != want {
		t.Fatalf("t12-worker.yml timeout-minutes = %s, workerRunLimit = %s minutes; the credential grant outlives only the run it was minted for", m[1], want)
	}
	if credentialGrantTTL <= workerRunLimit {
		t.Fatalf("credentialGrantTTL %v does not outlive the worker run limit %v", credentialGrantTTL, workerRunLimit)
	}
}
