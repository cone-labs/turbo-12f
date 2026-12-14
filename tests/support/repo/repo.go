package repo

import (
	"path/filepath"
	"runtime"
)

func Root() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..")
}

func Path(elem ...string) string {
	return filepath.Join(append([]string{Root()}, elem...)...)
}
