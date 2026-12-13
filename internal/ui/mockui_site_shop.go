package ui

import (
	"strings"

	rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"
)

func siteForShop(spec rolecontext.MockUISpec, scr rolecontext.MockScreen, _ string) string {
	look := "horizon"
	if shopWarm(spec) {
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

func sellsAnything(items []rolecontext.MockItem) bool {
	for _, it := range items {
		now, _, _ := strings.Cut(it.Meta, " was ")
		if _, _, ok := priceOf(rolecontext.MockItem{Meta: now}); ok {
			return true
		}
	}
	return false
}
