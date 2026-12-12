package ui

import (
	"regexp"
	"strings"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

func nmCSSOf(t *testing.T) string {
	t.Helper()
	spec := withStyle(styleSpecs()[rolecontext.TemplateLanding], "neumorphism")
	st := styles["neumorphism"]
	c := &mockCtx{spec: styleOnPage(spec), scr: spec.Screens[0], device: "desktop", now: mockNow, design: mockDesigns[2], style: &st}
	c.th = c.stylePage(safeTheme(spec.Theme))
	return strings.ReplaceAll(nmCSS(c), "@st", `body[data-style="neumorphism"]`)
}

func TestNeumorphismShapesAreMadeOfLightAndDarkAndEveryEdgeHoldsThreeToOne(t *testing.T) {
	palettes := landingThemes()
	palettes["project"] = styleTheme
	for name, th := range palettes {
		if readableOn(th.Background) == "#ffffff" {
			continue // a light style: the validator refuses a dark page
		}
		tok := nmTokens(safeTheme(th))
		if tok.Surface != tok.Bg {
			t.Errorf("%s: the panel (%s) is not the base (%s)", name, tok.Surface, tok.Bg)
		}
		if rolecontext.Contrast(tok.Extra["shd"], "#ffffff") <= rolecontext.Contrast(tok.Bg, "#ffffff") {
			t.Errorf("%s: the dark shadow %s is not darker than the base %s", name, tok.Extra["shd"], tok.Bg)
		}
		if rolecontext.Contrast(tok.Extra["hil"], "#ffffff") >= rolecontext.Contrast(tok.Bg, "#ffffff") {
			t.Errorf("%s: the light shadow %s is not lighter than the base %s", name, tok.Extra["hil"], tok.Bg)
		}
		if c := rolecontext.Contrast(tok.Extra["edge"], tok.Bg); c < 3 {
			t.Errorf("%s: the control edge is %.2f:1 on the base, under the 3:1 a shape needs", name, c)
		}
		if c := rolecontext.Contrast(tok.Action, tok.Bg); c < 3 {
			t.Errorf("%s: the action %s is %.2f:1 on the base", name, tok.Action, c)
		}
		for _, arc := range []string{tok.A2, tok.A3} {
			if c := rolecontext.Contrast(arc, tok.Bg); c < 3 {
				t.Errorf("%s: the dial arc %s is %.2f:1 on the base", name, arc, c)
			}
		}
		for role, fg := range map[string]string{"ink": tok.Ink, "muted": tok.Muted, "link": tok.Link} {
			for where, ground := range map[string]string{"the base": tok.Bg, "the inside of a well": mix(tok.Bg, tok.Extra["shd"], .95)} {
				if c := rolecontext.Contrast(fg, ground); c < styleTextRatio {
					t.Errorf("%s: %s on %s is %.2f:1", name, role, where, c)
				}
			}
		}
	}
}

var nmRuleRe = regexp.MustCompile(`([^{}@]+)\{([^{}]*)\}`)

func TestEveryNeumorphismControlCarriesAnEdgeAndAFocusRingAndNoStateIsShadowAlone(t *testing.T) {
	css := nmCSSOf(t)
	controls := []string{".btn", ".lpb", ".cell", ".sq", ".ctl", ".pill span", ".qty", ".inp", ".sw", ".nm-pm", ".tbtn", ".fab", ".tabbar", ".nlf", ".cd-choice"}
	for _, m := range nmRuleRe.FindAllStringSubmatch(css, -1) {
		sel, body := m[1], m[2]
		if !strings.Contains(body, "var(--nm-up") && !strings.Contains(body, "var(--nm-in") {
			continue
		}
		if strings.Contains(sel, ":hover") || strings.Contains(sel, ":active") || strings.Contains(sel, ":has(") || strings.Contains(sel, ".lit") || strings.Contains(sel, ".on") || strings.Contains(sel, "[aria-") {
			continue
		}
		// only the last compound of each selector is the thing the rule draws: a rule on ".ctl .row" draws a row, not a control
		for _, one := range strings.Split(sel, ",") {
			f := strings.Fields(strings.TrimSpace(one))
			if len(f) == 0 {
				continue
			}
			last := f[len(f)-1]
			if len(f) > 1 && f[len(f)-2] == ".pill" {
				last = ".pill " + last
			}
			for _, c := range controls {
				if regexp.MustCompile(`(?:^|[>])`+regexp.QuoteMeta(c)+`(?:[:.\[{>]|$)`).MatchString(last) && !strings.Contains(body, "var(--st-edge)") {
					t.Errorf("the control %q is a shadow with no 3:1 edge: %s{%s}", c, strings.TrimSpace(one), body)
				}
			}
		}
	}
	if !strings.Contains(css, "a:focus-visible,") || !strings.Contains(css, "outline:3px solid var(--st-link)") {
		t.Error("the focus ring of the page is gone")
	}
	for name, want := range map[string][]string{
		"a pressed lit cell":      {".cell.lit{", "background:var(--st-action)"},
		"a selected tab":          {".tb nav a.on{", "font-weight:700"},
		"a selected tab's mark":   {".tb nav a.on::after{", "background:var(--st-link)"},
		"a selected size":         {".pill:has(input:checked) span{", "font-weight:800"},
		"a switched-on switch":    {".sw.on{", "background:var(--st-action)"},
		"a pressed bottom tab":    {".tabbar a.on{", "font-weight:800"},
		"a chosen reservation":    {".cd-choice[aria-pressed=true]{", "border-width:2px"},
		"a done task's check box": {".s-done .mk{", "background:var(--st-action)"},
	} {
		i := strings.Index(css, want[0])
		if i < 0 {
			t.Errorf("%s: no rule %q", name, want[0])
			continue
		}
		j := strings.Index(css[i:], "}")
		if !strings.Contains(css[i:i+j], want[1]) {
			t.Errorf("%s: its rule %q does not say %q, so the state would be shadow alone", name, want[0], want[1])
		}
	}
}

func TestTheDialSaysOnlyWhatTheProjectSaidAndItsArcFollowsTheBrand(t *testing.T) {
	spec := withStyle(styleSpecs()[rolecontext.TemplateLanding], "neumorphism")
	st := styles["neumorphism"]
	ctx := func(s rolecontext.MockUISpec) *mockCtx {
		c := &mockCtx{spec: styleOnPage(s), scr: s.Screens[0], device: "desktop", now: mockNow, design: mockDesigns[2], style: &st}
		c.th = c.stylePage(safeTheme(s.Theme))
		return c
	}
	if f := nmFactsOf(ctx(spec)); f.Big != "40" || f.Unit != "hours" || f.Cap != "Baked in Leith since 2014" {
		t.Errorf("the dial says %+v, want the 40 hours of the first point under the eyebrow", f)
	}
	spec.Screens[0].Items = []rolecontext.MockItem{{Title: "Local flour", Text: "Stone-milled in Fife"}}
	if f := nmFactsOf(ctx(spec)); f.Big != spec.Brand {
		t.Errorf("with no number in the words the dial says %q, want the brand", f.Big)
	}
	arcs := map[string]bool{}
	for _, brand := range []string{"Marlowe Bakehouse", "Harbour Hotel", "Corner Cafe", "Studio Lunches", "Ana Silva"} {
		spec.Brand = brand
		arcs[regexp.MustCompile(`--nm-p:\d+%`).FindString(nmDial(ctx(spec), true))] = true
	}
	if len(arcs) < 2 {
		t.Error("five brands draw the same arc")
	}
	if dial := nmDial(ctx(spec), true); !strings.Contains(dial, `aria-hidden="true"`) || strings.Contains(dial, "<button") || strings.Contains(dial, "tabindex") {
		t.Error("the dial is a picture of a control: it must be hidden from a screen reader and take no focus")
	}
}
