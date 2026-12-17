package scoreboard

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestEveryShippedBriefParsesAndTheSetCoversModesAndAnswerKinds(t *testing.T) {
	briefs, err := Briefs()
	if err != nil {
		t.Fatal(err)
	}
	if len(briefs) != 10 {
		t.Fatalf("%d briefs, want 10", len(briefs))
	}
	modes := map[string]bool{}
	kinds := map[AnswerKind]bool{}
	for _, b := range briefs {
		modes[b.Mode] = true
		for _, s := range b.Persona {
			a, err := ParseAnswer(s)
			if err != nil {
				t.Fatalf("%s: %v", b.ID, err)
			}
			kinds[a.Kind] = true
		}
	}
	for _, m := range Modes {
		if !modes[m] {
			t.Errorf("no brief in %s mode", m)
		}
	}
	for _, k := range AnswerKinds {
		if !kinds[k] {
			t.Errorf("no persona uses %s", k)
		}
	}
	if _, err := FindBrief(briefs, "christmas-game"); err != nil {
		t.Error(err)
	}
	if _, err := FindBrief(briefs, "nope"); err == nil || !strings.Contains(err.Error(), "christmas-game") {
		t.Errorf("an unknown brief should list the known ones, got %v", err)
	}
}

func brief(body string) fstest.MapFS {
	return fstest.MapFS{"b/one.json": {Data: []byte(body)}}
}

const okPersona = `"persona":{"pages":"pick-recommended","core_journey":"pick-nth:2","look":"hand-back"}`

func TestValidatorRejectsBriefsThatCannotDriveAnIntake(t *testing.T) {
	cases := map[string]struct{ body, want string }{
		"ok":               {`{"id":"one","request":"a site","mode":"daily",` + okPersona + `}`, ""},
		"no request":       {`{"id":"one","request":" ","mode":"daily",` + okPersona + `}`, "request is empty"},
		"bad mode":         {`{"id":"one","request":"a","mode":"expert",` + okPersona + `}`, "mode"},
		"bad id":           {`{"id":"One Two","request":"a","mode":"daily",` + okPersona + `}`, "brief id"},
		"missing look":     {`{"id":"one","request":"a","mode":"daily","persona":{"pages":"hand-back","core_journey":"hand-back"}}`, "no answer for look"},
		"nth zero":         {`{"id":"one","request":"a","mode":"daily","persona":{"pages":"pick-nth:0","core_journey":"hand-back","look":"hand-back"}}`, "pick-nth"},
		"empty own words":  {`{"id":"one","request":"a","mode":"daily","persona":{"pages":"own-words:  ","core_journey":"hand-back","look":"hand-back"}}`, "own-words"},
		"unknown kind":     {`{"id":"one","request":"a","mode":"daily","persona":{"pages":"agree","core_journey":"hand-back","look":"hand-back"}}`, "not pick-recommended"},
		"unknown question": {`{"id":"one","request":"a","mode":"daily","persona":{"pages":"hand-back","core_journey":"hand-back","look":"hand-back","colour":"hand-back"}}`, "colour"},
		"unknown field":    {`{"id":"one","request":"a","mode":"daily","modes":1,` + okPersona + `}`, "unknown field"},
	}
	for name, c := range cases {
		_, err := LoadBriefs(brief(c.body), "b")
		switch {
		case c.want == "" && err != nil:
			t.Errorf("%s: %v", name, err)
		case c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)):
			t.Errorf("%s: err = %v, want it to mention %q", name, err, c.want)
		}
	}
}

func TestDuplicateBriefIDsAreRejected(t *testing.T) {
	body := `{"id":"one","request":"a","mode":"daily",` + okPersona + `}`
	fsys := fstest.MapFS{"b/one.json": {Data: []byte(body)}, "b/two.json": {Data: []byte(body)}}
	if _, err := LoadBriefs(fsys, "b"); err == nil || !strings.Contains(err.Error(), "already used") {
		t.Fatalf("err = %v", err)
	}
}

func TestAnswerForFallsBackToTheDefaultThenToTheRecommendation(t *testing.T) {
	b := Brief{Persona: map[string]string{"pages": "pick-nth:2", "default": "own-words:fine by me"}}
	if a := b.AnswerFor("pages"); a.Kind != PickNth || a.N != 2 {
		t.Errorf("pages: %+v", a)
	}
	if a := b.AnswerFor("goal"); a.Kind != OwnWords || a.Text != "fine by me" {
		t.Errorf("goal: %+v", a)
	}
	if a := (Brief{}).AnswerFor("goal"); a.Kind != PickRecommended {
		t.Errorf("no default: %+v", a)
	}
}

func TestResolveTurnsEachAnswerKindIntoTheTextAPersonWouldSend(t *testing.T) {
	q := Question{Text: "Which look?", Recommended: "Cozy night", Options: []Option{
		{Label: "Bright", Value: "Bright day"}, {Label: "Cozy night"}, {Label: "Plain"},
	}}
	for in, want := range map[string]string{
		"pick-recommended":    "Cozy night",
		"pick-nth:1":          "Bright day",
		"pick-nth:2":          "Cozy night",
		"own-words:Snowy ink": "Snowy ink",
		"hand-back":           "you decide",
	} {
		a, err := ParseAnswer(in)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := a.Resolve(q); err != nil || got != want {
			t.Errorf("%s -> %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := (Answer{Kind: PickNth, N: 4}).Resolve(q); err == nil {
		t.Error("picking option 4 of 3 must fail, not guess")
	}
	if got, _ := (Answer{Kind: PickRecommended}).Resolve(Question{Options: []Option{{Label: "A"}, {Label: "B", Recommended: true}}}); got != "B" {
		t.Errorf("recommended flag on an option: %q", got)
	}
	if _, err := (Answer{Kind: PickRecommended}).Resolve(Question{Text: "?", Options: []Option{{Label: "A"}}}); err == nil {
		t.Error("nothing recommended must fail, not pick the first")
	}
}
