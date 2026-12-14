package record_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/db"
	"github.com/cone-labs/turbo-12f/internal/record"
)

func finishWith(commandErr, releaseErr error) (err error) {
	defer record.ReleaseInto(&err, func() error { return releaseErr })
	return commandErr
}

func TestACommandWhoseLeaseWasLostReturnsTheLossEvenWhenItsWorkSucceeded(t *testing.T) {
	lost := fmt.Errorf("renew activity lease: %w", db.ErrLeaseLost)
	if err := finishWith(nil, lost); !errors.Is(err, db.ErrLeaseLost) {
		t.Fatalf("command that succeeded but lost its lease returned %v, want ErrLeaseLost", err)
	}
}

func TestACommandThatFailedKeepsItsErrorAlongsideALostLease(t *testing.T) {
	failure := errors.New("the command failed")
	err := finishWith(failure, db.ErrLeaseLost)
	if !errors.Is(err, failure) || !errors.Is(err, db.ErrLeaseLost) {
		t.Fatalf("returned %v, want both the failure and ErrLeaseLost", err)
	}
}

func TestACommandThatKeptItsLeaseReturnsOnlyItsOwnResult(t *testing.T) {
	failure := errors.New("the command failed")
	if err := finishWith(nil, nil); err != nil {
		t.Fatalf("clean command returned %v", err)
	}
	if err := finishWith(failure, nil); err != failure {
		t.Fatalf("failed command returned %v, want exactly its own error", err)
	}
}
