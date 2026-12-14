package project

import (
	"encoding/json"
	"testing"
)

func TestAutoResolveTechnicalDefaultsAndPrecedence(t *testing.T) {
	def := DefaultPreferences()
	if def.Autonomy.AutoResolveTechnical != AutoResolveInherit {
		t.Fatalf("default AutoResolveTechnical = %q, want %q", def.Autonomy.AutoResolveTechnical, AutoResolveInherit)
	}

	var legacy Preferences
	if err := json.Unmarshal([]byte(`{"schema":1,"autonomy":{"level":"default"}}`), &legacy); err != nil {
		t.Fatal(err)
	}
	au := legacy.ResolveAutonomyWithTeam("", true)
	if !au.AutoResolveTechnical || au.AutoResolveCap != DefaultAutoResolveCap {
		t.Fatalf("legacy default with team=true: got enabled=%v cap=%d", au.AutoResolveTechnical, au.AutoResolveCap)
	}

	cases := []struct {
		name     string
		level    string
		projMode string
		isTeamOn bool
		wantOn   bool
		wantCap  int
	}{
		{"review overrides on", AutonomyReview, AutoResolveOn, true, false, 0},
		{"default inherit team on", AutonomyDefault, AutoResolveInherit, true, true, DefaultAutoResolveCap},
		{"default inherit team off", AutonomyDefault, AutoResolveInherit, false, false, 0},
		{"default on overrides team off", AutonomyDefault, AutoResolveOn, false, true, DefaultAutoResolveCap},
		{"default off overrides team on", AutonomyDefault, AutoResolveOff, true, false, 0},
		{"auto off overrides team on", AutonomyAuto, AutoResolveOff, true, false, 0},
		{"turbo off overrides team on", AutonomyTurbo, AutoResolveOff, true, false, 0},
		{"turbo on uses cap", AutonomyTurbo, AutoResolveOn, false, true, DefaultAutoResolveCap},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := DefaultPreferences()
			p.Autonomy.Level = tc.level
			p.Autonomy.AutoResolveTechnical = tc.projMode
			got := p.ResolveAutonomyWithTeam("", tc.isTeamOn)
			if got.AutoResolveTechnical != tc.wantOn || got.AutoResolveCap != tc.wantCap {
				t.Fatalf("got enabled=%v cap=%d, want enabled=%v cap=%d", got.AutoResolveTechnical, got.AutoResolveCap, tc.wantOn, tc.wantCap)
			}
		})
	}

	var found bool
	for _, s := range preferenceSettings {
		if s.key == "autonomy.auto_resolve_technical" {
			found = true
			if s.isSafety {
				t.Fatalf("autonomy.auto_resolve_technical should have safety=false")
			}
		}
	}
	if !found {
		t.Fatalf("autonomy.auto_resolve_technical not registered in preferenceSettings")
	}
}
