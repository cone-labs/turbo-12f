package record_test

import (
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/record"
)

func TestDecisionsKeepTheLastWriteOfAnIDAtItsFirstPosition(t *testing.T) {
	home := newHome(t)
	write := func(id, choice string) {
		t.Helper()
		if _, err := home.WriteDecision(record.Decision{ID: id, Request: req, Kind: "k", Question: "q " + id, Choice: choice, Reason: "r", By: "b"}); err != nil {
			t.Fatal(err)
		}
	}
	write("a", "first")
	write("", "unnamed one")
	write("b", "only")
	write("a", "second")
	write("", "unnamed two")
	ds, err := home.Decisions(req)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, d := range ds {
		got = append(got, d.ID+"="+d.Choice)
	}
	if len(ds) != 4 || ds[0].ID != "a" || ds[0].Choice != "second" || ds[1].Choice != "unnamed one" || ds[2].ID != "b" || ds[3].Choice != "unnamed two" {
		t.Fatalf("decisions %v", got)
	}
}
