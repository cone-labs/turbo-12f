package explorer_test

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	factory "github.com/cone-labs/turbo-12f/assets"
	"github.com/cone-labs/turbo-12f/internal/omprpc"
	"github.com/cone-labs/turbo-12f/internal/readonlysession"
	"github.com/cone-labs/turbo-12f/internal/record"
	"github.com/cone-labs/turbo-12f/internal/roles/explorer"
	"github.com/cone-labs/turbo-12f/internal/runner"
)

var recipeStart = regexp.MustCompile(`echo '=== t12-recipe-(\d+)'`)

// answers gives each probe recipe in a replay script the output a real run of that probe would print.
func answers(script string, byProbe map[string]string) string {
	var out strings.Builder
	starts := recipeStart.FindAllStringSubmatchIndex(script, -1)
	for n, m := range starts {
		end := len(script)
		if n+1 < len(starts) {
			end = starts[n+1][0]
		}
		body := script[m[1]:end]
		printed := ""
		for probe, text := range byProbe {
			if strings.Contains(body, "runProbe('"+probe+"'") {
				printed = text
			}
		}
		fmt.Fprintf(&out, "=== t12-recipe-%s\n%s\n=== t12-recipe-end-%s\n", script[m[2]:m[3]], printed, script[m[2]:m[3]])
	}
	return out.String()
}

func runExplorerWith(t *testing.T, exec func(runner.Spec) (runner.Observation, error)) explorer.Result {
	t.Helper()
	home, dir := setup(t)
	quiet := func(s omprpc.Spec) omprpc.Outcome {
		s.OnCall(explorer.Tool, map[string]any{"findings": []any{}, "explored": []any{"Opened the app"}})
		return omprpc.Outcome{Status: omprpc.StatusAccepted, Turns: 1}
	}
	res, err := explorer.Run(explorer.Input{Home: home, Request: req, Lane: "release", Worktree: dir,
		Serve: []string{"true"}, ServeURL: "http://127.0.0.1:8787", Image: "t12-web:1",
		Agent: &readonlysession.Options{Session: quiet, BunBin: "/usr/bin/bun"}, Exec: exec,
		CageExec: func(string) (string, error) { return "", nil }})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestAProbeThatFiresBlocksTheReleaseAndQuotesTheControlOrCounter(t *testing.T) {
	var scripts []string
	res := runExplorerWith(t, func(s runner.Spec) (runner.Observation, error) {
		script := s.Argv[len(s.Argv)-1]
		scripts = append(scripts, script)
		return runner.Observation{Stdout: answers(script, map[string]string{
			"controls": "FINDING label-mismatch: \"Back to Game\" (a) on \"Round\" (/play) leads to the title screen \"Snow Fight\" (/), not to Game (1280x800 and 375x740)\n" +
				"FINDING dead-control: \"Save\" (button) on \"Snow Fight\" (/) does nothing: no change (1280x800)\n" +
				"T12-FINDINGS []\ncontrols: 2 finding(s) (3 click(s) on 2 screen(s) at 1280x800)",
			"idle-game": "FINDING opponent-scores-while-idle: \"Computer\" reached 6 points 1.5 s into a round while nobody pressed anything, and \"Player 1\" had 0 (1280x800)\nidle-game: 1 finding(s) (x)",
		})}, nil
	})
	if len(scripts) != 1 {
		t.Fatalf("%d replays, want the probes on one fresh copy of the build", len(scripts))
	}
	if res.Verdict != record.Fail || len(res.Findings) != 2 {
		t.Fatalf("verdict %s, findings %+v", res.Verdict, res.Findings)
	}
	var all string
	for _, f := range res.Findings {
		if f.Severity != record.Blocking {
			t.Errorf("a fired probe does not block: %+v", f)
		}
		all += f.Message + "\n"
	}
	for _, want := range []string{`"Back to Game" (a) on "Round" (/play) leads to the title screen`, `"Save" (button)`, `"Computer" reached 6 points`, "replayed on a fresh app"} {
		if !strings.Contains(all, want) {
			t.Errorf("the findings do not quote %q:\n%s", want, all)
		}
	}
	if strings.Contains(all, "installProbe") {
		t.Errorf("a finding carries the whole probe source:\n%s", all)
	}
	if strings.Contains(scripts[0], "runProbe('reach'") {
		t.Errorf("the reach probe ran with no screens to look for")
	}
}

func TestAProbeThatCannotDecideOrFindsNothingAddsNothing(t *testing.T) {
	res := runExplorerWith(t, func(s runner.Spec) (runner.Observation, error) {
		return runner.Observation{Stdout: answers(s.Argv[len(s.Argv)-1], map[string]string{
			"controls":  "controls skipped: no buttons or links found at 1280x800; no buttons or links found at 375x740",
			"idle-game": "idle-game skipped: no score pair found at 1280x800\nT12-FINDINGS []",
		})}, nil
	})
	if res.Verdict != record.Pass || len(res.Findings) != 0 {
		t.Fatalf("verdict %s, findings %+v", res.Verdict, res.Findings)
	}
}

func TestAProbeThatCrashesBlocksNothing(t *testing.T) {
	res := runExplorerWith(t, func(s runner.Spec) (runner.Observation, error) {
		return runner.Observation{Stdout: answers(s.Argv[len(s.Argv)-1], map[string]string{
			"controls":  "Error [ERR_MODULE_NOT_FOUND]: Cannot find package '@playwright/test'",
			"idle-game": "Error [ERR_MODULE_NOT_FOUND]: Cannot find package '@playwright/test'",
		})}, nil
	})
	if res.Verdict != record.Pass || len(res.Findings) != 0 {
		t.Fatalf("verdict %s, findings %+v", res.Verdict, res.Findings)
	}
}

const page = `<!doctype html><meta name=viewport content="width=device-width,initial-scale=1"><title>t</title>`

type fixture map[string]string

func (f fixture) serve(t *testing.T) string {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "ok") })
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		body, ok := f[r.URL.Path]
		if !ok {
			body, ok = f["*"]
		}
		if !ok {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, page+body)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL
}

const (
	title = `<h1>Snow Fight</h1><p>Throw snowballs.</p><button onclick="location.href='/play'">Play</button>`
	score = `<h1>Round</h1><div><span>Player 1</span> <b id=p>0</b></div><div><span>Computer</span> <b id=c>0</b></div>`
)

var fixtures = map[string]struct {
	pages fixture
	want  []string
	none  []string
}{
	"a dead button": {
		pages: fixture{
			"/":     `<h1>Snow Fight</h1><button>Save</button><button onclick="document.getElementById('n').textContent='Saved'">Save note</button><p id=n></p><button onclick="location.href='/play'">Play</button><button onclick="1">Mute</button>`,
			"/play": score + `<a href="/">Back to Menu</a>`,
		},
		want: []string{`"Save" (button)`, "does nothing"},
		none: []string{`"Save note"`, `"Mute"`, "label-mismatch", "opponent"},
	},
	"a Back to Game that lands on the title": {
		pages: fixture{"/": title, "/play": score + `<a href="/">Back to Game</a>`},
		want:  []string{`"Back to Game"`, "leads to the title screen"},
		none:  []string{"no change in address"},
	},
	"a Play Again that lands on the title": {
		pages: fixture{"/": title, "/play": score + `<a href="/">Play Again</a>`},
		want:  []string{`"Play Again"`, "not into a new round"},
		none:  []string{"no change in address"},
	},
	"an opponent that climbs while the player idles": {
		pages: fixture{"/": title, "/play": score + `<a href="/">Back to Menu</a><script>setInterval(()=>{c.textContent=+c.textContent+1},250)</script>`},
		want:  []string{`"Computer" reached`, "nobody pressed anything"},
		none:  []string{"no change in address", "label-mismatch"},
	},
	"a round that ends on its own": {
		pages: fixture{"/": title, "/play": score + `<a href="/">Back to Menu</a><script>setTimeout(()=>{document.body.insertAdjacentHTML('beforeend','<h2>Game Over</h2><button onclick="location.reload()">Play Again</button>')},1500)</script>`},
		want:  []string{"the round ended", "nobody pressing anything"},
	},
}

var cleanPages = fixture{
	"/":     title + `<button aria-pressed="false" onclick="this.setAttribute('aria-pressed','true')">Dark</button><button id=m>Mute</button>`,
	"/play": score + `<button onclick="p.textContent=+p.textContent+1">Throw</button><a href="/">Back to Menu</a>`,
}

func playwrightDir(t *testing.T) string {
	t.Helper()
	candidates := []string{os.Getenv("T12_PLAYWRIGHT_DIR"), "/tmp/pr-r6", "/tmp/clockrepro", "/tmp/r6repo"}
	for _, dir := range candidates {
		if dir == "" {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, "node_modules", "@playwright", "test")); err != nil {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		cmd := exec.CommandContext(ctx, "node", "--input-type=module", "-e",
			"import {chromium} from '@playwright/test'; const b = await chromium.launch(); await b.close()")
		cmd.Dir = dir
		err := cmd.Run()
		cancel()
		if err == nil {
			return dir
		}
	}
	t.Skip("Playwright with a Chromium it can launch is not installed; set T12_PLAYWRIGHT_DIR to a folder whose node_modules has @playwright/test")
	return ""
}

func localExec(t *testing.T, modules string) func(runner.Spec) (runner.Observation, error) {
	return func(s runner.Spec) (runner.Observation, error) {
		link := filepath.Join(s.Dir, "node_modules")
		if _, err := os.Lstat(link); err != nil {
			if err := os.Symlink(filepath.Join(modules, "node_modules"), link); err != nil {
				return runner.Observation{}, err
			}
		}
		cmd := exec.Command(s.Argv[0], s.Argv[1:]...)
		cmd.Dir = s.Dir
		cmd.Env = append(os.Environ(), "T12_PROBE_SETTLE_MS=400", "T12_PROBE_IDLE_MS=4000")
		var out, errb bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errb
		err := cmd.Run()
		return runner.Observation{Stdout: out.String(), Stderr: errb.String()}, err
	}
}

func TestTheProbesRunOnRealPagesThroughTheFactorysRecipe(t *testing.T) {
	modules := playwrightDir(t)
	run := func(t *testing.T, pages fixture) explorer.Result {
		home, dir := setup(t)
		url := pages.serve(t)
		quiet := func(s omprpc.Spec) omprpc.Outcome {
			s.OnCall(explorer.Tool, map[string]any{"findings": []any{}, "explored": []any{"Opened the app"}})
			return omprpc.Outcome{Status: omprpc.StatusAccepted, Turns: 1}
		}
		res, err := explorer.Run(explorer.Input{Home: home, Request: req, Lane: "release", Worktree: dir,
			Serve: []string{"true"}, ServeURL: url, Image: "t12-web:1",
			Agent: &readonlysession.Options{Session: quiet, BunBin: "/usr/bin/bun"}, Exec: localExec(t, modules),
			CageExec: func(string) (string, error) { return "", nil }})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	for name, tc := range fixtures {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			res := run(t, tc.pages)
			var all string
			for _, f := range res.Findings {
				if f.Severity != record.Blocking {
					t.Errorf("%+v", f)
				}
				all += f.Message + "\n"
			}
			if res.Verdict != record.Fail {
				t.Fatalf("verdict %s, findings:\n%s", res.Verdict, all)
			}
			for _, w := range tc.want {
				if !strings.Contains(all, w) {
					t.Errorf("no finding says %q:\n%s", w, all)
				}
			}
			for _, w := range tc.none {
				if strings.Contains(all, w) {
					t.Errorf("a finding says %q:\n%s", w, all)
				}
			}
		})
	}
	t.Run("a clean page", func(t *testing.T) {
		t.Parallel()
		res := run(t, cleanPages)
		if res.Verdict != record.Pass || len(res.Findings) != 0 {
			t.Fatalf("verdict %s, findings %+v", res.Verdict, res.Findings)
		}
	})
}

var runScript = func(t *testing.T, modules, name string, app string, screens string) string {
	t.Helper()
	lib, _ := fs.ReadFile(factory.Files, "probes/lib.mjs")
	script, err := fs.ReadFile(factory.Files, "probes/"+name)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(modules, fmt.Sprintf(".t12-%s-%d.mjs", strings.TrimSuffix(name, ".mjs"), time.Now().UnixNano()))
	if err := os.WriteFile(file, append(append(lib, '\n'), script...), 0o644); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(file)
	cmd := exec.Command("node", file)
	cmd.Dir = modules
	cmd.Env = append(os.Environ(), "APP="+app, "SHOTS="+t.TempDir(), "T12_SCREENS="+screens, "T12_PROBE_SETTLE_MS=400", "T12_PROBE_IDLE_MS=3000")
	out, _ := cmd.CombinedOutput()
	return string(out)
}

func TestTheReachProbeNamesTheExpectedScreensNoClickReaches(t *testing.T) {
	modules := playwrightDir(t)
	pages := fixture{
		"/":         title + `<a href="/howto">How to play</a>`,
		"/play":     score + `<a href="/">Back to Menu</a>`,
		"/howto":    `<h1>How to play</h1><p>Throw.</p><a href="/">Home</a>`,
		"/unlinked": `<h1>Settings</h1>`,
	}
	app := pages.serve(t)
	screens := `[{"id":"title-screen","title":"Title"},{"id":"play-screen","title":"Play"},{"id":"howto-screen","title":"How to play"},{"id":"settings-screen","title":"Settings"},{"id":"results-screen","title":"Results"}]`
	out := runScript(t, modules, "reach.mjs", app, screens)
	if !strings.Contains(out, `FINDING screen-unreachable: the spec names the screen "settings-screen"`) {
		t.Errorf("the unreachable Settings screen is not named:\n%s", out)
	}
	for _, reached := range []string{"title-screen", "play-screen", "howto-screen", "results-screen"} {
		if strings.Contains(out, `screen "`+reached+`"`) {
			t.Errorf("%s was reached (or needs a played round) but is reported:\n%s", reached, out)
		}
	}
	if clean := runScript(t, modules, "reach.mjs", app, `[{"id":"howto-screen","title":"How to play"}]`); strings.Contains(clean, "FINDING ") || !strings.Contains(clean, "reach ok") {
		t.Errorf("a reachable screen is reported:\n%s", clean)
	}
}

func TestTheReachProbeAnswersAnErrorPageByAskingForAnAddressThatDoesNotExist(t *testing.T) {
	modules := playwrightDir(t)
	screens := `[{"id":"not-found","title":"Not Found (404)"},{"id":"error","title":"Error state"}]`
	withPage := fixture{"/": title + `<a href="/howto">How to play</a>`, "/howto": `<h1>How to play</h1><a href="/">Home</a>`}
	if out := runScript(t, modules, "reach.mjs", withPage.serve(t), screens); strings.Contains(out, "FINDING ") || !strings.Contains(out, "reach ok") {
		t.Errorf("an app that answers a missing address with its 404 page is reported:\n%s", out)
	}
	withoutPage := fixture{"/": title + `<a href="/howto">How to play</a>`, "/howto": `<h1>How to play</h1><a href="/">Home</a>`, "*": title + `<a href="/howto">How to play</a>`}
	out := runScript(t, modules, "reach.mjs", withoutPage.serve(t), screens)
	if !strings.Contains(out, `FINDING screen-unreachable: the spec names the screen "not-found"`) {
		t.Errorf("an app that shows its home page for a missing address has no 404 page, and the finding is missing:\n%s", out)
	}
	if strings.Contains(out, `screen "error"`) {
		t.Errorf("an error state no click or address can trigger is reported:\n%s", out)
	}
}

var knownGoodApps = map[string]struct {
	pages   fixture
	screens string
}{
	"a game with hearts, a mute button and a 404 page": {
		pages: fixture{
			"/":     `<h1>Snow Fight</h1><p>Throw snowballs.</p><button onclick="location.href='/play'">Play</button><button aria-pressed="false" onclick="this.setAttribute('aria-pressed','true')">Mute</button>`,
			"/play": `<h1>Round</h1><p>Hearts <b id=h>3</b></p><p>Time <b id=t>60</b></p><button onclick="h.textContent=2">Throw</button><a href="/">Back to Title</a>`,
		},
		screens: `[{"id":"title","title":"Title Screen"},{"id":"game","title":"Game Screen"},{"id":"not-found","title":"Not Found screen"},{"id":"error","title":"Error state"}]`,
	},
	"a score game whose opponent waits for the player": {
		pages: fixture{
			"/":     title,
			"/play": score + `<button onclick="p.textContent=+p.textContent+1">Throw</button><a href="/">Back to Menu</a>`,
		},
		screens: `[{"id":"title","title":"Title"},{"id":"play","title":"Play"},{"id":"round-over","title":"Round Over"},{"id":"404","title":"404 page"}]`,
	},
	"a single page that answers every address with a 404 page": {
		pages: fixture{
			"/":      `<h1>Pastry menu</h1><a href="/hours">Hours</a>`,
			"/hours": `<h1>Hours</h1><a href="/">Menu</a>`,
			"*":      `<h1>Page not found</h1><a href="/">Menu</a>`,
		},
		screens: `[{"id":"menu","title":"Menu"},{"id":"hours","title":"Hours"},{"id":"not-found","title":"Not Found"}]`,
	},
}

func TestEveryProbeLeavesAKnownGoodAppAlone(t *testing.T) {
	modules := playwrightDir(t)
	for name, tc := range knownGoodApps {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			app := tc.pages.serve(t)
			for _, probe := range []string{"controls.mjs", "idle-game.mjs", "reach.mjs"} {
				if out := runScript(t, modules, probe, app, tc.screens); strings.Contains(out, "FINDING ") {
					t.Errorf("%s reports a finding on an app nothing is wrong with:\n%s", probe, out)
				}
			}
		})
	}
}

func TestAProbeThatCannotLoadOrFindControlsSkipsInsteadOfFiring(t *testing.T) {
	modules := playwrightDir(t)
	pages := fixture{"/": `<h1>Only text</h1><p>No buttons, no links.</p>`}
	for probe, want := range map[string]string{"controls.mjs": "controls skipped: no buttons or links found", "idle-game.mjs": "idle-game skipped: no score pair found"} {
		if out := runScript(t, modules, probe, pages.serve(t), ""); !strings.Contains(out, want) || strings.Contains(out, "FINDING ") {
			t.Errorf("%s printed:\n%s", probe, out)
		}
	}
	if out := runScript(t, modules, "controls.mjs", "http://127.0.0.1:1", ""); !strings.Contains(out, "controls skipped: the page did not load") || strings.Contains(out, "FINDING ") {
		t.Errorf("an app that is down:\n%s", out)
	}
}
