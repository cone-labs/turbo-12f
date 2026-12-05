package main

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/db"
)

func startDBMeter(c *db.Client) (stop func()) {
	m := db.NewMeter(c, db.SourceWorker)
	ctx, cancel := context.WithCancel(context.Background())
	var loop sync.WaitGroup
	loop.Go(func() { m.Run(ctx) })

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		select {
		case sig := <-sigs:
			flush, done := context.WithTimeout(context.Background(), 5*time.Second)
			_ = m.Flush(flush)
			done()
			signal.Reset(syscall.SIGINT, syscall.SIGTERM)
			_ = syscall.Kill(os.Getpid(), sig.(syscall.Signal))
		case <-ctx.Done():
		}
	}()
	return func() {
		signal.Stop(sigs)
		cancel()
		loop.Wait()
	}
}
