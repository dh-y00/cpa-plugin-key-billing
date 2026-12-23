package plugin

import "testing"

func TestPermissionOnlyUsageDisabled(t *testing.T) {
	caps := registration(1, true).Capabilities
	if caps.UsagePlugin || !caps.RequestInterceptor || !caps.RequestLifecyclePlugin || !caps.Scheduler || !caps.ManagementAPI {
		t.Fatalf("unexpected capabilities: %+v", caps)
	}
	// An empty App has no store: even stale callbacks must not access one.
	for _, raw := range []string{`{"failed":true}`, `{"failed":false}`, `invalid`} {
		if _, err := new(App).handleUsage([]byte(raw)); err != nil {
			t.Fatal(err)
		}
	}
}
