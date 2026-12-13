package ui

import rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"

func siteForBlog(spec rolecontext.MockUISpec, scr rolecontext.MockScreen, _ string) string {
	look := ""
	switch blogFlavour(spec.Mood) {
	case flPaper:
		look = "paper"
	case flLinear:
		look = "dark"
	case flCard:
		look = "card"
	}
	switch layoutOf(scr) {
	case layoutDetail, layoutForm, layoutSettings:
		return "blog-" + look + "-article"
	}
	return "blog-" + look + "-index"
}
