package access

import (
	"encoding/json"
	"testing"
)

func TestWorkspaceTeamAutoResolveTechnicalDefaultsAndRoundTrip(t *testing.T) {
	var legacy WorkspaceTeam
	if !legacy.AutoResolveTechnicalEnabled() {
		t.Fatalf("legacy team with nil AutoResolveTechnical should default to enabled")
	}

	off := false
	on := true
	wtOff := WorkspaceTeam{Slug: "core", Name: "Core", AutoResolveTechnical: &off}
	if wtOff.AutoResolveTechnicalEnabled() {
		t.Fatalf("team with AutoResolveTechnical=false should be disabled")
	}
	wtOn := WorkspaceTeam{Slug: "core", Name: "Core", AutoResolveTechnical: &on}
	if !wtOn.AutoResolveTechnicalEnabled() {
		t.Fatalf("team with AutoResolveTechnical=true should be enabled")
	}

	stOff := State{Workspaces: map[string]WorkspaceTeam{"core": wtOff}}
	stOn := State{Workspaces: map[string]WorkspaceTeam{"core": wtOn}}
	rOff := stOff.rows()
	rOn := stOn.rows()
	if rOff.workspaces["core"] == rOn.workspaces["core"] {
		t.Fatalf("expected rows() to distinguish AutoResolveTechnical false vs true")
	}

	raw, err := json.Marshal(wsDocFromVal(rOff.workspaces["core"]))
	if err != nil {
		t.Fatal(err)
	}
	var decoded wsDoc
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.AutoResolveTechnical == nil || *decoded.AutoResolveTechnical {
		t.Fatalf("decoded AutoResolveTechnical = %v, want false", decoded.AutoResolveTechnical)
	}
}
