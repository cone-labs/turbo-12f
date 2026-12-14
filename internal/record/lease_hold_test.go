package record

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cone-labs/turbo-12f/internal/db"
	"github.com/cone-labs/turbo-12f/internal/db/dbtest"
)

func TestAHeldLeaseThatAnotherOwnerTookOverIsReportedWhenReleased(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	h, err := Open(dbtest.New(t), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	const ttl = 60 * time.Millisecond
	mine, err := h.DB.AcquireLease(ctx, "hold-kept", "owner-a", ttl)
	if err != nil {
		t.Fatal(err)
	}
	stolen, err := h.DB.AcquireLease(ctx, "hold-stolen", "owner-a", ttl)
	if err != nil {
		t.Fatal(err)
	}
	keep, lose := h.hold(mine), h.hold(stolen)
	if _, err := h.DB.Exec(ctx, `DELETE FROM leases WHERE name = 'hold-stolen'`); err != nil {
		t.Fatal(err)
	}
	if _, err := h.DB.AcquireLease(ctx, "hold-stolen", "owner-b", time.Minute); err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * ttl)
	if err := keep(); err != nil {
		t.Errorf("releasing a lease nobody took: %v", err)
	}
	if err := lose(); !errors.Is(err, db.ErrLeaseLost) {
		t.Errorf("releasing a lease another owner took = %v, want ErrLeaseLost", err)
	}
}
