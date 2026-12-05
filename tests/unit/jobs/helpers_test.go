package jobs

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/adapters/common"
)

func testEnv(vars map[string]string, client *http.Client) (common.Env, *bytes.Buffer) {
	stderr := &bytes.Buffer{}
	return common.Env{
		Stdout: &bytes.Buffer{}, Stderr: stderr,
		Getenv: func(key string) string { return vars[key] },
		HTTP:   client,
	}, stderr
}

func jobArgs(job any, repo, commit, home, out string) []string {
	data, err := json.Marshal(job)
	if err != nil {
		panic(err)
	}
	return []string{"job", "--job", string(data), "--repo", repo, "--commit", commit, "--home", home, "--out", out}
}

func readFindings(t *testing.T, path string) (findings []map[string]any, ok bool) {
	t.Helper()
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, false
	}
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Findings []map[string]any `json:"findings"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatalf("findings file is not JSON: %v\n%s", err, data)
	}
	if file.Findings == nil {
		t.Fatalf("findings file has no findings list: %s", data)
	}
	return file.Findings, true
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func lastRecord(home string) string { return filepath.Join(home, "jobs", "cubic", "cubic-last.json") }
