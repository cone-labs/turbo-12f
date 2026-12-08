package access

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/db/dbtest"
)

func picks(game string, letter string) map[string]string {
	g, _ := gameByID(game)
	m := map[string]string{}
	for _, r := range g.Rounds {
		m[r.ID] = letter
	}
	return m
}

// shipItPicks is a player who is bold (or careful) all the way through the week's dilemmas.
func shipItPicks(bold bool) map[string]string {
	pick := func(a bool) string {
		if a == bold {
			return "a"
		}
		return "b"
	}
	return map[string]string{
		"typo": pick(true), "recommend": pick(true), "package": pick(true), "wow": pick(false),
		"numbers": pick(true), "launch": pick(true), "early": pick(true), "noopinion": pick(true),
		"feedback": pick(true), "scope": pick(true), "supplier": pick(true), "idea": pick(true),
	}
}

func playAll(t *testing.T, p *UserProfile, game string, in PlayInput) PlayResult {
	t.Helper()
	res, err := Play(game, in)
	if err != nil {
		t.Fatalf("play %s: %v", game, err)
	}
	if err := p.AddSignals("2026-12-08T00:00:00Z", res.Signals...); err != nil {
		t.Fatal(err)
	}
	return res
}

func reading(p UserProfile, axis string) Reading {
	for _, r := range p.Readings() {
		if r.Axis.ID == axis {
			return r
		}
	}
	return Reading{}
}

func TestOppositePlayersEndUpOnOppositeSidesOfTheSameAxes(t *testing.T) {
	var cara, ben UserProfile
	playAll(t, &cara, GameShipIt, PlayInput{Picks: shipItPicks(false)})
	playAll(t, &ben, GameShipIt, PlayInput{Picks: shipItPicks(true)})
	for _, axis := range []string{"risk", "pace"} {
		c, b := reading(cara, axis), reading(ben, axis)
		if c.Lean != LeanLow || b.Lean != LeanHigh {
			t.Fatalf("%s: careful player leans %s (%.2f), bold player leans %s (%.2f)", axis, c.Lean, c.Score, b.Lean, b.Score)
		}
	}
	if reading(cara, "autonomy").Lean != LeanLow || reading(ben, "autonomy").Lean != LeanHigh {
		t.Fatal("delegation did not separate a person who wants to be asked from one who wants it handled")
	}
}

func TestBalloonsReadRiskFromWhatThePersonDoes(t *testing.T) {
	timid, _ := Play(GameBalloons, PlayInput{Pumps: []int{3, 4, 3, 5, 4}, Popped: make([]bool, 5)})
	bold, _ := Play(GameBalloons, PlayInput{Pumps: []int{14, 12, 15, 11, 13}, Popped: []bool{false, false, true, false, false}})
	if timid.Signals[0].Value >= -0.35 || bold.Signals[0].Value <= 0.35 {
		t.Fatalf("timid %.2f, bold %.2f", timid.Signals[0].Value, bold.Signals[0].Value)
	}
	if !strings.Contains(timid.Noticed[0], "play it safe") || !strings.Contains(bold.Noticed[0], "routine things through") {
		t.Fatalf("what it noticed: %q / %q", timid.Noticed, bold.Noticed)
	}
	allPopped, err := Play(GameBalloons, PlayInput{Pumps: []int{20, 20, 20}, Popped: []bool{true, true, true}})
	if err != nil || allPopped.Signals[0].Value != 1 {
		t.Fatalf("a player whose balloons all popped is the boldest one: %+v %v", allPopped.Signals, err)
	}
	for _, bad := range []PlayInput{{Pumps: []int{1, 2}, Popped: []bool{false, false}}, {Pumps: []int{1, 2, 3}, Popped: []bool{false}}, {Pumps: []int{1, 2, 999}, Popped: []bool{false, false, false}}} {
		if _, err := Play(GameBalloons, bad); !errors.Is(err, ErrBadInput) {
			t.Fatalf("%+v was accepted: %v", bad, err)
		}
	}
}

func TestAGameNeedsEveryRoundPickedAndKnowsOnlyItsOwnRounds(t *testing.T) {
	in := picks(GameThisOrThat, "a")
	delete(in, "calm")
	if _, err := Play(GameThisOrThat, PlayInput{Picks: in}); !errors.Is(err, ErrBadInput) {
		t.Fatalf("an unfinished game was accepted: %v", err)
	}
	if _, err := Play("poker", PlayInput{}); !errors.Is(err, ErrBadInput) {
		t.Fatalf("an unknown game was accepted: %v", err)
	}
	res, err := Play(GameThisOrThat, PlayInput{Picks: picks(GameThisOrThat, "b")})
	if err != nil || len(res.Favourites) == 0 || !strings.Contains(strings.Join(res.Noticed, " "), "remember what you like") {
		t.Fatalf("favourites were not noticed: %+v %v", res, err)
	}
}

func TestOneLineInYourOwnWordsMovesVoiceAndWords(t *testing.T) {
	casual, _ := Play(GameSayIt, PlayInput{Picks: picks(GameSayIt, "a"), Sample: "yep lol on it!"})
	formal, _ := Play(GameSayIt, PlayInput{Picks: picks(GameSayIt, "b"), Sample: "Thank you for flagging this. Could you share which page felt slow, and on which device, so that we can look into it properly?"})
	var cp, fp UserProfile
	cp.AddSignals("t", casual.Signals...)
	fp.AddSignals("t", formal.Signals...)
	if reading(cp, "voice").Lean != LeanLow || reading(cp, "brevity").Lean != LeanLow {
		t.Fatalf("casual: %+v", cp.Readings())
	}
	if reading(fp, "voice").Lean != LeanHigh || reading(fp, "brevity").Lean != LeanHigh {
		t.Fatalf("formal: %+v", fp.Readings())
	}
	if casual.Voice != "yep lol on it!" {
		t.Fatalf("the line was not kept: %q", casual.Voice)
	}
}

func TestPlayingAgainReplacesInsteadOfPilingUpAndSelfOutweighsPlay(t *testing.T) {
	var p UserProfile
	playAll(t, &p, GameShipIt, PlayInput{Picks: shipItPicks(true)})
	n := len(p.Signals)
	playAll(t, &p, GameShipIt, PlayInput{Picks: shipItPicks(true)})
	if len(p.Signals) != n {
		t.Fatalf("playing twice left %d signals, was %d", len(p.Signals), n)
	}
	if reading(p, "risk").Lean != LeanHigh {
		t.Fatal("setup: expected a bold reading")
	}
	if err := p.SetSelf("t", "risk", -1); err != nil {
		t.Fatal(err)
	}
	if got := reading(p, "risk"); got.Lean != LeanLow {
		t.Fatalf("saying \"not me\" did not win over the games: %+v", got)
	}
	if err := p.SetSelf("t", "risk", 0); err != nil || reading(p, "risk").Lean != LeanHigh {
		t.Fatalf("clearing what was said left %+v (%v)", reading(p, "risk"), err)
	}
	if err := p.SetSelf("t", "luck", 1); !errors.Is(err, ErrBadInput) {
		t.Fatalf("an unknown axis was accepted: %v", err)
	}
}

func TestThinEvidenceIsNotTrustedAndTheObserverIsOnlyToldWhatItCanTrust(t *testing.T) {
	var p UserProfile
	p.AddSignals("t", Signal{Key: "k", Axis: "risk", Value: 1, Weight: 0.5, Source: SourceHabit})
	if r := reading(p, "risk"); r.Confidence >= 0.2 {
		t.Fatalf("half a signal gave confidence %.2f", r.Confidence)
	}
	if _, told := p.PromptSummary()["traits"]; told {
		t.Fatal("the Observer was told about a trait with almost no evidence")
	}
	p.AddSignals("t", Signal{Key: "k2", Axis: "risk", Value: 1, Weight: 6, Source: SourceGame})
	traits, _ := p.PromptSummary()["traits"].([]map[string]any)
	if len(traits) != 1 || traits[0]["trait"] != "risk" || traits[0]["leans"] != "bold" {
		t.Fatalf("traits = %v", traits)
	}
	if !p.HasContent() {
		t.Fatal("a profile with only signals counts as having content")
	}
	if len(p.Portrait()) == 0 || !strings.Contains(p.Portrait()[0], "fix forward") {
		t.Fatalf("portrait = %v", p.Portrait())
	}
}

func TestSignalsAreCappedAndWhatThePersonSaidOutlivesTheRest(t *testing.T) {
	var p UserProfile
	p.SetSelf("t", "look", 1)
	for i := 0; i < MaxSignals+50; i++ {
		p.AddSignals("t", Signal{Key: "h" + string(rune('A'+i%26)) + strings.Repeat("x", i), Axis: "pace", Value: 0.1, Weight: 0.1, Source: SourceHabit})
	}
	if len(p.Signals) != MaxSignals {
		t.Fatalf("%d signals kept", len(p.Signals))
	}
	if reading(p, "look").Lean != LeanHigh {
		t.Fatal("what the person said about themselves was dropped to make room")
	}
}

func TestPlaysAreKeptOnTheProfileAndSurviveSavingTheForm(t *testing.T) {
	s := Open(dbtest.New(t))
	const me = "ada@example.com"
	res, err := Play(GameShipIt, PlayInput{Picks: picks(GameShipIt, "a")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.RecordPlay(me, GameShipIt, res); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveProfile(me, UserProfile{DisplayName: "Ada", RiskTolerance: "careful"}, false); err != nil {
		t.Fatal(err)
	}
	got, ok, err := s.ReadProfile(me)
	if err != nil || !ok {
		t.Fatalf("read: %v %v", ok, err)
	}
	if len(got.Signals) == 0 || got.Plays[GameShipIt] == "" || got.DisplayName != "Ada" {
		t.Fatalf("saving the form lost what was learned: %+v", got)
	}
}

func TestTwoPlaysSavedAtOnceAreBothKept(t *testing.T) {
	s := Open(dbtest.New(t))
	for i := range 20 {
		me := "ada" + strings.Repeat("x", i) + "@example.com"
		var wg sync.WaitGroup
		for _, game := range []string{"first", "second"} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if _, err := s.RecordPlay(me, game, PlayResult{}); err != nil {
					t.Error(err)
				}
			}()
		}
		wg.Wait()
		got, _, err := s.ReadProfile(me)
		if err != nil || got.Plays["first"] == "" || got.Plays["second"] == "" {
			t.Fatalf("round %d: a play was overwritten by the other: %+v %v", i, got.Plays, err)
		}
	}
}

func TestTappingNotMeOnAnAllowedCommandPullsRiskTowardsCareful(t *testing.T) {
	var p UserProfile
	p.AddSignals("t", VerdictSignals("allow", false, 7)...)
	p.AddSignals("t", VerdictSignals("allow", false, 8)...)
	if r := reading(p, "risk"); r.Lean != LeanLow {
		t.Fatalf("two \"not me\" taps on allowed commands left risk at %+v", r)
	}
	var q UserProfile
	q.AddSignals("t", VerdictSignals("send-back", true, 9)...)
	q.AddSignals("t", VerdictSignals("send-back", true, 10)...)
	if reading(q, "detail").Score <= 0 || reading(q, "pace").Score >= 0 {
		t.Fatalf("agreeing with send-backs should read as detail-minded and slower: %+v", q.Readings())
	}
	if len(VerdictSignals("hope", true, 1)) != 0 {
		t.Fatal("an action the table does not know taught the Observer something")
	}
}

func TestHabitsNeedEnoughToCountAndReadingThemTwiceChangesNothing(t *testing.T) {
	if got := (Habits{Recommended: 3, Followed: 3, Allowed: 2, Messages: []string{"a", "b"}}).Signals(); len(got) != 0 {
		t.Fatalf("too little to go on, yet %+v", got)
	}
	h := Habits{Recommended: 9, Followed: 9, Allowed: 1, Denied: 7,
		Messages: []string{"yep do it", "nope, redo it", "hey looks good", "ok go", "cool ship it!", "hmm no"}}
	sigs := h.Signals()
	var p UserProfile
	p.AddSignals("t", sigs...)
	if !p.Has(sigs) || p.Has(append(sigs, Signal{Key: "other", Axis: "risk", Value: 1, Weight: 1})) {
		t.Fatal("Has should tell what is already recorded")
	}
	for axis, lean := range map[string]string{"autonomy": LeanHigh, "risk": LeanLow, "brevity": LeanLow, "voice": LeanLow} {
		if got := reading(p, axis); got.Lean != lean {
			t.Fatalf("%s: %+v, want %s", axis, got, lean)
		}
	}
}

func TestSayingInBetweenOutweighsPlayAndHabitsAndForgettingIsNotNeeded(t *testing.T) {
	var p UserProfile
	playAll(t, &p, GameShipIt, PlayInput{Picks: shipItPicks(true)})
	if err := p.SayMiddle("t", "risk"); err != nil {
		t.Fatal(err)
	}
	p.AddSignals("t", Habits{Allowed: 12}.Signals()...)
	if got := reading(p, "risk"); got.Lean != LeanMiddle || got.Confidence < 0.5 {
		t.Fatalf("a person who says they are in between, then re-read habits: %+v", got)
	}
}

func TestEveryRoundOffersThreeOrFourChoicesAndEveryChoiceTeachesSomethingOrIsAFavourite(t *testing.T) {
	for _, g := range Games() {
		for _, r := range g.Rounds {
			if g.Kind != "pick" && (len(r.Options) < 3 || len(r.Options) > 4) {
				t.Errorf("%s/%s has %d options", g.ID, r.ID, len(r.Options))
			}
			ids := map[string]bool{}
			for _, o := range r.Options {
				if ids[o.ID] {
					t.Errorf("%s/%s repeats %q", g.ID, r.ID, o.ID)
				}
				ids[o.ID] = true
				if len(o.effects) == 0 && o.tag == "" {
					t.Errorf("%s/%s/%s teaches nothing", g.ID, r.ID, o.ID)
				}
				for _, e := range o.effects {
					if _, ok := AxisByID(e.axis); !ok {
						t.Errorf("%s/%s/%s names the unknown axis %q", g.ID, r.ID, o.ID, e.axis)
					}
				}
			}
		}
	}
}

func TestEveryAxisIsReachableFromSomeGame(t *testing.T) {
	reached := map[string]bool{"risk": true}
	for _, g := range Games() {
		for _, r := range g.Rounds {
			for _, o := range r.Options {
				for _, e := range o.effects {
					reached[e.axis] = true
				}
			}
		}
	}
	for _, a := range Axes {
		if !reached[a.ID] {
			t.Errorf("no warm-up ever moves %s", a.ID)
		}
	}
}

func TestPickingValuesNeedsExactlyThreeAndReadsWhatTheyImply(t *testing.T) {
	for _, bad := range []string{"speed", "speed,speed,quality", "speed,quality,nothing", "speed,quality,safety,delight", ""} {
		if _, err := Play(GameMatters, PlayInput{Picks: map[string]string{"values": bad}}); !errors.Is(err, ErrBadInput) {
			t.Errorf("%q was accepted: %v", bad, err)
		}
	}
	var p UserProfile
	res, err := Play(GameMatters, PlayInput{Picks: map[string]string{"values": "safety,order,control"}})
	if err != nil {
		t.Fatal(err)
	}
	p.AddSignals("t", res.Signals...)
	if reading(p, "risk").Score >= 0 || reading(p, "structure").Score <= 0 || reading(p, "autonomy").Score >= 0 {
		t.Fatalf("someone protecting safety, order and control should read careful, planned and wanting to be asked: %+v", p.Readings())
	}
}

func TestPlayingAGameAgainReplacesWhatItTaughtEvenWhenTheChoicesDiffer(t *testing.T) {
	var p UserProfile
	first, _ := Play(GameShipIt, PlayInput{Picks: shipItPicks(true)})
	p.AddSignals("t", first.Signals...)
	p.ClearGame(GameShipIt)
	second, _ := Play(GameShipIt, PlayInput{Picks: shipItPicks(false)})
	p.AddSignals("t", second.Signals...)
	if reading(p, "risk").Lean != LeanLow {
		t.Fatalf("a second, careful play left the first one's boldness in: %+v", reading(p, "risk"))
	}
	if src := p.Sources("risk"); len(src) != 1 || src[0].Source != SourceGame || src[0].Value >= 0 {
		t.Fatalf("sources = %+v", src)
	}
}

func TestPlayAloneNeverMakesAReadingTrustedAndDisagreementLowersTrust(t *testing.T) {
	var p UserProfile
	playAll(t, &p, GameShipIt, PlayInput{Picks: shipItPicks(true)})
	playAll(t, &p, GameMatters, PlayInput{Picks: map[string]string{"values": "speed,safety,quality"}})
	for _, r := range p.Readings() {
		if r.Confidence >= 0.5 {
			t.Errorf("%s is trusted (%.2f) on play alone", r.Axis.ID, r.Confidence)
		}
	}
	if p.Known() != 0 {
		t.Fatalf("known = %.2f after play alone", p.Known())
	}
	var mixed, agreeing UserProfile
	mixed.AddSignals("t", Signal{Key: "a", Axis: "risk", Value: 0.8, Weight: 1.5, Source: SourceHabit}, Signal{Key: "b", Axis: "risk", Value: -0.8, Weight: 1.5, Source: SourceVerdict})
	agreeing.AddSignals("t", Signal{Key: "a", Axis: "risk", Value: 0.8, Weight: 1.5, Source: SourceHabit}, Signal{Key: "b", Axis: "risk", Value: 0.8, Weight: 1.5, Source: SourceVerdict})
	if reading(mixed, "risk").Confidence >= reading(agreeing, "risk").Confidence/2 {
		t.Fatalf("evidence that points both ways should earn much less trust: %.2f vs %.2f", reading(mixed, "risk").Confidence, reading(agreeing, "risk").Confidence)
	}
	agreeing.AddSignals("t", Signal{Key: "self:risk", Axis: "risk", Value: 1, Weight: 10, Source: SourceSelf})
	if reading(agreeing, "risk").Confidence < 0.5 || agreeing.SaidOf("risk") != LeanHigh {
		t.Fatalf("what the person says settles it: %+v said %q", reading(agreeing, "risk"), agreeing.SaidOf("risk"))
	}
}

func TestOneTapNeverMakesTheObserverSayItNoticedAndAtMostThreeGuessesNameThePicks(t *testing.T) {
	one, err := Play(GameThisOrThat, PlayInput{Picks: map[string]string{"calm": "a", "palette": "a", "type": "a", "dash": "a", "hello": "a", "oops": "a", "nav": "a", "hero": "a", "light": "a"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(one.Noticed) > maxNoticed+2 {
		t.Fatalf("too many lines after one game: %q", one.Noticed)
	}
	guesses := 0
	for _, l := range one.Noticed {
		if strings.Contains(l, "I would guess") {
			guesses++
			if !strings.Contains(l, "You chose \u201c") {
				t.Errorf("a guess should name the picks: %q", l)
			}
		}
	}
	if guesses > maxNoticed {
		t.Fatalf("%d guesses", guesses)
	}
	pick, _ := Play(GameMatters, PlayInput{Picks: map[string]string{"values": "control,learning,candour"}})
	for _, l := range pick.Noticed {
		if strings.Contains(l, "I would guess") {
			t.Fatalf("three cards on three different traits should not read as a verdict: %q", l)
		}
	}
}

func TestWritingStyleReadsWholeWordsAndEveryScriptNotJustLatin(t *testing.T) {
	if got := casualness("They said the book looks good."); got < 0 {
		t.Fatalf("\"they\", \"book\" and \"look\" are not casual words: %.2f", got)
	}
	if got := casualness("hey, yep, cool!"); got >= 0 {
		t.Fatalf("a casual line read %.2f", got)
	}
	if got := casualness("\u8bf7\u95ee\u8fd9\u4e2a\u9875\u9762\u4e3a\u4ec0\u4e48\u4f1a\u6162\u3002"); got < 0 {
		t.Fatalf("Chinese text is not an emoji: %.2f", got)
	}
	if got := casualness("on it \U0001F44D"); got >= 0 {
		t.Fatalf("an emoji is casual: %.2f", got)
	}
}

func TestPlayingARoundAgainReplacesItsFavouriteAndAnOlderBareTagStillReads(t *testing.T) {
	var p UserProfile
	p.AddFavourites(Favourite{Key: "game:pick:hero", Tag: "words-led pages"})
	p.AddFavourites(Favourite{Key: "game:pick:hero", Tag: "video pages"})
	if tags := p.FavouriteTags(); len(tags) != 1 || tags[0] != "video pages" {
		t.Fatalf("tags = %v", tags)
	}
	p.ClearGame("pick")
	if len(p.Favourites) != 0 {
		t.Fatalf("clearing the game kept %v", p.Favourites)
	}
	var old UserProfile
	if err := json.Unmarshal([]byte(`{"favourites":["airy layouts",{"key":"game:x:y","tag":"dark mode"}]}`), &old); err != nil {
		t.Fatal(err)
	}
	if tags := old.FavouriteTags(); len(tags) != 2 || tags[0] != "airy layouts" || tags[1] != "dark mode" {
		t.Fatalf("old tags = %v", tags)
	}
}

func TestSayingInBetweenIsReportedAsMiddleNotAsAnEnd(t *testing.T) {
	var p UserProfile
	p.SayMiddle("t", "risk")
	p.SetSelf("t", "pace", 1)
	if p.SaidOf("risk") != LeanMiddle || p.SaidOf("pace") != LeanHigh || p.SaidOf("basis") != "" {
		t.Fatalf("said = %q %q %q", p.SaidOf("risk"), p.SaidOf("pace"), p.SaidOf("basis"))
	}
}

func TestFeelItTeachesMotionAndTempoAndLoadingNowLivesThere(t *testing.T) {
	g, ok := gameByID(GameFeelIt)
	if !ok || len(g.Rounds) != 5 {
		t.Fatalf("feel it = %+v", g)
	}
	for _, r := range g.Rounds {
		if r.ID == "loading" && r.Options[0].Style["layout"] != "loading" {
			t.Fatal("the loading round should show a real loading preview")
		}
	}
	if screen, _ := gameByID(GameThisOrThat); slices.ContainsFunc(screen.Rounds, func(r Round) bool { return r.ID == "loading" }) {
		t.Fatal("loading is judged in Feel it, where it moves, not in Pick your screen")
	}
	still, _ := Play(GameFeelIt, PlayInput{Picks: map[string]string{"menu": "d", "row": "d", "press": "d", "done": "d", "loading": "d"}})
	lively, _ := Play(GameFeelIt, PlayInput{Picks: map[string]string{"menu": "a", "row": "b", "press": "c", "done": "c", "loading": "c"}})
	var s, l UserProfile
	s.AddSignals("t", still.Signals...)
	l.AddSignals("t", lively.Signals...)
	if reading(s, "motion").Lean != LeanLow || reading(l, "motion").Lean != LeanHigh {
		t.Fatalf("still %+v, lively %+v", reading(s, "motion"), reading(l, "motion"))
	}
	if reading(s, "tempo").Lean != LeanHigh || reading(l, "tempo").Score >= reading(s, "tempo").Score {
		t.Fatalf("tempo: still %+v lively %+v", reading(s, "tempo"), reading(l, "tempo"))
	}
}

func TestAnsweringAGuessBacksOrFlipsItAtWeightBetweenPlayAndSaying(t *testing.T) {
	var p UserProfile
	if err := p.AnswerGuess("t", "pace", true, true); err != nil {
		t.Fatal(err)
	}
	if r := reading(p, "pace"); r.Score <= 0 || p.SaidOf("pace") != "" {
		t.Fatalf("that's me to a high guess: %+v, said %q", r, p.SaidOf("pace"))
	}
	// Answering again replaces the answer instead of adding one.
	if err := p.AnswerGuess("t", "pace", true, false); err != nil {
		t.Fatal(err)
	}
	if r := reading(p, "pace"); r.Score >= 0 || len(p.Signals) != 1 {
		t.Fatalf("not really to a high guess should point low and replace: %+v (%d signals)", r, len(p.Signals))
	}
	if src := p.Sources("pace"); len(src) != 1 || src[0].Source != SourceGuess {
		t.Fatalf("sources = %+v", src)
	}
	// Play still counts: one guess does not outweigh a whole game, and "I am more" outweighs the guess.
	var q UserProfile
	playAll(t, &q, GameShipIt, PlayInput{Picks: shipItPicks(true)})
	q.AnswerGuess("t", "risk", false, true)
	if reading(q, "risk").Lean == LeanLow {
		t.Fatalf("one answered guess should not erase a whole bold game: %+v", reading(q, "risk"))
	}
	q.SetSelf("t", "risk", 1)
	if reading(q, "risk").Lean != LeanHigh {
		t.Fatal("saying so outweighs a guess")
	}
	if err := p.AnswerGuess("t", "luck", true, true); !errors.Is(err, ErrBadInput) {
		t.Fatalf("an unknown axis was accepted: %v", err)
	}
}

func TestAWarmUpReturnsItsGuessesSoTheyCanBeAnswered(t *testing.T) {
	res, err := Play(GameShipIt, PlayInput{Picks: shipItPicks(true)})
	if err != nil || len(res.Guesses) == 0 || len(res.Guesses) > maxNoticed {
		t.Fatalf("guesses = %+v %v", res.Guesses, err)
	}
	for _, g := range res.Guesses {
		if _, ok := AxisByID(g.Axis); !ok || !slices.Contains(res.Noticed, g.Text) {
			t.Errorf("a guess must name a trait and be one of the lines shown: %+v", g)
		}
	}
}
