package serial

import "testing"

// Serial panics if the test, or its parent, called t.Parallel (T.Setenv).
func Serial(t testing.TB) {
	t.Helper()
	t.Setenv("T12_TEST_SERIAL", "1")
}
