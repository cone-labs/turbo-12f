package record

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/cone-labs/turbo-12f/internal/db"
	"github.com/cone-labs/turbo-12f/internal/db/dbtest"
)

func takeOverLease(t *testing.T, h Home, name string) {
	t.Helper()
	ctx := context.Background()
	if _, err := h.DB.Exec(ctx, `DELETE FROM leases WHERE name = $1`, name); err != nil {
		t.Fatal(err)
	}
	if _, err := h.DB.AcquireLease(ctx, name, "owner-b", time.Minute); err != nil {
		t.Fatal(err)
	}
}

func TestLockBodiesSeeTheLeaseLostWhileTheyRun(t *testing.T) {
	const req = "r-1"
	shortLeases := 150 * time.Millisecond
	previous := leaseTTL
	leaseTTL = shortLeases
	t.Cleanup(func() { leaseTTL = previous })

	cases := []struct {
		name  string
		lost  string
		start func(h Home, fn func(context.Context) error) error
	}{
		{"Lock", "home:l", func(h Home, fn func(context.Context) error) error { return h.Lock("l", fn) }},
		{"LockWait", "home:l", func(h Home, fn func(context.Context) error) error { return h.LockWait("l", fn) }},
		{"LockRequest", "req:run:" + req, func(h Home, fn func(context.Context) error) error {
			return h.LockRequest(LockRun, req, fn)
		}},
		{"LockRequests outer lease", "req:run-merge:" + req, func(h Home, fn func(context.Context) error) error {
			return h.LockRequests([]RequestLock{LockRunMerge, LockRun}, req, fn)
		}},
		{"LockRequests inner lease", "req:run:" + req, func(h Home, fn func(context.Context) error) error {
			return h.LockRequests([]RequestLock{LockRunMerge, LockRun}, req, fn)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h, err := Open(dbtest.New(t), t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			var cause error
			err = c.start(h, func(ctx context.Context) error {
				takeOverLease(t, h, c.lost)
				select {
				case <-ctx.Done():
					cause = context.Cause(ctx)
					return ctx.Err()
				case <-time.After(20 * time.Second):
					return errors.New("the body never saw the lease it lost")
				}
			})
			if !errors.Is(cause, db.ErrLeaseLost) {
				t.Fatalf("context.Cause in the body = %v, want ErrLeaseLost (command returned %v)", cause, err)
			}
			if !errors.Is(err, db.ErrLeaseLost) {
				t.Fatalf("command returned %v, want ErrLeaseLost", err)
			}
			msg := err.Error()
			if strings.Count(msg, "lease lost") > 0 || strings.Contains(msg, "\n") || !strings.Contains(msg, "Run it again to resume") {
				t.Fatalf("a lost lock is reported as %q, want one line saying another command took the lock and to run again", msg)
			}
		})
	}
}

func TestWithinCancelsWithTheOuterCauseAndKeepsTheInnerOne(t *testing.T) {
	errLost := errors.New("outer lease lost")
	outer, cancelOuter := context.WithCancelCause(context.Background())
	inner, cancelInner := context.WithCancelCause(context.Background())
	defer cancelInner(nil)
	both, stop := Within(inner, outer)
	defer stop()
	if both.Err() != nil {
		t.Fatal("a derived context started cancelled")
	}
	cancelOuter(errLost)
	select {
	case <-both.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("losing the outer context did not cancel the derived one")
	}
	if !errors.Is(context.Cause(both), errLost) {
		t.Fatalf("cause = %v, want the outer cause", context.Cause(both))
	}

	errInner := errors.New("inner lease lost")
	outer2, cancelOuter2 := context.WithCancel(context.Background())
	defer cancelOuter2()
	inner2, cancelInner2 := context.WithCancelCause(context.Background())
	both2, stop2 := Within(inner2, outer2)
	defer stop2()
	cancelInner2(errInner)
	if !errors.Is(context.Cause(both2), errInner) {
		t.Fatalf("cause = %v, want the inner cause", context.Cause(both2))
	}
}
