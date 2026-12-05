package fakedocker

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
)

func Build(dir string) error {
	_, file, _, _ := runtime.Caller(0)
	cmd := exec.Command("go", "build", "-buildvcs=false", "-o", filepath.Join(dir, "docker"), "github.com/huyle-gradion/turbo-12f/tests/support/bin/fakedocker")
	cmd.Dir = filepath.Dir(file)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("building the fake docker: %v\n%s", err, out)
	}
	return nil
}
