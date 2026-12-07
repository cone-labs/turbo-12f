package mutate_test

import (
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"

	_ "github.com/huyle-gradion/turbo-12f/internal/cage"
)

func TestAHelperStartedWithTheWrongArgumentsExitsInsteadOfRunningTheTests(t *testing.T) {
	t.Parallel()
	if runtime.GOOS != "linux" {
		t.Skip("the t12-landlock-exec and t12-cage-init re-exec hooks exist only in the Linux build")
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, argv := range [][]string{
		{"t12-landlock-exec", "-test.run=^$"},
		{"t12-cage-init", "-test.run=^$", "extra"},
	} {
		cmd := exec.Command(self)
		cmd.Args = argv
		cmd.ExtraFiles = []*os.File{os.Stderr}
		start := time.Now()
		out, err := cmd.CombinedOutput()
		if err == nil {
			t.Errorf("%q exited 0 (ran as the test binary); output %q", argv, out)
		}
		if time.Since(start) > 5*time.Second {
			t.Errorf("%q took %v", argv, time.Since(start))
		}
	}
}
