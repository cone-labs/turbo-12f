package delivery_test

import (
	"testing"

	"github.com/huyle-gradion/turbo-12f/tests/support/forgecontract"
)

func TestForgeContract(t *testing.T) {
	t.Parallel()
	forgecontract.Run(t, newHarness, false)
}

func TestAsanaContract(t *testing.T) {
	t.Parallel()
	forgecontract.RunAsana(t, newHarness, false)
}
