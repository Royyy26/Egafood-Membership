package integration

import "testing"

func TestDisplayStatus(t *testing.T) {
	for _, c := range []struct{ integration, discovery, connection, processing, want string }{
		{"DEACTIVATED", "DISCOVERY_MISSING", "CONNECTED", "PAUSED", "DEACTIVATED"},
		{"INACTIVE", "DISCOVERY_MISSING", "NOT_OPENED", "PAUSED", "PROBLEM"},
		{"INACTIVE", "DISCOVERED", "SESSION_ERROR", "PAUSED", "NOT_ACTIVE"},
		{"ACTIVE", "DISCOVERED", "SESSION_ERROR", "RUNNING", "PROBLEM"},
		{"ACTIVE", "DISCOVERED", "LICENSE_EXPIRED", "RUNNING", "PROBLEM"},
		{"ACTIVE", "DISCOVERED", "CONNECTED", "RUNNING", "POINTS_RUNNING"},
		{"ACTIVE", "DISCOVERED", "NOT_OPENED", "PAUSED", "POINTS_PAUSED"},
	} {
		if got := displayStatus(c.integration, c.discovery, c.connection, c.processing); got != c.want {
			t.Errorf("%+v → %s", c, got)
		}
	}
}
