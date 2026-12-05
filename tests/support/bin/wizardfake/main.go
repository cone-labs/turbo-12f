package main

import (
	"os"
	"time"

	"github.com/huyle-gradion/turbo-12f/tests/support/wizardfake"
)

func main() {
	dir, _ := os.Getwd()
	os.Exit(wizardfake.Main(os.Args[0], os.Args[1:], dir, os.Getenv, os.Stdout, os.Stderr, time.Sleep))
}
