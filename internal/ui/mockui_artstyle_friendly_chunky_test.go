package ui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// A friendly-chunky page promises a pale ground, a deep ink that holds on every panel colour, and a white label on its one action,
// whatever the palette is: a dark project keeps its hues and still gets the pale ground the panels need.
func TestFriendlyChunkyKeepsInkOnPanelsAndWhiteOnTheActionOnEveryPalette(t *testing.T) {
	for name, th := range ncPalettes() {
		tok := fcTokens(safeTheme(th))
		if err := tok.check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if readableOn(tok.Bg) == "#ffffff" {
			t.Errorf("%s: the ground %s is dark", name, tok.Bg)
		}
		for role, fill := range map[string]string{"panel": tok.A1, "ice": tok.A2} {
			if c := rolecontext.Contrast(tok.Ink, fill); c < styleTextRatio {
				t.Errorf("%s: ink on the %s colour %s is %.2f:1", name, role, fill, c)
			}
		}
		if c := rolecontext.Contrast("#ffffff", tok.Action); c < 4.5 {
			t.Errorf("%s: a white label on the action %s is %.2f:1", name, tok.Action, c)
		}
		if tok.Action == tok.A1 {
			t.Errorf("%s: the action and the panel are the same colour %s", name, tok.Action)
		}
		if c := rolecontext.Contrast(tok.Extra["on-navy"], tok.Extra["navy"]); c < 7 {
			t.Errorf("%s: the foot's words hold only %.2f:1 on the navy", name, c)
		}
	}
}

// Every selector the style writes starts from a scope, and the project's name reaches the stylesheet only as an escaped string: a name that
// tries to end the string or the style block draws as text.
func TestFriendlyChunkyExpandsEveryScopeAndEscapesTheName(t *testing.T) {
	c := &mockCtx{spec: rolecontext.MockUISpec{Brand: `Marlowe "Bake" </style><script>x()</script>\`}}
	css := fcCSS(c)
	if m := regexp.MustCompile(`@[asbcp][ {,.:\[]`).FindString(strings.ReplaceAll(css, "@st", "")); m != "" {
		t.Errorf("an unexpanded scope %q is left in the style", m)
	}
	for _, tag := range []string{"{{ROUND}}", "{{BRAND}}"} {
		if strings.Contains(css, tag) {
			t.Errorf("the placeholder %s is left in the style", tag)
		}
	}
	if strings.Contains(css, "</style>") || strings.Contains(css, "<script") {
		t.Error("a project name ended the style block")
	}
	if !strings.Contains(css, `content:"Marlowe \"Bake\" \3c /style\3e \3c script\3e x()\3c /script\3e \\"`) {
		t.Errorf("the ghost word is not the escaped name: %s", regexp.MustCompile(`content:"Marlowe[^;]*;`).FindString(css))
	}
	for _, scope := range fcScopes {
		if !strings.Contains(css, scope) {
			t.Errorf("no rule is written against %q", scope)
		}
	}
}

// The chips on the landing stage are the screen's own item titles, at most three, in order, and a screen with none draws no chip.
func TestFriendlyChunkyChipsAreTheScreensOwnWords(t *testing.T) {
	spec := withStyle(styleSpecs()[rolecontext.TemplateLanding], "friendly-chunky")
	doc := renderMockUI(spec, "home", "desktop", designBrand, "n", mockNow)
	items := spec.Screens[0].Items
	for i := range 3 {
		if want := fmt.Sprintf(`<span class="fc-chip k%d">%s</span>`, i, esc(items[i].Title)); !strings.Contains(doc, want) {
			t.Errorf("chip %d is not %q", i, items[i].Title)
		}
	}
	if strings.Contains(doc, `fc-chip k3`) {
		t.Error("a fourth chip is drawn")
	}
	empty := spec
	empty.Screens = []rolecontext.MockScreen{{ID: "home", Name: "Home", Headline: "Slow bread", Cta: "Order"}}
	if doc := renderMockUI(empty, "home", "desktop", designBrand, "n", mockNow); strings.Contains(doc, `class="fc-chip`) {
		t.Error("a screen with no items draws chips")
	}
}

// The countdown's own clock stays in the hero, so the page script still finds the target and the four unit hooks to tick.
func TestFriendlyChunkyCountdownKeepsTheClockTheScriptTicks(t *testing.T) {
	spec := withStyle(styleSpecs()[rolecontext.TemplateCountdown], "friendly-chunky")
	doc := renderMockUI(spec, "home", "desktop", designBrand, "n", mockNow)
	if n := strings.Count(doc, `data-target="`); n != 1 {
		t.Errorf("%d clocks carry a target", n)
	}
	for _, u := range []string{"d", "h", "m", "s"} {
		if n := strings.Count(doc, fmt.Sprintf(`data-u="%s"`, u)); n != 1 {
			t.Errorf("unit %s is drawn %d times", u, n)
		}
	}
	if !strings.Contains(doc, `class="fc-tiles"`) {
		t.Error("the clock is not drawn in the tiles row")
	}
}

func TestWriteFriendlyChunkyPalettes(t *testing.T) { sgdWritePalettes(t, "friendly-chunky") }
