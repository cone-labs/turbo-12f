package privatetmp

import (
	"os"
	"path/filepath"
	"testing"
)

var Parent string

func Run(m *testing.M) int {
	defer Setup()()
	return m.Run()
}

// Unix socket paths are limited to 107 bytes, and hard links do not cross file systems.
func Setup() (cleanup func()) {
	for _, parent := range parents() {
		if dir, err := os.MkdirTemp(parent, "t12-"); err == nil {
			// macOS's /var/folders is a link to /private/var.
			if actual, err := filepath.EvalSymlinks(dir); err == nil {
				dir = actual
			}
			os.Setenv("TMPDIR", dir)
			Parent = parent
			return func() { os.RemoveAll(dir) }
		}
	}
	return func() {}
}

func parents() []string {
	host := os.TempDir()
	if shm := memoryFolder(); shm != "" && !memoryBacked(host) {
		return []string{shm, host}
	}
	return []string{host}
}
