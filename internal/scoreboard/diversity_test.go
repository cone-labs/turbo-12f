package scoreboard

import (
	"strings"
	"testing"
)

func TestDiversitySeparatesTheSameIdeaFromDifferentOnes(t *testing.T) {
	d := Diverse([]Concept{
		{Label: "a", Journey: "Pick an elf, throw snowballs at rival elves before the timer ends, then see the winner"},
		{Label: "b", Journey: "Throw snowballs across a snowy yard to hit the other player, then play again"},
		{Label: "c", Journey: "Steer Santa's sleigh to catch falling presents and dodge chimneys"},
		{Label: "d", Journey: "Match pairs of ornaments in a memory grid before time runs out"},
	})
	byPair := map[string]Pair{}
	for _, p := range d.Pairs {
		byPair[p.A+p.B] = p
	}
	if p := byPair["ab"]; !p.Same || len(p.Shared) == 0 || p.Shared[0] != "snowball-fight" {
		t.Errorf("a and b are both snowball fights: %+v", p)
	}
	if p := byPair["ac"]; p.Same {
		t.Errorf("a and c are different ideas: %+v", p)
	}
	if d.Distinct != 3 {
		t.Errorf("distinct = %d, want 3 (a=b, c, d)", d.Distinct)
	}
	if !strings.Contains(d.String(), "3 distinct idea(s) in 4 run(s)") {
		t.Errorf("summary missing:\n%s", d)
	}
}

func TestOverlapIsSymmetricAndZeroForNothingShared(t *testing.T) {
	if Overlap("throw snowballs at elves", "throw snowballs at elves") != 1 {
		t.Error("identical texts overlap fully")
	}
	if Overlap("throw snowballs", "match ornaments") != 0 || Overlap("", "anything here") != 0 {
		t.Error("nothing shared means 0")
	}
	if a, b := Overlap("steer the sleigh quickly", "sleigh steering quickly"), Overlap("sleigh steering quickly", "steer the sleigh quickly"); a != b {
		t.Errorf("overlap not symmetric: %v vs %v", a, b)
	}
}

func TestHighWordOverlapIsTheSameIdeaEvenWithoutAGenreKeyword(t *testing.T) {
	d := Diverse([]Concept{
		{Label: "a", Journey: "Open the garden planner, add a bed, name each plant, save the plan"},
		{Label: "b", Journey: "Open the garden planner, add a bed, name each plant, and save the plan"},
	})
	if !d.Pairs[0].Same || d.Distinct != 1 {
		t.Fatalf("%+v", d)
	}
}
