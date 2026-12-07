package serial_test

import (
	"testing"

	"github.com/huyle-gradion/turbo-12f/tests/support/serial"
)

func TestSerialPanicsInAParallelTest(t *testing.T) {
	t.Run("parallel", func(t *testing.T) {
		t.Parallel()
		defer func() {
			if recover() == nil {
				t.Error("Serial in a parallel test did not panic")
			}
		}()
		serial.Serial(t)
	})
}
