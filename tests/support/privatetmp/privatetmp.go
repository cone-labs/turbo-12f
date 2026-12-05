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

// Setup points TMPDIR, which every process the tests start inherits, at a fresh folder and returns
// the function that removes it. The folder is in memory (tmpfs) when the host's temp dir is a disk:
// the factory's own code fsyncs every record it writes, and thousands of fsyncs on a disk took the
// unit tier from 2 s to 16-40 s. The folder's name is short: tests bind unix sockets below it, and a
// socket path is limited to 107 bytes. A process that cannot make the folder (a test binary the cage
// runs as a child, whose TMPDIR is not writable) runs the tests as it is. A TestMain that builds
// files before the tests run, and hard links them into the tests' folders, calls Setup first: a hard
// link does not cross file systems.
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
