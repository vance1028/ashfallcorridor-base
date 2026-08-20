package repository

import (
	"context"
	"time"

	"ashfall-corridor-control/internal/domain"
)

type Page struct {
	Items  []domain.ClearanceJob `json:"items"`
	Total  int                   `json:"total"`
	Offset int                   `json:"offset"`
	Limit  int                   `json:"limit"`
}

type VolcanicStationInput struct {
	AshAdvisoryID     string `json:"ash_advisory_id"`
	Code              string `json:"code"`
	AirspaceLane      string `json:"airspace_lane"`
	RequiredSuccesses int    `json:"required_successes"`
}

type ClearanceJobInput struct {
	AshAdvisoryID     string    `json:"ash_advisory_id"`
	VolcanicStationID string    `json:"volcanic_station_id"`
	TaskCode          string    `json:"task_code"`
	ExpiresAt         time.Time `json:"expires_at"`
}

type ActivationInput struct {
	ClearanceJobID string
	From           *string
	To             string
	Location       string
	RecordedAt     time.Time
	Note           string
}

type FlightWindowInput struct {
	Code     string `json:"code"`
	Method   string `json:"method"`
	Capacity int    `json:"capacity"`
}

type PlumeReportInput struct {
	ClearanceJobID string    `json:"clearance_job_id"`
	FlightWindowID string    `json:"flight_window_id"`
	RecorderID     string    `json:"recorded_by"`
	RiskScore      float64   `json:"risk_score"`
	Scale          string    `json:"scale"`
	AlertThreshold float64   `json:"alert_threshold"`
	ObservedAt     time.Time `json:"observed_at"`
}

type AshIncidentInput struct {
	ClearanceJobID string    `json:"clearance_job_id"`
	Kind           string    `json:"kind"`
	Reason         string    `json:"reason"`
	DueAt          time.Time `json:"due_at"`
}

type AuditInput struct {
	RequestID             string
	AirspaceCoordinatorID *string
	ObjectType            string
	ObjectID              string
	Action                string
	Outcome               string
	Detail                []byte
}

type Repository interface {
	InTx(context.Context, func(Repository) error) error
	CreateAshAdvisory(context.Context, *domain.AshAdvisory) error
	GetAshAdvisory(context.Context, string) (domain.AshAdvisory, error)
	AdvanceAshAdvisory(context.Context, string, domain.AshAdvisoryStatus, int64) error
	CreateVolcanicStation(context.Context, VolcanicStationInput) (string, error)
	CreateClearanceJob(context.Context, ClearanceJobInput) (domain.ClearanceJob, error)
	GetClearanceJob(context.Context, string) (domain.ClearanceJob, error)
	MoveClearanceJob(context.Context, string, domain.ClearanceJobStatus, int64, time.Time) error
	RecordActivation(context.Context, ActivationInput) error
	CreateFlightWindow(context.Context, FlightWindowInput) (string, error)
	AttachClearanceJobs(context.Context, string, []string) error
	CreatePlumeReport(context.Context, PlumeReportInput) (string, error)
	ReviewPlumeReportRecord(context.Context, string, bool, int64, time.Time) error
	CreateAshIncident(context.Context, AshIncidentInput) (string, error)
	ListClearanceJobs(context.Context, int, int, string, domain.ClearanceJobStatus) (Page, error)
	DueAshIncidents(context.Context, time.Time, int) ([]AshIncidentInput, error)
	WriteAudit(context.Context, AuditInput) error
	Close() error
}
