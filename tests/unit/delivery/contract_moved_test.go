package delivery_test

import (
	"testing"

	"github.com/cone-labs/turbo-12f/tests/support/forgecontract"
)

func TestAsanaContractOverARealListener(t *testing.T) {
	t.Parallel()
	forgecontract.RunAsana(t, newHarnessIO, false)
}
