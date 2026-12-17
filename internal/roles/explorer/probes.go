package explorer

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"

	factory "github.com/cone-labs/turbo-12f/assets"
	"github.com/cone-labs/turbo-12f/internal/served"
)

const (
	probeLibFile    = "probes/lib.mjs"
	probeFindingTag = "FINDING "
)

type interactionProbe struct {
	file, title  string
	steps        []string
	shot         string
	needsScreens bool
}

var interactionProbes = []interactionProbe{
	{
		file:  "probes/controls.mjs",
		title: "a control does nothing, or leads somewhere other than its label says",
		steps: []string{"Open the app at 1280x800 and at 375x740",
			"Press each button and link on the first screens, one at a time, on a fresh page",
			"See nothing change, or a Back to X, Home or Play Again control land on the title screen instead"},
		shot: "interaction-controls.png",
	},
	{
		file:  "probes/idle-game.mjs",
		title: "the opponent scores, or the round ends, while the player does nothing",
		steps: []string{"Open the app at 1280x800 and at 375x740",
			"Press the start control and touch nothing for 10 seconds",
			"See the computer opponent pull 5 or more points ahead, or the round end"},
		shot: "interaction-idle.png",
	},
	{
		file:  "probes/reach.mjs",
		title: "a screen the spec names cannot be reached by clicking",
		steps: []string{"Open the app at 1280x800 and at 375x740",
			"Press every control, three levels deep, from the first screen",
			"See no screen with the name of a screen the spec lists"},
		shot:         "interaction-reach.png",
		needsScreens: true,
	},
}

type expectedScreen struct {
	ID    string `json:"id,omitempty"`
	Title string `json:"title,omitempty"`
}

func expectedScreens(in Input) []expectedScreen {
	out := make([]expectedScreen, 0, len(in.ScreenRefs))
	for _, r := range in.ScreenRefs {
		out = append(out, expectedScreen{ID: r.ID, Title: r.Title})
	}
	return out
}

func interactionFindings(in Input) ([]finding, error) {
	lib, err := fs.ReadFile(factory.Files, probeLibFile)
	if err != nil {
		return nil, err
	}
	screens := expectedScreens(in)
	var env string
	if len(screens) > 0 {
		data, err := json.Marshal(screens)
		if err != nil {
			return nil, err
		}
		env = "export T12_SCREENS=" + served.ShellJoin([]string{string(data)}) + "\n"
	}
	var out []finding
	for _, p := range interactionProbes {
		if p.needsScreens && len(screens) == 0 {
			continue
		}
		script, err := fs.ReadFile(factory.Files, p.file)
		if err != nil {
			return nil, err
		}
		out = append(out, finding{
			Title:    p.title,
			Scenario: "none",
			Steps:    p.steps,
			Recipe: env + "node --input-type=module <<'T12_PROBE'\n" +
				strings.TrimSpace(string(lib)) + "\n" + strings.TrimSpace(string(script)) + "\nT12_PROBE\n",
			Expect:   probeFindingTag,
			Shot:     p.shot,
			Severity: "blocking",
			factory:  true,
			probe:    p.file,
		})
	}
	return out, nil
}

func probeLines(output string, i int, tag string) string {
	_, rest, ok := strings.Cut(output, "=== t12-recipe-"+fmt.Sprint(i)+"\n")
	if !ok {
		return ""
	}
	body, _, _ := strings.Cut(rest, "=== t12-recipe-end-"+fmt.Sprint(i))
	var lines []string
	for _, l := range strings.Split(body, "\n") {
		if strings.HasPrefix(l, tag) {
			lines = append(lines, "- "+strings.TrimSpace(strings.TrimPrefix(l, tag)))
		}
	}
	return strings.Join(lines, "\n")
}
