package ui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// auditPalettes are the palettes the browser audit draws a style on, in the order they are picked: light grounds first for a light
// style, dark grounds first for a dark one, and alternating for a style that takes either. Two dark palettes beyond the shared
// landing set let a dark-only style reach six palettes.
func auditPalettes() map[string]rolecontext.MockTheme {
	out := map[string]rolecontext.MockTheme{"project": styleTheme}
	for name, th := range landingThemes() {
		out[name] = th
	}
	out["deepgreen"] = sampleTheme("#0b1f17", "#12291f", "#e8f5ee", "#9cbfae", "#34d399", "#fbbf24", "#f472b6")
	out["wine"] = sampleTheme("#1c0a12", "#28111b", "#fbeaf0", "#d3a3b5", "#f43f5e", "#fb923c", "#a78bfa")
	return out
}

var auditPaletteOrder = []string{
	"project", "navy", "pastel", "midnight", "forest", "charcoal", "sand", "neongrn", "red", "deepgreen", "ice", "wine", "yellow", "mono", "slate",
}

// auditPalettesFor lists up to n palette names a style may be drawn on for a template, in auditPaletteOrder, as the validator decides.
func auditPalettesFor(style, template string, n int) []string {
	all := auditPalettes()
	var out []string
	for _, name := range auditPaletteOrder {
		spec := styleSpecsIn(all[name])[template]
		spec.Style = style
		if rolecontext.CheckMockStyle(spec) != nil {
			continue
		}
		out = append(out, name)
		if len(out) == n {
			break
		}
	}
	return out
}

type auditPage struct {
	Style    string `json:"style"`
	Palette  string `json:"palette"`
	Template string `json:"template"`
	Screen   string `json:"screen"`
	Device   string `json:"device"`
	File     string `json:"file"`
}

// TestWriteStyleAuditPages writes every registered style on every palette it accepts, in every template it draws, every screen, at
// the three widths the audit loads (mobile 390, tablet 820, desktop 1280), plus manifest.json. Dark-only styles are covered too.
// T12_AUDIT_DIR names the folder; T12_AUDIT_STYLE limits it to one style; T12_AUDIT_PALETTES (default 6) caps palettes per template.
func TestWriteStyleAuditPages(t *testing.T) {
	dir := os.Getenv("T12_AUDIT_DIR")
	if dir == "" {
		t.Skip("T12_AUDIT_DIR names the folder the audit pages are written to")
	}
	only := os.Getenv("T12_AUDIT_STYLE")
	n := 6
	if v, err := strconv.Atoi(os.Getenv("T12_AUDIT_PALETTES")); err == nil && v > 0 {
		n = v
	}
	all := auditPalettes()
	var manifest []auditPage
	for _, id := range registeredStyles() {
		if only != "" && only != id {
			continue
		}
		for _, template := range styleTemplates {
			for _, pal := range auditPalettesFor(id, template, n) {
				spec := withStyle(styleSpecsIn(all[pal])[template], id)
				for _, s := range spec.Screens {
					for _, device := range []string{"mobile", "tablet", "desktop"} {
						doc := renderMockUI(spec, s.ID, device, designBrand, "n", mockNow)
						rel := filepath.Join(id, pal, template+"__"+s.ID+"__"+device+".html")
						path := filepath.Join(dir, rel)
						if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(path, []byte(doc), 0o644); err != nil {
							t.Fatal(err)
						}
						manifest = append(manifest, auditPage{id, pal, template, s.ID, device, rel})
					}
				}
			}
		}
	}
	name := "manifest.json"
	if only != "" {
		name = "manifest-" + only + ".json"
	}
	b, err := json.MarshalIndent(manifest, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
		t.Fatal(err)
	}
}
