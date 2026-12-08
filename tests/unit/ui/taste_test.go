package ui_test

import (
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"github.com/huyle-gradion/turbo-12f/internal/access"
	"github.com/huyle-gradion/turbo-12f/internal/observer"
)

type tasteView struct {
	Traits []struct {
		ID         string
		Lean       string
		Confidence float64
		Said       string
		Why        []struct{ Note, Source string }
	}
	Portrait []string
	Games    []struct {
		ID     string
		Rounds []struct{ ID string }
	}
	Plays map[string]string
}

func lean(v tasteView, id string) string {
	for _, tr := range v.Traits {
		if tr.ID == id {
			return tr.Lean
		}
	}
	return ""
}

func TestWarmUpsTeachTheObserverAndTheOnlyWayToScoreAGameIsToPlayIt(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	op := a.operator()

	if rec := a.get("/api/observer/taste", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("signed out GET taste = %d", rec.Code)
	}
	start := decode[tasteView](t, a.get("/api/observer/taste", op))
	if len(start.Games) != 6 || len(start.Games[0].Rounds) == 0 || len(start.Portrait) != 0 {
		t.Fatalf("a new person gets the four games and no portrait yet: %+v", start)
	}

	if rec := a.post("/api/observer/taste/play", url.Values{"game": {"ship-it"}, "pick": {"typo:a"}}, op); rec.Code != http.StatusBadRequest {
		t.Fatalf("half a game = %d %s", rec.Code, rec.Body.String())
	}
	bold := url.Values{"game": {"ship-it"}, "pick": {"typo:a", "recommend:a", "package:a", "wow:b", "numbers:a", "launch:a", "early:a", "noopinion:a", "feedback:a", "scope:a", "supplier:a", "idea:a"}}
	rec := a.post("/api/observer/taste/play", bold, op)
	if rec.Code != http.StatusOK {
		t.Fatalf("play = %d %s", rec.Code, rec.Body.String())
	}
	played := decode[struct {
		Noticed []string
		Guesses []struct {
			Axis string
			High bool
			Text string
		}
	}](t, rec)
	if len(played.Noticed) == 0 {
		t.Fatalf("a bold week should be noticed: %+v", played)
	}
	if got := decode[tasteView](t, a.get("/api/observer/taste", op)); lean(got, "risk") != "high" || lean(got, "autonomy") != "high" || got.Plays["ship-it"] == "" || len(got.Portrait) == 0 {
		t.Fatalf("a bold week should read bold and delegating, and stay: %+v", got)
	}

	if rec := a.post("/api/observer/taste/self", url.Values{"axis": {"risk"}, "is": {"low"}}, op); rec.Code != http.StatusOK {
		t.Fatalf("self = %d %s", rec.Code, rec.Body.String())
	}
	corrected := decode[tasteView](t, a.get("/api/observer/taste", op))
	if lean(corrected, "risk") != "low" {
		t.Fatalf("\"this is me\" should beat a few rounds of play: %+v", corrected)
	}
	if rec := a.post("/api/observer/taste/self", url.Values{"axis": {"risk"}, "is": {"middle"}}, op); rec.Code != http.StatusOK {
		t.Fatalf("middle = %d", rec.Code)
	}
	if got := decode[tasteView](t, a.get("/api/observer/taste", op)); lean(got, "risk") != "middle" {
		t.Fatalf("\"in between\" should beat play and stay: %+v", got)
	}
	if rec := a.post("/api/observer/taste/self", url.Values{"axis": {"luck"}, "is": {"low"}}, op); rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown axis = %d", rec.Code)
	}

	if len(played.Guesses) == 0 {
		t.Fatalf("a bold week should come with guesses to answer: %+v", played)
	}
	g := played.Guesses[0]
	form := url.Values{"axis": {g.Axis}, "high": {strconv.FormatBool(g.High)}, "answer": {"yes"}}
	if rec := a.post("/api/observer/taste/guess", form, op); rec.Code != http.StatusOK {
		t.Fatalf("guess = %d %s", rec.Code, rec.Body.String())
	}
	answered := decode[tasteView](t, a.get("/api/observer/taste", op))
	found := false
	for _, tr := range answered.Traits {
		for _, w := range tr.Why {
			found = found || (tr.ID == g.Axis && w.Source == "guess")
		}
	}
	if !found {
		t.Fatalf("the answer to a guess should be evidence on %s: %+v", g.Axis, answered.Traits)
	}
	for _, bad := range []url.Values{{"axis": {"luck"}, "high": {"true"}, "answer": {"yes"}}, {"axis": {g.Axis}, "high": {"maybe"}, "answer": {"yes"}}, {"axis": {g.Axis}, "high": {"true"}, "answer": {"perhaps"}}} {
		if rec := a.post("/api/observer/taste/guess", bad, op); rec.Code != http.StatusBadRequest {
			t.Fatalf("%v = %d", bad, rec.Code)
		}
	}
}

func TestATapOnADecisionTeachesTheObserverAndOnlyThePersonItDecidedForMayTap(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	op := a.operator()
	other := a.member(op, "other@example.com", "bakery-blog", "developer")
	watcher := a.member(op, "watcher@example.com", "bakery-blog", "developer")
	const req = "r-20261208-000000-aaaa"
	if _, err := a.home.Create(req, map[string]any{"title": "Order page", "opened_by": "person:lan@example.com"}); err != nil {
		t.Fatal(err)
	}
	var ids []int64
	for range 2 {
		id, err := a.home.DB.AppendLog(t.Context(), observer.LogStream, observer.Entry{At: "2026-12-08T00:00:00Z", Request: req, Kind: observer.Command,
			Question: "Run npm install?", Options: []string{"allow", "deny"}, Chosen: observer.ActAllow, Reason: "routine", Result: observer.Done, By: "observer", For: "lan@example.com", EnabledBy: "watcher@example.com"})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	tap := func(id int64, verdict, session string) int {
		return a.post("/api/observer/verdict", url.Values{"id": {itoa(id)}, "verdict": {verdict}}, session).Code
	}
	if code := tap(ids[0], "wrong", other); code != http.StatusForbidden {
		t.Fatalf("someone else judging = %d", code)
	}
	if code := tap(ids[0], "wrong", watcher); code != http.StatusForbidden {
		t.Fatalf("the person who switched the Observer on judging someone else's decision = %d", code)
	}
	if code := tap(9999, "wrong", op); code != http.StatusNotFound {
		t.Fatalf("unknown decision = %d", code)
	}
	if code := tap(ids[0], "maybe", op); code != http.StatusBadRequest {
		t.Fatalf("bad verdict = %d", code)
	}
	if tap(ids[0], "wrong", op) != http.StatusOK || tap(ids[1], "wrong", op) != http.StatusOK {
		t.Fatal("the person it decided for could not tap")
	}
	if got := decode[tasteView](t, a.get("/api/observer/taste", op)); lean(got, "risk") != "low" {
		t.Fatalf("two \"not me\" taps on allowed commands should read careful: %+v", got)
	}
	page := decode[struct {
		Log []struct {
			ID                int64
			Verdict, Question string
			LeanedOn          []string
		}
	}](t, a.get("/api/observer", op))
	seen := 0
	for _, e := range page.Log {
		if e.Verdict == "wrong" && e.Question == "Run npm install?" {
			seen++
		}
	}
	if seen != 2 {
		t.Fatalf("the journal should show the question and the verdict: %+v", page.Log)
	}
}

func TestAnotherViewerSeesWhatTheObserverDidButNotWhatItKnewAboutThePerson(t *testing.T) {
	t.Parallel()
	a := newApp(t)
	op := a.operator()
	watcher := a.member(op, "watcher@example.com", "bakery-blog", "developer")
	if _, err := a.acc.SetProjectVisibility("bakery-blog", access.ProjectVisibility{Draft: []string{access.TeamDeveloper}}); err != nil {
		t.Fatal(err)
	}
	id, err := a.home.DB.AppendLog(t.Context(), observer.LogStream, observer.Entry{At: "2026-12-08T00:00:00Z", Request: bakeryReq, Kind: observer.Command,
		Question: "Run npm install?", Options: []string{"allow", "deny"}, Chosen: observer.ActAllow, Reason: "Lan is bold", LeanedOn: []string{"risk"}, Result: observer.Done, By: "observer", For: "lan@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if rec := a.post("/api/observer/verdict", url.Values{"id": {itoa(id)}, "verdict": {"right"}}, op); rec.Code != http.StatusOK {
		t.Fatalf("tap = %d %s", rec.Code, rec.Body.String())
	}
	type logEntry struct {
		Question, Reason, Verdict string
		LeanedOn                  []string `json:"leaned_on"`
	}
	logOf := func(session string) []logEntry {
		return decode[struct{ Log []logEntry }](t, a.get("/api/observer", session)).Log
	}
	if log := logOf(watcher); len(log) != 1 || log[0].Question != "Run npm install?" || log[0].Reason != "" || len(log[0].LeanedOn) != 0 || log[0].Verdict != "" {
		t.Fatalf("another viewer should see the decision and nothing about the person: %+v", log)
	}
	if log := logOf(op); len(log) != 1 || log[0].Reason != "Lan is bold" || len(log[0].LeanedOn) != 1 || log[0].Verdict != "right" {
		t.Fatalf("the person it was for should see why and their tap: %+v", log)
	}
	type projectLog struct {
		Observer struct {
			Recent []logEntry
		}
	}
	if p := decode[projectLog](t, a.get("/api/p/bakery-blog", watcher)); len(p.Observer.Recent) != 1 || p.Observer.Recent[0].Question != "Run npm install?" || p.Observer.Recent[0].Reason != "" || len(p.Observer.Recent[0].LeanedOn) != 0 {
		t.Fatalf("a project member should see the decision and nothing about the person: %+v", p.Observer.Recent)
	}
	if p := decode[projectLog](t, a.get("/api/p/bakery-blog", op)); len(p.Observer.Recent) != 1 || p.Observer.Recent[0].Reason != "Lan is bold" || len(p.Observer.Recent[0].LeanedOn) != 1 {
		t.Fatalf("the person it was for should see why on the project page: %+v", p.Observer.Recent)
	}
}
