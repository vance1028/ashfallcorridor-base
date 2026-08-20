package domain

import (
	"fmt"
	"time"
)

type ConstraintSet struct {
	MaxClearanceJobsPerFlightWindow int
	MinimumRemainingTTL             time.Duration
	RequireActivationChain          bool
}

func (c ConstraintSet) Validate() error {
	if c.MaxClearanceJobsPerFlightWindow < 1 {
		return fmt.Errorf("max clearance_jobs per flight_window must be positive: %w", ErrConflict)
	}
	if c.MinimumRemainingTTL < 0 {
		return fmt.Errorf("minimum ttl cannot be negative: %w", ErrConflict)
	}
	return nil
}

func (c ConstraintSet) AllowsClearanceJob(task ClearanceJob, now time.Time) bool {
	if task.Status != ClearanceJobAccepted {
		return false
	}
	return task.ExpiresAt.Sub(now) >= c.MinimumRemainingTTL
}

func SameAshAdvisory(clearance_jobs []ClearanceJob) bool {
	if len(clearance_jobs) < 2 {
		return true
	}
	ash_advisory := clearance_jobs[0].AshAdvisoryID
	for _, task := range clearance_jobs[1:] {
		if task.AshAdvisoryID != ash_advisory {
			return false
		}
	}
	return true
}
