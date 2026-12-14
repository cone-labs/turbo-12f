package system

import (
	"os"
	"testing"

	"github.com/cone-labs/turbo-12f/tests/support/privatetmp"
)

func TestMain(m *testing.M) { os.Exit(privatetmp.Run(m)) }
