package runner

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/db/dbtest"
	"github.com/huyle-gradion/turbo-12f/internal/record"
	"github.com/huyle-gradion/turbo-12f/internal/record/recordtest"
	"github.com/huyle-gradion/turbo-12f/tests/support/privatetmp"
	"github.com/huyle-gradion/turbo-12f/tests/support/runnerfix"
)

var (
	bins, shared string
	// slots caps how many runs are built and driven at once: every run compiles Go and runs real
	// test processes, and the core refuses a unit tier that a busy machine slows past its 10 s.
	slots       = make(chan struct{}, 4)
	schemas     dbtest.Keep
	sharedMu    sync.Mutex
	sharedHomes = map[*runnerfix.Shared]sharedHome{}
)

type sharedHome struct {
	root string
	h    record.Home
}

func slot(t *testing.T) {
	t.Helper()
	slots <- struct{}{}
	t.Cleanup(func() { <-slots })
}

func TestMain(m *testing.M) {
	// The programs are built into the private folder: the fixtures hard link them, and a hard link
	// does not cross file systems.
	cleanup := privatetmp.Setup()
	dir, err := os.MkdirTemp("", "t12-runner-e2e-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	bins, shared = filepath.Join(dir, "bin"), filepath.Join(dir, "shared")
	for _, d := range []string{bins, shared} {
		if err := os.Mkdir(d, 0o755); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	runnerfix.TimedLock = filepath.Join(dir, "timed.lock")
	code := 1
	if err := runnerfix.Build(bins); err != nil {
		fmt.Fprintln(os.Stderr, err)
	} else {
		code = m.Run()
	}
	schemas.Drop()
	os.RemoveAll(dir)
	cleanup()
	os.Exit(code)
}

func fixture(t *testing.T, o runnerfix.Options) *runnerfix.Fixture {
	t.Helper()
	slot(t)
	if o.Home.DB == nil {
		o.Home = recordtest.New(t)
	}
	return runnerfix.New(t, t.TempDir(), bins, o)
}

func driven(t *testing.T, o runnerfix.Options, d runnerfix.Drive) *runnerfix.Fixture {
	t.Helper()
	f := fixture(t, o)
	f.Drive(d)
	return f
}

func sharedRun(t *testing.T, s *runnerfix.Shared, o runnerfix.Options, d runnerfix.Drive) *runnerfix.Fixture {
	t.Helper()
	// The schema is made with the real t, before the once: a Skip inside the once would poison every test.
	sh := sharedHomeOf(t, s)
	return s.Get(t, func(rt runnerfix.T) *runnerfix.Fixture {
		slot(t)
		o.Home = sh.h
		f := runnerfix.New(rt, sh.root, bins, o)
		f.Drive(d)
		return f
	})
}

func sharedHomeOf(t *testing.T, s *runnerfix.Shared) sharedHome {
	t.Helper()
	sharedMu.Lock()
	defer sharedMu.Unlock()
	if sh, ok := sharedHomes[s]; ok {
		return sh
	}
	root, err := os.MkdirTemp(shared, "run-")
	if err != nil {
		t.Fatal(err)
	}
	sh := sharedHome{root: root, h: recordtest.Kept(t, &schemas, filepath.Join(root, "state"))}
	sharedHomes[s] = sh
	return sh
}

func gitOutput(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}
