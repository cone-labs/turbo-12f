package ui

import rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"

// The calm (smooth) flavour stays drawn: the Ease Health page it follows is empty without its scroll scripts.
func siteForLanding(spec rolecontext.MockUISpec, _ rolecontext.MockScreen, _ string) string {
	switch landingFlavourOf(spec) {
	case flavourNeon:
		return "cloudflare"
	case flavourMinimal:
		return "vercel"
	case flavourCute:
		return "tines"
	}
	return ""
}
