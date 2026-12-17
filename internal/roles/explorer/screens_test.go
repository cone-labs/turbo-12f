package explorer

import (
	"slices"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/spec"
)

func TestTheChangesScreensAreWhatTheReachProbeLooksFor(t *testing.T) {
	c := spec.Change{Screens: []spec.ScreenBrief{{ID: "title", Title: "Elf   Match"}, {ID: "board", Title: "Game board"}}}
	got := expectedScreens(Input{ScreenRefs: c.ScreenRefs()})
	want := []expectedScreen{{ID: "title", Title: "Elf Match"}, {ID: "board", Title: "Game board"}}
	if !slices.Equal(got, want) {
		t.Fatalf("expectedScreens = %+v, want %+v", got, want)
	}
	if got := expectedScreens(Input{}); len(got) != 0 {
		t.Fatalf("a change with no screens expects %+v, want none", got)
	}
}
