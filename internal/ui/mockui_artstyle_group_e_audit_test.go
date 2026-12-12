package ui

import (
	"os"
	"path/filepath"
	"testing"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// TestWriteGroupEAuditSamples draws every screen of every template one of the group's styles may draw, in every palette the validator lets
// through, at both devices, for the browser audit (text contrast and element rectangles past the viewport edge). The shared sample
// writer draws one project palette only, and a dark style needs dark ones.
func TestWriteGroupEAuditSamples(t *testing.T) {
	dir, id := os.Getenv("T12_AUDIT_DIR"), os.Getenv("T12_AUDIT_STYLE")
	if dir == "" || id == "" {
		t.Skip("T12_AUDIT_DIR and T12_AUDIT_STYLE name the folder and the style the audit pages are written for")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, template := range styleTemplates {
		palettes := fittingPalettes(id, template)
		if id == "dark-organic" {
			palettes = darkOrganicPalettes()
		}
		for _, name := range sortedNames(palettes) {
			spec := withStyle(styleSpecsIn(palettes[name])[template], id)
			if rolecontext.CheckMockStyle(spec) != nil {
				continue
			}
			for _, s := range spec.Screens {
				for _, device := range []string{"desktop", "mobile"} {
					doc := renderMockUI(spec, s.ID, device, designBrand, "n", mockNow)
					file := id + "__" + name + "__" + template + "__" + s.ID + "__" + device + ".html"
					if err := os.WriteFile(filepath.Join(dir, file), []byte(doc), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
}
