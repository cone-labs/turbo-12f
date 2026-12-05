package main

import (
	"fmt"
	"io"
	"os"

	"github.com/huyle-gradion/turbo-12f/tests/support/ccfake"
)

func main() {
	in, err := io.ReadAll(os.Stdin)
	if err == nil {
		dir := os.Getenv("CCFAKE_DIR")
		if dir == "" {
			dir = os.TempDir()
		}
		var out []byte
		if out, err = ccfake.Delegate(in, os.Getenv, dir); err == nil {
			fmt.Println(string(out))
			return
		}
	}
	fmt.Fprintln(os.Stderr, "ccdelegate:", err)
	os.Exit(1)
}
