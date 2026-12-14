package safego

import (
	"fmt"
	"io"
	"runtime/debug"
	"sync"
)

func Run(log io.Writer, name string, f func()) {
	defer func() {
		if r := recover(); r != nil && log != nil {
			fmt.Fprintf(log, "%s: panic: %v\n%s", name, r, debug.Stack())
		}
	}()
	f()
}

func Go(log io.Writer, name string, f func()) {
	go Run(log, name, f)
}

func GoErr(wg *sync.WaitGroup, errp *error, name string, f func()) {
	wg.Go(func() {
		defer func() {
			if r := recover(); r != nil {
				*errp = fmt.Errorf("%s: panic: %v", name, r)
			}
		}()
		f()
	})
}
