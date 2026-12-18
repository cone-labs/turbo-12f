package ui

import (
	"testing"

	"github.com/cone-labs/turbo-12f/internal/record"
)

func TestSnapshotProjectMatchIsDeterministicAndPrefersTheRepo(t *testing.T) {
	snaps := map[string]record.ConnectedProject{
		"alpha": {Repository: "acme/shared"},
		"beta":  {Repository: "ACME/shared"},
		"gamma": {Repository: "acme/other"},
		"delta": {Repository: "acme/delta"},
	}
	for range 200 {
		if name, _, ok := matchSnapshotProject(snaps, "acme/shared", ""); !ok || name != "alpha" {
			t.Fatalf("two projects share the repo: want the first by name, got %q %v", name, ok)
		}
		if name, _, ok := matchSnapshotProject(snaps, "acme/other", "delta"); !ok || name != "gamma" {
			t.Fatalf("a repo match comes before a name match, got %q %v", name, ok)
		}
	}
	if name, snap, ok := matchSnapshotProject(snaps, "nobody/none", "delta"); !ok || name != "delta" || snap.Repository != "acme/delta" {
		t.Fatalf("with no repo match the name decides, got %q %v", name, ok)
	}
	if _, _, ok := matchSnapshotProject(snaps, "", ""); ok {
		t.Fatal("nothing to match on must match nothing")
	}
}
