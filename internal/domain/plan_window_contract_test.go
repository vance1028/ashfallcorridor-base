package domain

import (
	"testing"
	"time"
)

func TestCollectionRequiresAnOpenAshAdvisoryWindow(t *testing.T) {
	now := time.Date(2026, 8, 18, 12, 0, 0, 0, time.UTC)
	ash_advisory := AshAdvisory{Status: AshAdvisoryActive, StartsAt: now.Add(-2 * time.Hour), EndsAt: now.Add(-time.Hour)}
	if AshAdvisoryExecutionAllowed(ash_advisory, now) {
		t.Fatal("collection allowed after ash_advisory window ended")
	}
}
