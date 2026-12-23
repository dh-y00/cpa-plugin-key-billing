package billing

import "testing"

func TestPermissionOnlyPlanBindingFailsClosed(t *testing.T) {
	s := NewStore(nil, nil)
	s.state.Keys["plain"] = &KeyState{}
	s.state.Keys["bound"] = &KeyState{PlanID: "metered"}
	s.state.Keys["stale"] = &KeyState{PlanID: "missing"}
	s.state.Plans = []Plan{{ID: "metered", Windows: []QuotaWindow{{RequestLimit: 1}}}}
	if !s.Authorize("plain", s.Now()).Allowed {
		t.Fatal("unbound key unexpectedly denied")
	}
	for _, scope := range []string{"bound", "stale"} {
		if s.Authorize(scope, s.Now()).Allowed || len(s.state.Keys[scope].Cycles) != 0 {
			t.Fatalf("%s must be denied without activating cycles", scope)
		}
	}
}
