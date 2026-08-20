package domain

import (
	"testing"
	"time"
)

func TestInProgressEligibilityRequiresCurrentAcceptedClearanceJob(t *testing.T) {
	now := time.Date(2026, 8, 18, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name      string
		status    ClearanceJobStatus
		expiresAt time.Time
	}{
		{name: "not accepted", status: ClearanceJobQueued, expiresAt: now.Add(time.Hour)},
		{name: "expired", status: ClearanceJobAccepted, expiresAt: now.Add(-time.Minute)},
	}
	for _, test := range tests {
		if EligibleForExecution(test.status, test.expiresAt, now) {
			t.Fatalf("%s task is eligible", test.name)
		}
	}
}
