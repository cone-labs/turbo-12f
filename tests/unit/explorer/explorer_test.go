package explorer_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/omprpc"
	"github.com/cone-labs/turbo-12f/internal/readonlysession"
	"github.com/cone-labs/turbo-12f/internal/record"
	"github.com/cone-labs/turbo-12f/internal/record/recordtest"
	"github.com/cone-labs/turbo-12f/internal/roles/explorer"
	"github.com/cone-labs/turbo-12f/internal/roles/release"
	"github.com/cone-labs/turbo-12f/internal/runner"
	"github.com/cone-labs/turbo-12f/internal/spec"
)

const req = "r-20261122-220000-e0e0"

func setup(t *testing.T) (record.Home, string) {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"commit", "-q", "--allow-empty", "-m", "app"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	home := recordtest.New(t)
	if _, err := home.Create(req, map[string]any{"title": "t"}); err != nil {
		t.Fatal(err)
	}
	return home, dir
}

var shotDirRe = regexp.MustCompile(`mkdir -p '([^']+)/0'`)

func TestOnlyAProblemTheExplorerProvesOnAFreshAppBlocksAndItsScreenShotIsKept(t *testing.T) {
	home, dir := setup(t)
	var cage []string
	var prompt, refusal string
	session := func(s omprpc.Spec) omprpc.Outcome {
		prompt = s.Prompt
		noShot := map[string]any{"title": "comment lost", "scenario": "BLOG-SC-003", "steps": []any{"Open a post", "Send a comment"},
			"recipe": `curl -s "$APP/posts/1"`, "expect": "No comments", "shot": "lost.png", "severity": "blocking"}
		if ok, msg, _ := s.OnCall(explorer.Tool, map[string]any{"findings": []any{noShot}, "explored": []any{}}); ok {
			t.Fatal("a recipe that saves no screen shot was accepted")
		} else {
			refusal = msg
		}
		proved := map[string]any{"title": "a comment with an emoji is lost", "scenario": "BLOG-SC-003",
			"steps": []any{"Open a post", "Write a comment with 🍰", "Send it"}, "recipe": `node shot.mjs "$APP" "$SHOTS/lost.png"; echo No comments yet`,
			"expect": "No comments yet", "shot": "lost.png", "severity": "blocking"}
		claimed := map[string]any{"title": "the back button resends the form", "scenario": "none", "steps": []any{"Send a comment", "Press back"},
			"recipe": `node back.mjs "$APP" "$SHOTS/twice.png"`, "expect": "Two comments", "shot": "twice.png", "severity": "should-fix"}
		s.OnCall(explorer.Tool, map[string]any{"findings": []any{proved, claimed}, "explored": []any{"Reading a post on a phone"}})
		return omprpc.Outcome{Status: omprpc.StatusAccepted, Turns: 3}
	}
	var replayed string
	fresh := func(s runner.Spec) (runner.Observation, error) {
		replayed = s.Argv[2]
		m := shotDirRe.FindStringSubmatch(replayed)
		if m == nil {
			t.Fatalf("no screen shot folder in the replay:\n%s", replayed)
		}
		if err := os.MkdirAll(m[1]+"/0", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(m[1]+"/0/lost.png", []byte("\x89PNG lost"), 0o644); err != nil {
			t.Fatal(err)
		}
		return runner.Observation{Stdout: "=== t12-recipe-0\nNo comments yet\n=== t12-recipe-end-0\n=== t12-recipe-1\nOne comment\n=== t12-recipe-end-1\n"}, nil
	}
	res, err := explorer.Run(explorer.Input{Home: home, Request: req, Lane: "release", Worktree: dir,
		Serve: []string{"npm", "run", "e2e:serve"}, ServeURL: "http://127.0.0.1:8787", Image: "t12-web-blog:2",
		Scenarios: []spec.Scenario{{ID: "BLOG-SC-003", Name: "A reader leaves a comment", When: []string{"a reader sends a comment"}}},
		Agent:     &readonlysession.Options{Session: session, BunBin: "/usr/bin/bun"}, Exec: fresh,
		CageExec: func(script string) (string, error) { cage = append(cage, script); return "", nil }})
	if err != nil {
		t.Fatal(err)
	}
	if res.Verdict != record.Fail || len(res.Findings) != 2 {
		t.Fatalf("verdict %s, findings %+v", res.Verdict, res.Findings)
	}
	proved, claimed := res.Findings[0], res.Findings[1]
	shot := regexp.MustCompile(`Screen shot: (evidence/\S+)\.`).FindStringSubmatch(proved.Message)
	if proved.Severity != record.Blocking || !strings.Contains(proved.Message, "Open a post → Write a comment with 🍰 → Send it") || shot == nil {
		t.Fatalf("the proved finding: %+v", proved)
	}
	if data, err := home.ReadFile(record.RequestScope(req), shot[1]); err != nil || string(data) != "\x89PNG lost" {
		t.Fatalf("its screen shot: %q, %v", data, err)
	}
	if claimed.Severity != record.Note {
		t.Fatalf("a recipe that did not show its problem again counted: %+v", claimed)
	}
	if ids := release.ScenarioIDs(res.Findings); len(ids) != 1 || ids[0] != "BLOG-SC-003" {
		t.Fatalf("the scenario the release check fails: %v", ids)
	}
	if !strings.Contains(refusal, `"$SHOTS"`) || !strings.Contains(prompt, "A reader leaves a comment") {
		t.Errorf("refusal %q; prompt:\n%s", refusal, prompt)
	}
	if len(cage) != 2 || !strings.Contains(cage[0], "/healthz") || !strings.Contains(cage[1], "pkill") ||
		!strings.Contains(replayed, "export APP=http://127.0.0.1:8787") {
		t.Errorf("cage scripts %v; replay:\n%s", cage, replayed)
	}
}

func TestAnExplorerSessionWithoutAnAnswerBlocks(t *testing.T) {
	home, dir := setup(t)
	session := func(omprpc.Spec) omprpc.Outcome { return omprpc.Outcome{Status: "timeout", Turns: 9} }
	res, err := explorer.Run(explorer.Input{Home: home, Request: req, Lane: "release", Worktree: dir,
		Serve: []string{"npm", "run", "e2e:serve"}, ServeURL: "http://127.0.0.1:8787", Image: "t12-web-blog:2",
		Agent:    &readonlysession.Options{Session: session, BunBin: "/usr/bin/bun"},
		CageExec: func(string) (string, error) { return "", nil }})
	if err != nil {
		t.Fatal(err)
	}
	if res.Verdict != record.Blocked || len(res.Findings) != 1 || res.Findings[0].Severity != record.Blocking {
		t.Fatalf("verdict %s, findings %+v", res.Verdict, res.Findings)
	}
}

func TestTheExplorerGetsABudgetForAWholeVisualReviewUnlessTheCallerSetsOne(t *testing.T) {
	for _, tc := range []struct {
		name string
		set  float64
		want float64
	}{{"unset", 0, explorer.MaxCostUSD}, {"set by the caller", 0.6, 0.6}} {
		home, dir := setup(t)
		var got float64
		session := func(s omprpc.Spec) omprpc.Outcome {
			if s.MaxCost != nil {
				got = *s.MaxCost
			}
			return omprpc.Outcome{Status: "timeout", Turns: 1}
		}
		if _, err := explorer.Run(explorer.Input{Home: home, Request: req, Lane: "release", Worktree: dir,
			Serve: []string{"npm", "run", "e2e:serve"}, ServeURL: "http://127.0.0.1:8787",
			Agent:    &readonlysession.Options{Session: session, BunBin: "/usr/bin/bun", MaxCostUSD: tc.set},
			CageExec: func(string) (string, error) { return "", nil }}); err != nil {
			t.Fatal(err)
		}
		if got != tc.want {
			t.Errorf("%s: the session's cost cap is $%.2f, want $%.2f", tc.name, got, tc.want)
		}
	}
	if explorer.MaxCostUSD <= readonlysession.DefaultMaxCostUSD {
		t.Errorf("the explorer's budget $%.2f is no more than a short session's $%.2f; a visual review stopped at that cap on production", explorer.MaxCostUSD, readonlysession.DefaultMaxCostUSD)
	}
}

const christmasBrief = "## Design direction\n\nDirection: a candlelit winter market.\nPalette: deep pine #12372a, cream #f6ecd9, one brass accent.\nTypography: Fraunces headings, Inter body.\nComposition: the countdown leads the landing screen."

func TestAVisualFindingCitesTheBriefAndBlocksWhenItsRecipeReplays(t *testing.T) {
	home, dir := setup(t)
	var prompt string
	var refusals []string
	session := func(s omprpc.Spec) omprpc.Outcome {
		prompt = s.Prompt
		visual := map[string]any{"title": "the landing screen is the default template", "scenario": "none", "steps": []any{"Open the landing screen"},
			"recipe": `node shot.mjs "$APP" "$SHOTS/plain.png"; echo Default template`, "expect": "Default template", "shot": "plain.png", "severity": "blocking",
			"rubric": "identity", "brief_quote": "Palette: deep pine #12372a, cream #f6ecd9"}
		for name, mut := range map[string]func(map[string]any){
			"no quote":     func(f map[string]any) { delete(f, "brief_quote") },
			"invented":     func(f map[string]any) { f["brief_quote"] = "Palette: neon pink" },
			"should-fix":   func(f map[string]any) { f["severity"] = "should-fix" },
			"unknown item": func(f map[string]any) { f["rubric"] = "vibes" },
			"fragment":     func(f map[string]any) { f["brief_quote"] = "deep pine" },
		} {
			bad := map[string]any{}
			for k, v := range visual {
				bad[k] = v
			}
			mut(bad)
			if ok, msg, _ := s.OnCall(explorer.Tool, map[string]any{"findings": []any{bad}, "explored": []any{}}); ok {
				t.Errorf("%s: a visual finding that does not cite the brief was accepted", name)
			} else {
				refusals = append(refusals, msg)
			}
		}
		s.OnCall(explorer.Tool, map[string]any{"findings": []any{visual}, "explored": []any{}})
		return omprpc.Outcome{Status: omprpc.StatusAccepted, Turns: 2}
	}
	fresh := func(s runner.Spec) (runner.Observation, error) {
		return runner.Observation{Stdout: "=== t12-recipe-0\nDefault template\n=== t12-recipe-end-0\n"}, nil
	}
	res, err := explorer.Run(explorer.Input{Home: home, Request: req, Lane: "release", Worktree: dir,
		Serve: []string{"npm", "run", "serve"}, ServeURL: "http://127.0.0.1:8787", Image: "t12-web:1",
		Brief: christmasBrief, Screens: []spec.Term{{Term: "Countdown", Meaning: "days to Christmas", Screen: "landing"}},
		Agent: &readonlysession.Options{Session: session, BunBin: "/usr/bin/bun"}, Exec: fresh,
		CageExec: func(string) (string, error) { return "", nil }})
	if err != nil {
		t.Fatal(err)
	}
	if len(refusals) != 5 {
		t.Errorf("refusals: %q", refusals)
	}
	if res.Verdict != record.Fail || len(res.Findings) != 1 || res.Findings[0].Severity != record.Blocking {
		t.Fatalf("verdict %s, findings %+v", res.Verdict, res.Findings)
	}
	if !strings.Contains(res.Findings[0].Message, "visual rubric identity") || !strings.Contains(res.Findings[0].Message, "deep pine") {
		t.Errorf("the finding does not cite the rubric and the brief: %s", res.Findings[0].Message)
	}
	for _, want := range []string{"candlelit winter market", "Fraunces headings", `"screens"`, "landing", "## Visual review against the brief"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("prompt lacks %q:\n%s", want, prompt)
		}
	}
}

const fullBleedBrief = christmasBrief + "\nArt: a snowy clearing with pines and elves.\nScreens:\ntitle-screen: full-bleed snowy scene, Fraunces title, the elf picker and a red Play button.\nplay-screen: the arena with a top HUD."

func TestTheFactoryFailsAFramedFirstScreenWhenTheBriefMakesItFullBleed(t *testing.T) {
	quiet := func(s omprpc.Spec) omprpc.Outcome {
		s.OnCall(explorer.Tool, map[string]any{"findings": []any{}, "explored": []any{"Play a round"}})
		return omprpc.Outcome{Status: omprpc.StatusAccepted, Turns: 1}
	}
	screens := []spec.Term{{Term: "Title", Meaning: "the opening screen", Screen: "title-screen"}, {Term: "Play", Meaning: "the arena", Screen: "play-screen"}}
	for name, tc := range map[string]struct {
		brief, printed string
		fails, runs    bool
	}{
		"a framed card":            {fullBleedBrief, "INSET-CARD: the first screen sits in a framed box at x=24 y=99 1232x669 on a plain 1280x800 page", true, true},
		"a full-bleed scene":       {fullBleedBrief, "full-bleed ok: a scene is drawn outside the frame", false, true},
		"a brief without the word": {strings.Replace(fullBleedBrief, "full-bleed snowy scene", "a centred card", 1), "", false, false},
	} {
		t.Run(name, func(t *testing.T) {
			home, dir := setup(t)
			var scripts []string
			fresh := func(s runner.Spec) (runner.Observation, error) {
				scripts = append(scripts, s.Argv[len(s.Argv)-1])
				return runner.Observation{Stdout: "=== t12-recipe-0\n" + tc.printed + "\n=== t12-recipe-end-0\n"}, nil
			}
			res, err := explorer.Run(explorer.Input{Home: home, Request: req, Lane: "release", Worktree: dir,
				Serve: []string{"npm", "run", "serve"}, ServeURL: "http://127.0.0.1:8787", Image: "t12-web:1",
				Brief: tc.brief, Screens: screens,
				Agent: &readonlysession.Options{Session: quiet, BunBin: "/usr/bin/bun"}, Exec: fresh,
				CageExec: func(string) (string, error) { return "", nil }})
			if err != nil {
				t.Fatal(err)
			}
			if ran := len(scripts) == 1 && strings.Contains(scripts[0], "process.env.APP") && strings.Contains(scripts[0], "INSET-CARD"); ran != tc.runs {
				t.Fatalf("the probe ran: %v, want %v (%d replays)", ran, tc.runs, len(scripts))
			}
			if !tc.fails {
				if res.Verdict != record.Pass || len(res.Findings) != 0 {
					t.Fatalf("verdict %s, findings %+v", res.Verdict, res.Findings)
				}
				return
			}
			if res.Verdict != record.Fail || len(res.Findings) != 1 || res.Findings[0].Severity != record.Blocking {
				t.Fatalf("verdict %s, findings %+v", res.Verdict, res.Findings)
			}
			if m := res.Findings[0].Message; !strings.Contains(m, "visual rubric hierarchy") || !strings.Contains(m, "title-screen: full-bleed snowy scene") {
				t.Errorf("the finding does not cite the rubric and the screen's line: %s", m)
			}
		})
	}
}

func TestWithoutAVisualBriefTheExplorerJudgesNoLookAndSendsNoBrief(t *testing.T) {
	home, dir := setup(t)
	var prompt, refusal string
	session := func(s omprpc.Spec) omprpc.Outcome {
		prompt = s.Prompt
		f := map[string]any{"title": "plain", "scenario": "none", "steps": []any{"Open it"}, "recipe": `echo "$APP" "$SHOTS/p.png"`, "expect": "x",
			"shot": "p.png", "severity": "blocking", "rubric": "identity", "brief_quote": "anything"}
		if ok, msg, _ := s.OnCall(explorer.Tool, map[string]any{"findings": []any{f}, "explored": []any{}}); ok {
			t.Error("a visual finding was accepted with no visual brief")
		} else {
			refusal = msg
		}
		s.OnCall(explorer.Tool, map[string]any{"findings": []any{}, "explored": []any{"API answers"}})
		return omprpc.Outcome{Status: omprpc.StatusAccepted, Turns: 2}
	}
	res, err := explorer.Run(explorer.Input{Home: home, Request: req, Lane: "release", Worktree: dir,
		Serve: []string{"npm", "run", "serve"}, ServeURL: "http://127.0.0.1:8787",
		Agent:    &readonlysession.Options{Session: session, BunBin: "/usr/bin/bun"},
		Exec:     func(runner.Spec) (runner.Observation, error) { return runner.Observation{}, nil },
		CageExec: func(string) (string, error) { return "", nil }})
	if err != nil {
		t.Fatal(err)
	}
	if res.Verdict != record.Pass || strings.Contains(prompt, "visual_brief\":") || !strings.Contains(refusal, "no visual_brief") {
		t.Errorf("verdict %s, refusal %q, prompt:\n%s", res.Verdict, refusal, prompt)
	}
}

func TestBriefOfIsEmptyForAChangeWithoutAVisualBrief(t *testing.T) {
	if b, s := explorer.BriefOf("Use the repository pattern for storage.", []spec.Term{{Term: "Order", Meaning: "a purchase"}}); b != "" || s != nil {
		t.Errorf("a non-UI change got a brief: %q %v", b, s)
	}
	if b, _ := explorer.BriefOf("Keep the current look; store posts in D1.", []spec.Term{{Term: "Home", Meaning: "the posts", Screen: "home"}}); b != "" {
		t.Errorf("free design notes on a change with screens were taken as a visual brief: %q", b)
	}
	b, s := explorer.BriefOf(christmasBrief, []spec.Term{{Term: "Order", Meaning: "x"}, {Term: "Countdown", Meaning: "y", Screen: "landing"}})
	if b != christmasBrief || len(s) != 1 || s[0].Screen != "landing" {
		t.Errorf("brief %q screens %v", b, s)
	}
}
