package domain

import (
	"fmt"
	"strings"
	"time"
)

type AshIncidentStatus string

const (
	AshIncidentOpen       AshIncidentStatus = "open"
	AshIncidentInProgress AshIncidentStatus = "in_progress"
	AshIncidentClosed     AshIncidentStatus = "closed"
)

type AshIncident struct {
	ID             string
	ClearanceJobID string
	Kind           string
	Status         AshIncidentStatus
	Reason         string
	DueAt          time.Time
	ClosedAt       *time.Time
}

func (d AshIncident) Validate(now time.Time) error {
	if d.ClearanceJobID == "" || strings.TrimSpace(d.Kind) == "" || strings.TrimSpace(d.Reason) == "" {
		return fmt.Errorf("safety_alert fields are required: %w", ErrConflict)
	}
	switch d.Kind {
	case "reassess", "repeat_volcanic_station", "safety_adjustment", "close_record":
	default:
		return fmt.Errorf("safety_alert kind is invalid: %w", ErrConflict)
	}
	if d.DueAt.Before(now.Add(-24 * time.Hour)) {
		return fmt.Errorf("safety_alert due time is too old: %w", ErrConflict)
	}
	if d.Status == AshIncidentClosed && d.ClosedAt == nil {
		return fmt.Errorf("closed safety_alert needs closed_at: %w", ErrConflict)
	}
	return nil
}

func (d AshIncident) IsDue(now time.Time) bool {
	return d.Status != AshIncidentClosed && !d.DueAt.After(now)
}
