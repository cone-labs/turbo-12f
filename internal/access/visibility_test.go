package access

import (
	"slices"
	"testing"
)

func TestProjectVisibilityDefaultsAndOverrides(t *testing.T) {
	def := DefaultProjectVisibility()
	for _, role := range []string{TeamAdmin, TeamPM, TeamBA} {
		if !def.Allows(StageDraft, role) {
			t.Fatalf("default draft should allow %s", role)
		}
	}
	for _, role := range []string{TeamDeveloper, TeamClient} {
		if def.Allows(StageDraft, role) {
			t.Fatalf("default draft should hide from %s", role)
		}
		if !def.Allows(StageBuilding, role) || !def.Allows(StageDone, role) {
			t.Fatalf("default building/done should allow %s", role)
		}
	}

	// Custom override: allow developer on draft, hide client on building, always keep admin.
	custom := (ProjectVisibility{
		Draft:    []string{TeamDeveloper},
		Building: []string{TeamPM, TeamDeveloper},
		Done:     []string{TeamClient},
	}).Normalize()
	if !slices.Contains(custom.Draft, TeamAdmin) || !slices.Contains(custom.Draft, TeamDeveloper) {
		t.Fatalf("custom draft = %v", custom.Draft)
	}
	if custom.Allows(StageDraft, TeamPM) {
		t.Fatal("custom draft should exclude PM when not selected")
	}
	if custom.Allows(StageBuilding, TeamClient) {
		t.Fatal("custom building should exclude Client when not selected")
	}
	if !custom.Allows(StageDone, TeamClient) || !custom.Allows(StageDone, TeamAdmin) {
		t.Fatal("custom done should allow Client and Admin")
	}
}

func TestCanSeeConversationMatchesDraftAndProjectRules(t *testing.T) {
	st := State{
		Workspaces: map[string]WorkspaceTeam{
			"studio": {
				Slug:     "studio",
				Name:     "Studio",
				Members:  map[string]string{"admin@x": TeamAdmin, "pm@x": TeamPM, "ba@x": TeamBA, "dev@x": TeamDeveloper, "client@x": TeamClient},
				Projects: []string{"game"},
			},
		},
	}
	admin := User{Email: "admin@x"}
	pm := User{Email: "pm@x"}
	ba := User{Email: "ba@x"}
	dev := User{Email: "dev@x"}
	client := User{Email: "client@x"}
	stranger := User{Email: "stranger@x"}
	def := DefaultProjectVisibility()

	// Project draft opened by dev: Admin, PM, BA, and opener (dev) can see; client and stranger cannot.
	for _, tc := range []struct {
		u    User
		want bool
	}{
		{admin, true},
		{pm, true},
		{ba, true},
		{dev, true}, // opener
		{client, false},
		{stranger, false},
	} {
		if got := st.CanSeeConversation(tc.u, "game", "studio", "person:dev@x", "asking", def); got != tc.want {
			t.Errorf("project draft for %s = %v, want %v", tc.u.Email, got, tc.want)
		}
	}

	// Project draft opened by admin: dev cannot see by default, until enabled in visibility settings.
	if st.CanSeeConversation(dev, "game", "studio", "person:admin@x", "asking", def) {
		t.Fatal("dev should not see another member's project draft by default")
	}
	devAllowed := ProjectVisibility{Draft: []string{TeamAdmin, TeamPM, TeamBA, TeamDeveloper}, Building: def.Building, Done: def.Done}
	if !st.CanSeeConversation(dev, "game", "studio", "person:admin@x", "asking", devAllowed) {
		t.Fatal("dev should see project draft when enabled in project visibility")
	}

	// Unbound draft project in team studio opened by dev: Admin, PM, BA, and opener (dev) can see; client & stranger cannot.
	for _, tc := range []struct {
		u    User
		want bool
	}{
		{admin, true},
		{pm, true},
		{ba, true},
		{dev, true},
		{client, false},
		{stranger, false},
	} {
		if got := st.CanSeeConversation(tc.u, "", "studio", "person:dev@x", "asking", def); got != tc.want {
			t.Errorf("unbound team draft for %s = %v, want %v", tc.u.Email, got, tc.want)
		}
	}
}
