package record_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cone-labs/turbo-12f/internal/db"
	"github.com/cone-labs/turbo-12f/internal/record"
	"github.com/cone-labs/turbo-12f/internal/record/recordtest"
)

func takeOver(t *testing.T, home record.Home, name string) {
	t.Helper()
	ctx := context.Background()
	if _, err := home.DB.Exec(ctx, `DELETE FROM leases WHERE name = $1`, name); err != nil {
		t.Fatal(err)
	}
	if _, err := home.DB.AcquireLease(ctx, name, "owner-b", time.Minute); err != nil {
		t.Fatal(err)
	}
}

func TestHoldLeaseReportsALeaseAnotherOwnerTookOverWhenReleased(t *testing.T) {
	t.Parallel()
	home := recordtest.New(t)
	const ttl = 60 * time.Millisecond
	release, err := home.HoldLease("lost-hold", ttl, 0)
	if err != nil {
		t.Fatal(err)
	}
	takeOver(t, home, "lost-hold")
	time.Sleep(10 * ttl)
	if err := release(); !errors.Is(err, db.ErrLeaseLost) {
		t.Fatalf("release of a taken-over HoldLease = %v, want ErrLeaseLost", err)
	}
	if err := release(); !errors.Is(err, db.ErrLeaseLost) {
		t.Fatalf("second release = %v, want the same ErrLeaseLost", err)
	}
}

func TestAcquireActivityReportsALeaseAnotherOwnerTookOverWhenReleased(t *testing.T) {
	t.Parallel()
	home := recordtest.New(t)
	release, err := home.AcquireActivity()
	if err != nil {
		t.Fatal(err)
	}
	held, err := home.DB.LeasesWithPrefix(context.Background(), "activity:")
	if err != nil || len(held) != 1 {
		t.Fatalf("activity leases = %v, %v, want exactly one", held, err)
	}
	takeOver(t, home, held[0].Name)
	time.Sleep(11 * time.Second)
	if err := release(); !errors.Is(err, db.ErrLeaseLost) {
		t.Fatalf("release of a taken-over AcquireActivity = %v, want ErrLeaseLost", err)
	}
}

func TestTryExclusiveActivityReportsALeaseAnotherOwnerTookOverWhenReleased(t *testing.T) {
	t.Parallel()
	home := recordtest.New(t)
	release, busy, err := home.TryExclusiveActivity()
	if err != nil || busy {
		t.Fatalf("TryExclusiveActivity = (%v, %v)", busy, err)
	}
	held, err := home.DB.LeasesWithPrefix(context.Background(), "home:activity-drain")
	if err != nil || len(held) != 1 {
		t.Fatalf("drain leases = %v, %v, want exactly one", held, err)
	}
	takeOver(t, home, held[0].Name)
	time.Sleep(21 * time.Second)
	if err := release(); !errors.Is(err, db.ErrLeaseLost) {
		t.Fatalf("release of a taken-over TryExclusiveActivity = %v, want ErrLeaseLost", err)
	}
}
