package ui

import rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"

// The three looks of a portfolio, each a family of real pages (design/mock-references/site-templates-portfolio.md):
//
//	studio  a grid of loud work tiles under one big title (Pentagram's work index and project page)
//	calm    one quiet column of pictures and a short bio (Samuel Kraft's home and project page)
//	web     condensed capitals over a two-column grid of work (a Webflow portfolio template)
//
// A look has an index (a grid or list of work), a case (one piece in full) and an about page (who, how to reach them).
const (
	portfolioStudio = "studio"
	portfolioCalm   = "calm"
	portfolioWeb    = "web"
)

// portfolioLookOf picks the look the way the drawn portfolio picks its flavour: a calm, elegant or warm mood is the quiet
// column, a technical or dark one the condensed capitals, everything else (bold, playful, festive) the studio grid.
func portfolioLookOf(spec rolecontext.MockUISpec) string {
	switch spec.Mood {
	case "calm", "elegant", "warm":
		return portfolioCalm
	case "techy", "dark":
		return portfolioWeb
	}
	return portfolioStudio
}

// portfolioAboutWords name a screen that is about the person or the way to reach them, not a list of their work.
var portfolioAboutWords = []string{"about", "bio", "team", "people", "story", "studio", "contact", "hire", "press", "news", "writing", "posts", "journal", "notes", "awards", "clients", "services", "cv", "resume", "experience", "approach", "process"}

// siteForPortfolio names the site template a screen is drawn from. A piece shown in full (case study) is the look's case page;
// a form, or a screen named for the person or for getting in touch, its about page; every other screen (the work, and the
// layouts a portfolio hardly has: a calendar, a board, a chart) its index of work.
func siteForPortfolio(spec rolecontext.MockUISpec, scr rolecontext.MockScreen, _ string) string {
	prefix := "portfolio-" + portfolioLookOf(spec) + "-"
	layout := layoutOf(scr)
	switch {
	case layout == layoutDetail:
		return prefix + "case"
	case layout == layoutForm, hasAny(exactWords(scr.ID+" "+scr.Name), portfolioAboutWords...):
		return prefix + "about"
	}
	return prefix + "index"
}
