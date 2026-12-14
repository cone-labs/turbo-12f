package ui

import rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"

// siteForBlog picks the blog page a screen is drawn from: the look from the spec's mood (the same choice the drawn pages
// make, blogFlavour), the page type from the screen's layout. A list of posts is an index page; an article, and a
// screen that is a page of reading (a form to subscribe, a settings or about page), is an article page.
//
//	paper  Anthropic Engineering: a statement, a featured post, a grid of square plates; the article has a side column
//	dark   Linear Now: quiet cards with hairline gutters; the article is a centred title and a narrow column
//	card   Maggie Appleton: bordered paper cards; the article has a large serif title and a subtitle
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
