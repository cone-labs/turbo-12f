package ui

import rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"

// siteForLanding picks the landing page a spec is drawn from. The flavour is the same choice the drawn pages make: neon is
// a loud page on a light ground, minimal a dark or technical one, cute a playful or warm one. The calm (smooth) flavour stays
// drawn: the Ease Health page it follows hangs on scroll-driven sections that are empty without its scripts.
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
