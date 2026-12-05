package observer_test

import (
	"os"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/projectenv"
)

func TestMain(m *testing.M) {
	_ = os.Setenv(projectenv.KeyEnv, projectenv.GenerateKey())
	_ = os.Setenv("T12_SHARED_CREDENTIALS", "1")
	os.Exit(m.Run())
}
