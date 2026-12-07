// Package serial marks a test that must not run in parallel with others.
package serial

import "testing"

// Serial fails the test (Go's testing panics) if it, or its parent, called t.Parallel.
func Serial(t testing.TB) {
	t.Helper()
	t.Setenv("T12_TEST_SERIAL", "1")
}
