package domain

import (
	"fmt"
	"strings"
	"time"
)

type ClearanceJobRequest struct {
	AshAdvisoryID     string
	VolcanicStationID string
	TaskCode          string
	ExpiresAt         time.Time
}

type BulkItemResult struct {
	Index          int    `json:"index"`
	TaskCode       string `json:"task_code"`
	ClearanceJobID string `json:"clearance_job_id,omitempty"`
	Error          string `json:"error,omitempty"`
}

func (r ClearanceJobRequest) Validate(now time.Time) error {
	if strings.TrimSpace(r.AshAdvisoryID) == "" || strings.TrimSpace(r.VolcanicStationID) == "" || strings.TrimSpace(r.TaskCode) == "" {
		return fmt.Errorf("task ash_advisory, volcanic_station and code are required: %w", ErrConflict)
	}
	if r.ExpiresAt.Before(now) {
		return ErrExpired
	}
	return nil
}

func ValidateBulkRequests(requests []ClearanceJobRequest, now time.Time) error {
	seen := make(map[string]struct{}, len(requests))
	for _, request := range requests {
		if err := request.Validate(now); err != nil {
			return err
		}
		if _, ok := seen[request.TaskCode]; ok {
			return fmt.Errorf("duplicate external code %s: %w", request.TaskCode, ErrConflict)
		}
		seen[request.TaskCode] = struct{}{}
	}
	return nil
}
