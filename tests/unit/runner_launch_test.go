package unit

import (
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/runner"
)

func TestRunningAProgramThatIsNotInstalledKeepsTheLookupErrorMatchable(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	_, err := runner.Run(runner.Spec{Argv: []string{"t12-no-such-program", "--flag"}, Dir: t.TempDir()})
	if err == nil || !strings.Contains(err.Error(), "cannot launch t12-no-such-program --flag") || !errors.Is(err, exec.ErrNotFound) {
		t.Fatalf("got %v, want the launch message wrapping exec.ErrNotFound", err)
	}
}
