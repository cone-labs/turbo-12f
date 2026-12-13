package ui

import rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"

// siteForMobileApp names the site template a spec is drawn from; "" until this family has one.
func siteForMobileApp(rolecontext.MockUISpec, rolecontext.MockScreen, string) string { return "" }
