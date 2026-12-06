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

// A unix socket path is limited to 107 bytes, and a hard link does not cross file systems.
func Setup() (cleanup func()) {
	for _, parent := range parents() {
		if dir, err := os.MkdirTemp(parent, "t12-"); err == nil {
			// A real path: tests compare it with what a tool prints, and macOS's /var/folders is a link to /private/var.
			if real, err := filepath.EvalSymlinks(dir); err == nil {
				dir = real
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
