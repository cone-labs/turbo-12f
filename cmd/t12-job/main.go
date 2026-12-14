package main

import (
	"os"

	"github.com/cone-labs/turbo-12f/internal/adapters/common"
	"github.com/cone-labs/turbo-12f/internal/jobrun"
)

func main() { os.Exit(jobrun.Main(os.Args[1:], common.OSEnv())) }
