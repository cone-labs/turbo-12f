package fakedocker

import (
	"fmt"
	"os/exec"
	"path/filepath"

	"github.com/cone-labs/turbo-12f/tests/support/repo"
)

func Build(dir string) error {
	cmd := exec.Command("go", "build", "-buildvcs=false", "-o", filepath.Join(dir, "docker"), "github.com/cone-labs/turbo-12f/tests/support/bin/fakedocker")
	cmd.Dir = repo.Root()
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("building the fake docker: %v\n%s", err, out)
	}
	return nil
}
