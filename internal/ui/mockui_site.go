package ui

import (
	"bytes"
	"compress/gzip"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"sync"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// Site templates are pages of real websites, taken as they are drawn: their layout, type, spacing, borders and
// shadows. scripts/site-snapshot cuts a page down to one self-contained file with every colour written onto the
// --mk-* variables and every piece of text turned into a numbered slot. This file puts a project's colours and
// words into those slots; everything else stays the website's.

//go:embed sitetemplates/*.html.gz sitetemplates/*.slots.json
var siteTemplateFS embed.FS

// siteSlot is one text box of a template: the role it plays, how long the original text was (the text itself is not
// kept), the group of boxes that hold one text broken over lines, and which navigation link it belongs to.
type siteSlot struct {
	I    int    `json:"i"`
	Role string `json:"role"`
	Len  int    `json:"len"`
	G    int    `json:"g"`
	Nav  *int   `json:"nav,omitempty"`
}

type siteTemplate struct {
	html   string
	slots  []siteSlot
	groups [][]int // slot indexes by group, in page order
}

var siteTemplates sync.Map // id -> *siteTemplate (nil when the id has no file)

func siteTemplateByID(id string) *siteTemplate {
	if v, ok := siteTemplates.Load(id); ok {
		return v.(*siteTemplate)
	}
	t := loadSiteTemplate(id)
	siteTemplates.Store(id, t)
	return t
}

func loadSiteTemplate(id string) *siteTemplate {
	gz, err := siteTemplateFS.ReadFile("sitetemplates/" + id + ".html.gz")
	if err != nil {
		return nil
	}
	zr, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		return nil
	}
	page, err := io.ReadAll(zr)
	if err != nil {
		return nil
	}
	raw, err := siteTemplateFS.ReadFile("sitetemplates/" + id + ".slots.json")
	if err != nil {
		return nil
	}
	t := &siteTemplate{html: string(page)}
	if json.Unmarshal(raw, &t.slots) != nil {
		return nil
	}
	at := map[int]int{}
	for i, s := range t.slots {
		g, seen := at[s.G]
		if !seen {
			g = len(t.groups)
			at[s.G] = g
			t.groups = append(t.groups, nil)
		}
		t.groups[g] = append(t.groups[g], i)
	}
	return t
}

// siteTemplateFor names the site template a screen is drawn from on a device (desktop, tablet or mobile), or "" when its
// family has none for it. A family chooses in its own file, so a family can be added without touching the others.
func siteTemplateFor(spec rolecontext.MockUISpec, scr rolecontext.MockScreen, device string) string {
	switch spec.Template {
	case rolecontext.TemplateLanding:
		return siteForLanding(spec, scr, device)
	case rolecontext.TemplateDashboard:
		return siteForDashboard(spec, scr, device)
	case rolecontext.TemplateMobileApp:
		return siteForMobileApp(spec, scr, device)
	case rolecontext.TemplateEcommerce:
		return siteForShop(spec, scr, device)
	case rolecontext.TemplateCountdown:
		return siteForCountdown(spec, scr, device)
	case rolecontext.TemplateBlog:
		return siteForBlog(spec, scr, device)
	case rolecontext.TemplatePortfolio:
		return siteForPortfolio(spec, scr, device)
	}
	return ""
}

var siteSlotRe = regexp.MustCompile(`\{\{s(\d+)\}\}`)
var siteNavRe = regexp.MustCompile(`data-nav="(\d+)"`)

func siteThemeCSS(th rolecontext.MockTheme) string {
	scheme := "light"
	if readableOn(th.Background) == "#ffffff" {
		scheme = "dark"
	}
	// a grey primary has no hue to lend: its tints stay grey instead of turning pink
	tint := 1
	if hslSaturation(th.Primary) < .08 {
		tint = 0
	}
	return fmt.Sprintf(`:root{color-scheme:%s;--mk-bg:%s;--mk-surface:%s;--mk-text:%s;--mk-muted:%s;--mk-primary:%s;--mk-secondary:%s;--mk-accent:%s;--mk-on-primary:%s;--mk-tint:%d}html,body{background:var(--mk-bg);color:var(--mk-text)}`,
		scheme, th.Background, th.Surface, th.Text, th.Muted, th.Primary, th.Secondary, th.Accent, readableOn(th.Primary), tint)
}

// siteDoc draws the screen c shows as the website template id, or reports false when the template is missing.
func (c *mockCtx) siteDoc(id, nonce string) (string, bool) {
	t := siteTemplateByID(id)
	if t == nil {
		return "", false
	}
	words := t.fill(c)
	page := siteSlotRe.ReplaceAllStringFunc(t.html, func(m string) string {
		n, _ := strconv.Atoi(m[3 : len(m)-2])
		if n < 0 || n >= len(words) {
			return ""
		}
		return esc(words[n])
	})
	page = siteNavRe.ReplaceAllStringFunc(page, func(m string) string {
		n, _ := strconv.Atoi(siteNavRe.FindStringSubmatch(m)[1])
		sc := c.spec.Screens[n%len(c.spec.Screens)]
		cur := ""
		if n%len(c.spec.Screens) == c.idx {
			cur = ` aria-current="page"`
		}
		return `data-screen="` + esc(sc.ID) + `"` + cur
	})
	page = c.cdSiteTokens(page)
	page = strings.Replace(page, "{{title}}", esc(c.spec.Brand+" · "+c.scr.Name), 1)
	page = strings.Replace(page, "{{theme}}", siteThemeCSS(c.th), 1)
	page = strings.Replace(page, "<html ", `<html data-device="`+c.device+`" `, 1)
	page = strings.Replace(page, "</head>", "<style>"+pinCSS+"</style></head>", 1)
	page = strings.Replace(page, "</body>", `<script nonce="`+esc(nonce)+`">`+frameScript+"</script></body>", 1)
	return page, true
}
