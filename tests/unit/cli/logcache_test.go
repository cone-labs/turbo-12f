package cli_test

import (
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/cli"
	"github.com/huyle-gradion/turbo-12f/internal/db"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/record/recordtest"
)

func TestACommandReadsTheLogOnceAndAColdOneStartsFromTheSnapshot(t *testing.T) {
	t.Parallel()
	home := recordtest.New(t)
	const req = "r-20261202-100000-lc01"
	if _, err := home.Create(req, map[string]any{"title": "Shop"}); err != nil {
		t.Fatal(err)
	}
	pad := strings.Repeat("the person wrote a long paragraph about the shop; ", 80)
	for i := range 120 {
		if _, err := home.Append(req, record.Event{Type: record.EvInput, Detail: map[string]any{"i": i, "text": pad}}); err != nil {
			t.Fatal(err)
		}
	}
	whole := home.DB.Bytes()
	if _, err := home.Events(req); err != nil {
		t.Fatal(err)
	}
	whole = home.DB.Bytes() - whole

	process := func() (out string, bytes int64) {
		t.Helper()
		c, err := home.DB.WithSchema(home.DB.Schema())
		if err != nil {
			t.Fatal(err)
		}
		return runProcess(t, c, home.Dir, req)
	}
	out1, first := process()
	if first > 2*whole {
		t.Fatalf("a cold command with no snapshot read %d bytes; the log is %d", first, whole)
	}
	out2, second := process()
	if second > whole/3 {
		t.Fatalf("a cold command with a snapshot read %d bytes; the log is %d", second, whole)
	}
	if out1 != out2 {
		t.Fatalf("the same command printed other things on a snapshot:\n%s\n---\n%s", out1, out2)
	}
}

func runProcess(t *testing.T, c *db.Client, dir, req string) (string, int64) {
	t.Helper()
	before := c.Bytes()
	code, out, errOut := runCLI(cli.Deps{DB: c}, "request", "report", "--home", dir, "--request", req)
	if code != 0 {
		t.Fatalf("request report: %d %s", code, errOut)
	}
	return out, c.Bytes() - before
}
