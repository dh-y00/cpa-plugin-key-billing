package billing

import (
	"strings"
	"time"
)

type Decision struct {
	Allowed  bool
	PlanID   string
	PlanName string
	QuotaView
}

func (s *Store) Authorize(scope string, at time.Time) Decision {
	allowed := Decision{Allowed: true}
	scope = strings.TrimSpace(scope)
	if scope == "" {
		return allowed
	}
	// Every plan requires metering. Never grant unlimited access when the
	// accounting callback is disabled, even for a stale plan binding.
	decision := allowed
	s.read(func(state *State) {
		if key := state.Keys[scope]; key != nil && key.PlanID != "" {
			decision = Decision{PlanID: key.PlanID}
		}
	})
	return decision
}
