// A file that any process holds open for writing cannot be executed (ETXTBSY). A child forked by
// another goroutine inherits every open descriptor until its own exec, and os/exec takes
// syscall.ForkLock to fork.
package exefile

import (
	"os"
	"syscall"
)

func Write(path string, data []byte, perm os.FileMode) error {
	syscall.ForkLock.RLock()
	defer syscall.ForkLock.RUnlock()
	return os.WriteFile(path, data, perm)
}
