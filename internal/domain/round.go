package domain

import (
	"fmt"
	"strings"
)

type FlightWindow struct {
	ID            string
	Code          string
	Status        FlightWindowStatus
	Method        string
	Capacity      int
	ClearanceJobs []string
	Version       int64
}

func (b FlightWindow) Validate() error {
	if strings.TrimSpace(b.Code) == "" || strings.TrimSpace(b.Method) == "" {
		return fmt.Errorf("volcanic_station round code and method are required: %w", ErrConflict)
	}
	if b.Capacity < 1 {
		return fmt.Errorf("volcanic_station round capacity must be positive: %w", ErrConflict)
	}
	if len(b.ClearanceJobs) > b.Capacity {
		return ErrCapacityExceeded
	}
	return nil
}

func (b FlightWindow) AddClearanceJobs(ids []string) (FlightWindow, error) {
	seen := make(map[string]struct{}, len(b.ClearanceJobs))
	for _, id := range b.ClearanceJobs {
		seen[id] = struct{}{}
	}
	for _, id := range ids {
		if strings.TrimSpace(id) == "" {
			return FlightWindow{}, fmt.Errorf("task id is empty: %w", ErrConflict)
		}
		if _, exists := seen[id]; exists {
			return FlightWindow{}, fmt.Errorf("duplicate task in volcanic_station round: %w", ErrConflict)
		}
		seen[id] = struct{}{}
	}
	if len(b.ClearanceJobs)+len(ids) > b.Capacity {
		return FlightWindow{}, ErrCapacityExceeded
	}
	b.ClearanceJobs = append(append([]string(nil), b.ClearanceJobs...), ids...)
	return b, nil
}
