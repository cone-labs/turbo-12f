package ui

import (
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

// siteForShop names the site template a shop screen is drawn from.
//
// The look follows the same choice the drawn shop makes (shopFlavourOf): a warm, festive, playful or elegant mood is the
// Volare Bread store, every other mood the Shopify Horizon demo store (its clean look also stands in for the calm Craft
// theme, which has no mirror). The page follows the screen's layout: a shelf for a list of priced products, a product page
// for a detail, the shelf cut to one row for a cart (the mirrors have no cart page, so a cart is a short list of products),
// and the store's own text page for everything that sells nothing: a list or detail without prices, settings, a calendar,
// a board or a chart. A form is Volare's contact form page; Horizon's mirror has no form page, so its forms are its text
// page. A shelf of up to four products is one row of four, a longer one two rows of four; the screen's own products fill
// the cards and a card that has none takes a name from the Copywriter's lists.
func siteForShop(spec rolecontext.MockUISpec, scr rolecontext.MockScreen, _ string) string {
	look := "horizon"
	if shopFlavourOf(spec) == flavourWarm {
		look = "volare"
	}
	page := "info"
	switch layoutOf(scr) {
	case layoutCart:
		page = "shelf4"
	case layoutList:
		if sellsAnything(scr.Items) {
			page = "shelf"
			if len(scr.Items) <= 4 {
				page = "shelf4"
			}
		}
	case layoutDetail:
		if sellsAnything(scr.Items) {
			page = "product"
		}
	case layoutForm:
		if look == "volare" {
			page = "form"
		}
	}
	return "shop-" + look + "-" + page
}

// sellsAnything reports whether an item has a price. A sale price, "$28 was $34", counts by its price now.
func sellsAnything(items []rolecontext.MockItem) bool {
	for _, it := range items {
		now, _, _ := strings.Cut(it.Meta, " was ")
		if _, _, ok := priceOf(rolecontext.MockItem{Meta: now}); ok {
			return true
		}
	}
	return false
}
