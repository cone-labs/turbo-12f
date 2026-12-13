package ui

import rolecontext "github.com/huyle-gradion/turbo-12f/internal/roles/context"

// siteForDashboard names the site template a spec is drawn from; "" until this family has one.
func siteForDashboard(rolecontext.MockUISpec, rolecontext.MockScreen, string) string { return "" }
