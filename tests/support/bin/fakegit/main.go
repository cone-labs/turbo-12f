package main

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"syscall"
)

func main() {
	args := os.Args[1:]
	if slices.Contains(args, "push") {
		cwd, _ := os.Getwd()
		line, _ := json.Marshal(map[string]any{"argv": args, "cwd": cwd})
		log, err := os.OpenFile(os.Getenv("FAKE_PUSH_LOG"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			fmt.Fprintln(os.Stderr, "fake git:", err)
			os.Exit(1)
		}
		log.Write(append(line, '\n'))
		log.Close()
		if os.Getenv("FAKE_FAIL") == "push" && strings.Contains(strings.Join(args, " "), "demo-1") {
			fmt.Fprintln(os.Stderr, "fatal: unable to access the remote")
			os.Exit(1)
		}
		return
	}
	actual := os.Getenv("REAL_GIT")
	err := syscall.Exec(actual, append([]string{actual}, args...), os.Environ())
	fmt.Fprintf(os.Stderr, "fake git: cannot run %s: %v\n", actual, err)
	os.Exit(127)
}
