package core

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/cone-labs/turbo-12f/tests/support/fakedocker"
	"github.com/cone-labs/turbo-12f/tests/support/privatetmp"
	"github.com/cone-labs/turbo-12f/tests/support/repo"
)

var (
	t12Bin  string
	fakeBin string
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "t12-e2e-core-")
	if err != nil {
		panic(err)
	}
	t12Bin = filepath.Join(dir, "t12")
	if out, err := exec.Command("go", "build", "-o", t12Bin, repo.Path("cmd", "t12")).CombinedOutput(); err != nil {
		panic(fmt.Sprintf("building t12: %v\n%s", err, out))
	}
	fakeBin = filepath.Join(dir, "fakebin")
	if err := os.Mkdir(fakeBin, 0o755); err != nil {
		panic(err)
	}
	if err := fakedocker.Build(fakeBin); err != nil {
		panic(err)
	}
	code := privatetmp.Run(m)
	os.RemoveAll(dir)
	os.Exit(code)
}
