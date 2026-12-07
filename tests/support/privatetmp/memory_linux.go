package privatetmp

import (
	"os"
	"syscall"
)

const (
	wOK        = 2 // W_OK, which the standard syscall package lacks
	tmpfsMagic = 0x01021994
	ramfsMagic = 0x858458f6
)

func memoryBacked(dir string) bool {
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil {
		return false
	}
	return int64(st.Type) == tmpfsMagic || int64(st.Type) == ramfsMagic
}

const minFree = 2 << 30

func memoryFolder() string {
	dir := os.Getenv("XDG_RUNTIME_DIR")
	var st syscall.Statfs_t
	if dir == "" || !memoryBacked(dir) || syscall.Access(dir, wOK) != nil || syscall.Statfs(dir, &st) != nil {
		return ""
	}
	if uint64(st.Bavail)*uint64(st.Bsize) < minFree {
		return ""
	}
	return dir
}
