package mutate_test

import (
	"context"
	"runtime"
	"syscall"
	"testing"
	"time"

	"github.com/cone-labs/turbo-12f/internal/model"
	"github.com/cone-labs/turbo-12f/internal/record/recordtest"
)

func TestWithRunLockWaitsForTheHolderWithoutBurningCPU(t *testing.T) {
	home := recordtest.New(t)
	held, release := make(chan struct{}), make(chan struct{})
	holderDone := make(chan error, 1)
	go func() {
		holderDone <- model.WithRunLock(home, "t", func(context.Context) error {
			close(held)
			<-release
			return nil
		})
	}()
	<-held

	type outcome struct {
		cpu            time.Duration
		err            error
		isAfterRelease bool
	}
	released := make(chan struct{})
	done := make(chan outcome, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		cpu := func() time.Duration {
			var ru syscall.Rusage
			if err := syscall.Getrusage(syscall.RUSAGE_THREAD, &ru); err != nil {
				return 0
			}
			return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
		}
		before := cpu()
		var out outcome
		out.err = model.WithRunLock(home, "t", func(context.Context) error {
			select {
			case <-released:
				out.isAfterRelease = true
			default:
			}
			return nil
		})
		out.cpu = cpu() - before
		done <- out
	}()
	time.Sleep(400 * time.Millisecond)
	close(released)
	close(release)
	if err := <-holderDone; err != nil {
		t.Fatal(err)
	}
	out := <-done
	if out.err != nil {
		t.Fatalf("the second command failed instead of waiting: %v", out.err)
	}
	if !out.isAfterRelease {
		t.Error("the second command ran while the first still held the lock")
	}
	if out.cpu > 60*time.Millisecond {
		t.Errorf("the waiting command used %v of CPU in 400 ms; it must sleep between attempts", out.cpu)
	}
}
