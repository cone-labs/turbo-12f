package ui

import rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"

const (
	portfolioStudio = "studio"
	portfolioCalm   = "calm"
	portfolioWeb    = "web"
)

func portfolioLookOf(spec rolecontext.MockUISpec) string {
	switch spec.Mood {
	case "calm", "elegant", "warm":
		return portfolioCalm
	case "techy", "dark":
		return portfolioWeb
	}
	return portfolioStudio
}

var portfolioAboutWords = []string{"about", "bio", "team", "people", "story", "studio", "contact", "hire", "press", "news", "writing", "posts", "journal", "notes", "awards", "clients", "services", "cv", "resume", "experience", "approach", "process"}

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
