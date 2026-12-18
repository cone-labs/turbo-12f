package model

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cone-labs/turbo-12f/internal/db"
	"github.com/cone-labs/turbo-12f/internal/record/recordtest"
)

func TestLockBodiesSeeTheLeaseLostWhileTheyRun(t *testing.T) {
	h := recordtest.New(t)
	err := withLease(h, "run:demo-1", 150*time.Millisecond, "run is busy", func(ctx context.Context) error {
		bg := context.Background()
		if _, err := h.DB.Exec(bg, `DELETE FROM leases WHERE name = 'run:demo-1'`); err != nil {
			t.Fatal(err)
		}
		if _, err := h.DB.AcquireLease(bg, "run:demo-1", "owner-b", time.Minute); err != nil {
			t.Fatal(err)
		}
		select {
		case <-ctx.Done():
			if !errors.Is(context.Cause(ctx), db.ErrLeaseLost) {
				t.Errorf("context.Cause in the body = %v, want ErrLeaseLost", context.Cause(ctx))
			}
			return ctx.Err()
		case <-time.After(20 * time.Second):
			return errors.New("the body never saw the lease it lost")
		}
	})
	if !errors.Is(err, db.ErrLeaseLost) {
		t.Fatalf("withLease returned %v, want ErrLeaseLost", err)
	}
}
