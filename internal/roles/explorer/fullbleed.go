package explorer

import (
	"io/fs"
	"regexp"
	"strings"

	factory "github.com/cone-labs/turbo-12f/assets"
	"github.com/cone-labs/turbo-12f/internal/spec"
)

const (
	fullBleedProbeFile = "probes/full-bleed.mjs"
	fullBleedExpect    = "INSET-CARD"
)

var fullBleedRe = regexp.MustCompile(`(?i)\b(?:full[- ]bleed|full[- ]viewport|full[- ]screen|edge[- ]to[- ]edge|fills the (?:whole )?(?:screen|viewport|page))\b`)

// Only the first named screen is measured: it is the one at "/" before anyone clicks, and screens of a game have no URL.
func fullBleedProbe(brief string, screens []spec.Term) (finding, bool, error) {
	if strings.TrimSpace(brief) == "" || len(screens) == 0 || screens[0].Screen == "" {
		return finding{}, false, nil
	}
	line, _, _ := strings.Cut(strings.TrimSpace(spec.ParseVisualBrief(brief).Lines[strings.ToLower(screens[0].Screen)]), "\n")
	if !fullBleedRe.MatchString(line) {
		return finding{}, false, nil
	}
	script, err := fs.ReadFile(factory.Files, fullBleedProbeFile)
	if err != nil {
		return finding{}, false, err
	}
	return finding{
		Title:    "the first screen (" + screens[0].Screen + ") is a framed card on a plain page, but the brief makes it full-bleed",
		Scenario: "none",
		Steps: []string{"Open the app at 1280x800",
			"See the heading and the main button inside a box with a border, rounded corners or a shadow, with plain page around it and no scene outside it"},
		Recipe:     "node --input-type=module <<'T12_PROBE'\n" + strings.TrimSpace(string(script)) + "\nT12_PROBE\n",
		Expect:     fullBleedExpect,
		Shot:       "full-bleed-inset-card.png",
		Severity:   "blocking",
		Rubric:     "hierarchy",
		BriefQuote: screens[0].Screen + ": " + line,
		factory:    true,
	}, true, nil
}
