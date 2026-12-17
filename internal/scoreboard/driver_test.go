package scoreboard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/spec"
)

const fakeEnv = "T12_FAKE_SCOREBOARD_DIR"

func TestMain(m *testing.M) {
	if dir := os.Getenv(fakeEnv); dir != "" {
		os.Exit(fakeT12(dir, os.Args[1:]))
	}
	os.Exit(m.Run())
}

type scripted struct {
	Replies []map[string]any `json:"replies"`
	Change  spec.Change      `json:"change"`
}

func fakeT12(dir string, args []string) int {
	var calls []string
	if raw, err := os.ReadFile(filepath.Join(dir, "calls.json")); err == nil {
		_ = json.Unmarshal(raw, &calls)
	}
	calls = append(calls, strings.Join(args, "\x00"))
	raw, _ := json.Marshal(calls)
	_ = os.WriteFile(filepath.Join(dir, "calls.json"), raw, 0o644)

	var s scripted
	data, _ := os.ReadFile(filepath.Join(dir, "script.json"))
	_ = json.Unmarshal(data, &s)
	flagValue := func(name string) string {
		i := slices.Index(args, name)
		if i < 0 || i+1 >= len(args) {
			return ""
		}
		return args[i+1]
	}
	switch {
	case args[0] == "repo" && args[1] == "init":
		_ = json.NewEncoder(os.Stdout).Encode(map[string]string{"project_dir": filepath.Join(dir, "project")})
	case args[0] == "ask":
		n := 0
		for _, c := range calls {
			if strings.HasPrefix(c, "ask\x00") {
				n++
			}
		}
		if n > len(s.Replies) {
			os.Stderr.WriteString("fake t12: no scripted reply\n")
			return 1
		}
		_ = json.NewEncoder(os.Stdout).Encode(s.Replies[n-1])
	case args[0] == "scoreboard" && args[1] == "export":
		out := flagValue("--out")
		root := filepath.Dir(filepath.Dir(filepath.Dir(out)))
		if _, err := spec.Write(root, s.Change); err != nil {
			os.Stderr.WriteString(err.Error() + "\n")
			return 1
		}
	default:
		os.Stderr.WriteString("fake t12: unexpected " + strings.Join(args, " ") + "\n")
		return 1
	}
	return 0
}

func fakeDriver(t *testing.T, s scripted) (Driver, string) {
	t.Helper()
	dir := t.TempDir()
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "script.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return Driver{T12: ExecTool{Bin: exe, Env: []string{fakeEnv + "=" + dir}}, WorkDir: filepath.Join(dir, "work")}, dir
}

func callsOf(t *testing.T, dir string) [][]string {
	t.Helper()
	var raw []string
	data, err := os.ReadFile(filepath.Join(dir, "calls.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	var out [][]string
	for _, c := range raw {
		out = append(out, strings.Split(c, "\x00"))
	}
	return out
}

func qs() []map[string]any {
	return []map[string]any{
		{"must_have": "goal", "text": "What is it for?", "recommended": "A game for the hackathon"},
		{"must_have": "pages", "text": "Which pages?", "options": []map[string]any{{"label": "One screen"}, {"label": "Three screens", "value": "Title, arena, score"}}},
		{"must_have": "core_journey", "text": "What is the main thing a player does?", "recommended": "Throw snowballs"},
		{"must_have": "look", "text": "How should it look?", "recommended": "Cozy night"},
	}
}

func demoChange() spec.Change {
	return spec.Change{ID: "demo-game", Title: "Demo game", Why: "why", MustHaves: spec.MustHaves{
		Pages:       mh("Title, arena, score", "Title, arena, score", ""),
		CoreJourney: mh("Deliver presents to chimneys", "Deliver presents to chimneys", ""),
		Look:        mh("Cozy", "yes", ""),
	}, Capabilities: []spec.Capability{{Name: "play", Story: "s", Requirements: []spec.Requirement{req("R1", spec.Must, nil, 1)}}}}
}

func TestDriveAnswersEachQuestionTheWayThePersonaScriptSays(t *testing.T) {
	d, dir := fakeDriver(t, scripted{Change: demoChange(), Replies: []map[string]any{
		{"request": "conv-1", "ready": false, "questions": qs()},
		{"request": "conv-1", "ready": true, "change_id": "demo-game"},
	}})
	b := Brief{ID: "demo-brief", Request: "make me a game", Mode: "technical", Persona: map[string]string{
		"pages": "pick-nth:2", "core_journey": "own-words:Deliver presents to chimneys", "look": "hand-back",
	}}
	run, err := d.Drive(b)
	if err != nil {
		t.Fatal(err)
	}
	calls := callsOf(t, dir)
	if len(calls) != 4 {
		t.Fatalf("calls = %q, want repo init, first ask, answer, export", calls)
	}
	if !slices.Equal(calls[0][:2], []string{"repo", "init"}) || !slices.Contains(calls[0], "demo-brief") {
		t.Errorf("project not initialised under the brief id: %q", calls[0])
	}
	first := calls[1]
	if first[len(first)-1] != "make me a game" || !slices.Contains(first, "technical") || !slices.Contains(first, "--project-dir") {
		t.Errorf("first ask must carry the request, mode and project: %q", first)
	}
	answer := calls[2][slices.Index(calls[2], "--answer")+1]
	want := "1. What is it for?\nAnswer: A game for the hackathon\n\n" +
		"2. Which pages?\nAnswer: Title, arena, score\n\n" +
		"3. What is the main thing a player does?\nAnswer: Deliver presents to chimneys\n\n" +
		"4. How should it look?\nAnswer: you decide"
	if answer != want {
		t.Errorf("answer sent:\n%s\nwant:\n%s", answer, want)
	}
	if !slices.Contains(calls[2], "conv-1") {
		t.Errorf("answer must go to the conversation: %q", calls[2])
	}
	var kinds []string
	for _, g := range run.Given {
		kinds = append(kinds, g.MustHave+"="+g.Kind)
	}
	if !slices.Equal(kinds, []string{"goal=pick-recommended", "pages=pick-nth", "core_journey=own-words", "look=hand-back"}) {
		t.Errorf("given = %v", kinds)
	}
	if !run.Ready || run.Turns != 2 || run.ChangeID != "demo-game" {
		t.Errorf("run = %+v", run)
	}
	m, err := ScoreDir(run.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if m.Change != "demo-game" || m.Weighed.String() != "2/3" {
		t.Errorf("scored the exported change as %+v", m)
	}
}

func TestDriveStopsAtTheTurnLimitAndStillExportsWhatItHas(t *testing.T) {
	more := map[string]any{"request": "c", "ready": false, "change_id": "demo-game", "questions": qs()}
	d, _ := fakeDriver(t, scripted{Change: demoChange(), Replies: []map[string]any{more, more, more}})
	d.MaxTurns = 3
	run, err := d.Drive(Brief{ID: "brief-b", Request: "r", Mode: "daily", Persona: map[string]string{
		"pages": "pick-nth:2", "core_journey": "pick-recommended", "look": "pick-recommended",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if run.Ready || run.Turns != 3 {
		t.Errorf("run = %+v, want not ready after 3 turns", run)
	}
	if _, err := os.Stat(filepath.Join(run.Dir, "proposal.md")); err != nil {
		t.Errorf("the draft was not exported: %v", err)
	}
}

func TestDriveFailsRatherThanGuessingWhenThePersonaCannotAnswer(t *testing.T) {
	d, dir := fakeDriver(t, scripted{Change: demoChange(), Replies: []map[string]any{{"request": "c", "ready": false, "questions": qs()}}})
	_, err := d.Drive(Brief{ID: "brief-b", Request: "r", Mode: "daily", Persona: map[string]string{
		"pages": "pick-nth:5", "core_journey": "hand-back", "look": "hand-back",
	}})
	if err == nil || !strings.Contains(err.Error(), "option") {
		t.Fatalf("err = %v, want the persona's missing option named", err)
	}
	for _, c := range callsOf(t, dir) {
		if slices.Contains(c, "--answer") {
			t.Errorf("an answer was sent anyway: %q", c)
		}
	}
}

func TestDriveFailsWhenIntakeIsNotReadyAndAsksNothing(t *testing.T) {
	d, _ := fakeDriver(t, scripted{Change: demoChange(), Replies: []map[string]any{{"request": "c", "ready": false}}})
	_, err := d.Drive(Brief{ID: "brief-b", Request: "r", Mode: "daily", Persona: map[string]string{
		"pages": "hand-back", "core_journey": "hand-back", "look": "hand-back",
	}})
	if err == nil || !strings.Contains(err.Error(), "asks nothing") {
		t.Fatalf("err = %v", err)
	}
}

func TestDriveReportsAToolFailureWithItsOutput(t *testing.T) {
	d, _ := fakeDriver(t, scripted{Replies: nil})
	_, err := d.Drive(Brief{ID: "brief-b", Request: "r", Mode: "daily", Persona: map[string]string{
		"pages": "hand-back", "core_journey": "hand-back", "look": "hand-back",
	}})
	if err == nil || !strings.Contains(err.Error(), "no scripted reply") {
		t.Fatalf("err = %v", err)
	}
}

func TestBatchAnswerNumbersTheQuestions(t *testing.T) {
	got := BatchAnswer([]Question{{Text: "A?"}, {Text: "B?"}}, []string{"x", "y"})
	if got != "1. A?\nAnswer: x\n\n2. B?\nAnswer: y" {
		t.Errorf("%q", got)
	}
}
