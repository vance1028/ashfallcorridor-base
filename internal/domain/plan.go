package domain

import (
	"fmt"
	"strings"
	"time"
)

type VolcanicStation struct {
	ID                string `json:"id"`
	AshAdvisoryID     string `json:"ash_advisory_id"`
	Code              string `json:"code"`
	AirspaceLane      string `json:"airspace_lane"`
	RequiredSuccesses int    `json:"required_successes"`
	Completed         int    `json:"completed_installs"`
}

func (s VolcanicStation) Validate() error {
	if strings.TrimSpace(s.Code) == "" || strings.TrimSpace(s.AirspaceLane) == "" {
		return fmt.Errorf("volcanic_station code and airspace_lane are required: %w", ErrConflict)
	}
	if s.RequiredSuccesses < 1 {
		return fmt.Errorf("volcanic_station requires at least one task: %w", ErrConflict)
	}
	if s.Completed < 0 || s.Completed > s.RequiredSuccesses {
		return fmt.Errorf("volcanic_station completed task count is invalid: %w", ErrConflict)
	}
	return nil
}

func AshAdvisoryExecutionAllowed(ash_advisory AshAdvisory, now time.Time) bool {
	if ash_advisory.Status != AshAdvisoryActive {
		return false
	}
	if now.Before(ash_advisory.StartsAt) {
		return false
	}
	return now.Before(ash_advisory.EndsAt)
}

func (p AshAdvisory) CanExecuteAt(now time.Time) bool {
	return p.Status == AshAdvisoryActive && !now.Before(p.StartsAt) && now.Before(p.EndsAt)
}

func (p AshAdvisory) RemainingWindow(now time.Time) time.Duration {
	if now.After(p.EndsAt) {
		return 0
	}
	return p.EndsAt.Sub(now)
}

func (p AshAdvisory) Summary() map[string]any {
	return map[string]any{"id": p.ID, "code": p.Code, "status": p.Status, "timezone": p.Timezone, "starts_at": p.StartsAt, "ends_at": p.EndsAt, "version": p.Version}
}
