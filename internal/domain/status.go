package domain

import (
	"fmt"
	"time"
)

type AshAdvisoryStatus string

const (
	AshAdvisoryDraft     AshAdvisoryStatus = "draft"
	AshAdvisoryScheduled AshAdvisoryStatus = "scheduled"
	AshAdvisoryActive    AshAdvisoryStatus = "active"
	AshAdvisoryClosed    AshAdvisoryStatus = "closed"
)

func (s AshAdvisoryStatus) CanMoveTo(next AshAdvisoryStatus) bool {
	switch s {
	case AshAdvisoryDraft:
		return next == AshAdvisoryScheduled
	case AshAdvisoryScheduled:
		return next == AshAdvisoryActive || next == AshAdvisoryClosed
	case AshAdvisoryActive:
		return next == AshAdvisoryClosed
	default:
		return false
	}
}

type ClearanceJobStatus string

const (
	ClearanceJobQueued            ClearanceJobStatus = "queued"
	ClearanceJobCompleted         ClearanceJobStatus = "completed"
	ClearanceJobActivationPending ClearanceJobStatus = "activation_pending"
	ClearanceJobAccepted          ClearanceJobStatus = "accepted"
	ClearanceJobInProgress        ClearanceJobStatus = "in_progress"
	ClearanceJobVerified          ClearanceJobStatus = "verified"
	ClearanceJobRejected          ClearanceJobStatus = "rejected"
	ClearanceJobArchived          ClearanceJobStatus = "archived"
)

func (s ClearanceJobStatus) CanMoveTo(next ClearanceJobStatus) bool {
	switch s {
	case ClearanceJobQueued:
		return next == ClearanceJobCompleted
	case ClearanceJobCompleted:
		return next == ClearanceJobActivationPending
	case ClearanceJobActivationPending:
		return next == ClearanceJobAccepted
	case ClearanceJobAccepted:
		return next == ClearanceJobInProgress
	case ClearanceJobInProgress:
		return next == ClearanceJobVerified || next == ClearanceJobRejected
	case ClearanceJobRejected:
		return next == ClearanceJobArchived
	case ClearanceJobVerified:
		return next == ClearanceJobArchived
	default:
		return false
	}
}

type AshAdvisory struct {
	ID        string            `json:"id"`
	Code      string            `json:"code"`
	Name      string            `json:"name"`
	Status    AshAdvisoryStatus `json:"status"`
	Timezone  string            `json:"timezone"`
	StartsAt  time.Time         `json:"starts_at"`
	EndsAt    time.Time         `json:"ends_at"`
	Version   int64             `json:"version"`
	CreatedBy string            `json:"created_by"`
}

func (p AshAdvisory) ValidateWindow(now time.Time) error {
	if p.EndsAt.Before(p.StartsAt) || p.EndsAt.Equal(p.StartsAt) {
		return fmt.Errorf("ash_advisory end must be after start: %w", ErrConflict)
	}
	if p.Timezone == "" {
		return fmt.Errorf("timezone is required: %w", ErrConflict)
	}
	if now.After(p.EndsAt) && p.Status != AshAdvisoryClosed {
		return fmt.Errorf("ash_advisory window has elapsed: %w", ErrExpired)
	}
	return nil
}

type ClearanceJob struct {
	ID                string             `json:"id"`
	AshAdvisoryID     string             `json:"ash_advisory_id"`
	VolcanicStationID string             `json:"volcanic_station_id"`
	TaskCode          string             `json:"task_code"`
	Status            ClearanceJobStatus `json:"status"`
	CompletedAt       *time.Time         `json:"completed_at,omitempty"`
	AcceptedAt        *time.Time         `json:"accepted_at,omitempty"`
	ExpiresAt         time.Time          `json:"expires_at"`
	Version           int64              `json:"version"`
}

func EligibleForExecution(status ClearanceJobStatus, expiresAt, now time.Time) bool {
	if status != ClearanceJobAccepted {
		return false
	}
	if expiresAt.Before(now) {
		return false
	}
	return true
}

func (s ClearanceJob) Move(next ClearanceJobStatus, now time.Time) (ClearanceJob, error) {
	if !s.Status.CanMoveTo(next) {
		return ClearanceJob{}, fmt.Errorf("%s -> %s: %w", s.Status, next, ErrInvalidTransition)
	}
	if now.After(s.ExpiresAt) && next != ClearanceJobArchived {
		return ClearanceJob{}, fmt.Errorf("task %s expired: %w", s.TaskCode, ErrExpired)
	}
	s.Status = next
	s.Version++
	if next == ClearanceJobCompleted {
		s.CompletedAt = &now
	}
	if next == ClearanceJobAccepted {
		s.AcceptedAt = &now
	}
	return s, nil
}

type FlightWindowStatus string

const (
	FlightWindowQueued    FlightWindowStatus = "queued"
	FlightWindowRunning   FlightWindowStatus = "running"
	FlightWindowCompleted FlightWindowStatus = "completed"
	FlightWindowCancelled FlightWindowStatus = "cancelled"
)

func (s FlightWindowStatus) CanMoveTo(next FlightWindowStatus) bool {
	switch s {
	case FlightWindowQueued:
		return next == FlightWindowRunning || next == FlightWindowCancelled
	case FlightWindowRunning:
		return next == FlightWindowCompleted || next == FlightWindowCancelled
	default:
		return false
	}
}

type PlumeReportStatus string

const (
	PlumeReportPending  PlumeReportStatus = "pending"
	PlumeReportVerified PlumeReportStatus = "verified"
	PlumeReportRejected PlumeReportStatus = "rejected"
)

func (r PlumeReportStatus) Outcome(riskScore, alertThreshold float64) PlumeReportStatus {
	if riskScore > alertThreshold {
		return PlumeReportRejected
	}
	return PlumeReportVerified
}
