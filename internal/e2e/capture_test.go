package e2e

import (
	"strings"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/spec"
)

func TestSupportCaptureMaskIsMutableArray(t *testing.T) {
	files := Support(spec.Change{})
	got := files[CapturePath]
	if !strings.Contains(got, "const cover = { ...options, mask: [page.locator(MOTION)] };") {
		t.Fatalf("expected mutable mask array in capture.ts, got:\n%s", got)
	}
	if strings.Contains(got, "mask: [page.locator(MOTION)] } as const") {
		t.Fatalf("capture.ts still uses `as const` on mask options")
	}
}
