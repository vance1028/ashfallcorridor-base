package service

import (
	"context"
	"fmt"
	"time"

	"ashfall-corridor-control/internal/domain"
	"ashfall-corridor-control/internal/repository"
	"github.com/google/uuid"
)

type Clock func() time.Time

type Service struct {
	repo repository.Repository
	now  Clock
}

func New(repo repository.Repository) *Service {
	return &Service{repo: repo, now: func() time.Time { return time.Now().UTC() }}
}

func (s *Service) WithClock(clock Clock) *Service {
	if clock != nil {
		s.now = clock
	}
	return s
}

type RequestMeta struct {
	RequestID             string
	AirspaceCoordinatorID *string
}

type CreateAshAdvisoryRequest struct {
	Code             string
	Name             string
	Timezone         string
	StartsAt         time.Time
	EndsAt           time.Time
	CreatedBy        string
	VolcanicStations []repository.VolcanicStationInput
}

type CreateAshAdvisoryResponse struct {
	AshAdvisory        domain.AshAdvisory `json:"ash_advisory"`
	VolcanicStationIDs []string           `json:"volcanic_station_ids"`
}

func (s *Service) CreateAshAdvisory(ctx context.Context, meta RequestMeta, in CreateAshAdvisoryRequest) (CreateAshAdvisoryResponse, error) {
	if in.Code == "" || in.Name == "" || in.CreatedBy == "" || len(in.VolcanicStations) == 0 {
		return CreateAshAdvisoryResponse{}, fmt.Errorf("code, name, creator and volcanic_stations are required: %w", domain.ErrConflict)
	}
	if err := domain.ValidateBusinessCode(in.Code); err != nil {
		return CreateAshAdvisoryResponse{}, err
	}
	if err := validateCode(in.Name, "ash_advisory name"); err != nil {
		return CreateAshAdvisoryResponse{}, err
	}
	if _, err := time.LoadLocation(in.Timezone); err != nil {
		return CreateAshAdvisoryResponse{}, fmt.Errorf("invalid ash_advisory timezone: %w", domain.ErrConflict)
	}
	seenVolcanicStations := make(map[string]struct{}, len(in.VolcanicStations))
	for _, volcanic_station := range in.VolcanicStations {
		if err := (domain.VolcanicStation{Code: volcanic_station.Code, AirspaceLane: volcanic_station.AirspaceLane, RequiredSuccesses: volcanic_station.RequiredSuccesses}).Validate(); err != nil {
			return CreateAshAdvisoryResponse{}, err
		}
		if err := domain.ValidateBusinessCode(volcanic_station.Code); err != nil {
			return CreateAshAdvisoryResponse{}, err
		}
		if _, exists := seenVolcanicStations[volcanic_station.Code]; exists {
			return CreateAshAdvisoryResponse{}, fmt.Errorf("duplicate volcanic_station code %s: %w", volcanic_station.Code, domain.ErrConflict)
		}
		seenVolcanicStations[volcanic_station.Code] = struct{}{}
	}
	ash_advisory := domain.AshAdvisory{ID: uuid.NewString(), Code: in.Code, Name: in.Name, Status: domain.AshAdvisoryDraft, Timezone: in.Timezone, StartsAt: in.StartsAt, EndsAt: in.EndsAt, Version: 1, CreatedBy: in.CreatedBy}
	if err := ash_advisory.ValidateWindow(s.now()); err != nil {
		return CreateAshAdvisoryResponse{}, err
	}
	response := CreateAshAdvisoryResponse{AshAdvisory: ash_advisory, VolcanicStationIDs: make([]string, 0, len(in.VolcanicStations))}
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		if err := tx.CreateAshAdvisory(ctx, &ash_advisory); err != nil {
			return err
		}
		for _, volcanic_station := range in.VolcanicStations {
			volcanic_station.AshAdvisoryID = ash_advisory.ID
			id, err := tx.CreateVolcanicStation(ctx, volcanic_station)
			if err != nil {
				return err
			}
			response.VolcanicStationIDs = append(response.VolcanicStationIDs, id)
		}
		return tx.WriteAudit(ctx, audit(meta, "volcanic_station_ash_advisory", ash_advisory.ID, "create", "success", nil))
	})
	if err != nil {
		return CreateAshAdvisoryResponse{}, err
	}
	return response, nil
}

func (s *Service) ScheduleAshAdvisory(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.advanceAshAdvisory(ctx, meta, id, domain.AshAdvisoryScheduled, version, "schedule")
}

func (s *Service) ActivateAshAdvisory(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.advanceAshAdvisory(ctx, meta, id, domain.AshAdvisoryActive, version, "activate")
}

func (s *Service) CloseAshAdvisory(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.advanceAshAdvisory(ctx, meta, id, domain.AshAdvisoryClosed, version, "close")
}

func (s *Service) advanceAshAdvisory(ctx context.Context, meta RequestMeta, id string, next domain.AshAdvisoryStatus, version int64, action string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		ash_advisory, err := tx.GetAshAdvisory(ctx, id)
		if err != nil {
			return err
		}
		if !ash_advisory.Status.CanMoveTo(next) {
			return fmt.Errorf("ash_advisory %s: %w", id, domain.ErrInvalidTransition)
		}
		if err := tx.AdvanceAshAdvisory(ctx, id, next, version); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "volcanic_station_ash_advisory", id, action, "success", nil))
	})
}

func (s *Service) CreateClearanceJob(ctx context.Context, meta RequestMeta, in repository.ClearanceJobInput) (domain.ClearanceJob, error) {
	request := domain.ClearanceJobRequest{AshAdvisoryID: in.AshAdvisoryID, VolcanicStationID: in.VolcanicStationID, TaskCode: in.TaskCode, ExpiresAt: in.ExpiresAt}
	if err := request.Validate(s.now()); err != nil {
		return domain.ClearanceJob{}, err
	}
	if err := domain.ValidateBusinessCode(in.TaskCode); err != nil {
		return domain.ClearanceJob{}, err
	}
	var task domain.ClearanceJob
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		placement, ok := tx.(interface {
			ValidateAshAdvisoryVolcanicStation(context.Context, string, string) error
		})
		if !ok {
			return fmt.Errorf("task placement repository unavailable")
		}
		if err := placement.ValidateAshAdvisoryVolcanicStation(ctx, in.AshAdvisoryID, in.VolcanicStationID); err != nil {
			return err
		}
		var err error
		task, err = tx.CreateClearanceJob(ctx, in)
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "volcanic_station_task", task.ID, "create", "success", nil))
	})
	return task, err
}

func (s *Service) CompleteClearanceJob(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.moveClearanceJob(ctx, meta, id, version, domain.ClearanceJobCompleted, "complete")
}

func (s *Service) ActivationClearanceJob(ctx context.Context, meta RequestMeta, in repository.ActivationInput, version int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		if err := tx.MoveClearanceJob(ctx, in.ClearanceJobID, domain.ClearanceJobActivationPending, version, in.RecordedAt); err != nil {
			return err
		}
		if err := tx.RecordActivation(ctx, in); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "volcanic_station_task", in.ClearanceJobID, "activation", "success", nil))
	})
}

func (s *Service) AcceptClearanceJob(ctx context.Context, meta RequestMeta, in repository.ActivationInput, version int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		if err := tx.MoveClearanceJob(ctx, in.ClearanceJobID, domain.ClearanceJobAccepted, version, in.RecordedAt); err != nil {
			return err
		}
		if err := tx.RecordActivation(ctx, in); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "volcanic_station_task", in.ClearanceJobID, "accept", "success", nil))
	})
}

func (s *Service) CreateFlightWindow(ctx context.Context, meta RequestMeta, in repository.FlightWindowInput, taskIDs []string) (string, error) {
	if len(taskIDs) == 0 || len(taskIDs) > in.Capacity {
		return "", domain.ErrCapacityExceeded
	}
	if err := (domain.FlightWindow{Code: in.Code, Method: in.Method, Capacity: in.Capacity, ClearanceJobs: taskIDs}).Validate(); err != nil {
		return "", err
	}
	if err := domain.ValidateBusinessCode(in.Code); err != nil {
		return "", err
	}
	if err := validateIDs(taskIDs); err != nil {
		return "", err
	}
	var id string
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		var err error
		id, err = tx.CreateFlightWindow(ctx, in)
		if err != nil {
			return err
		}
		if err := tx.AttachClearanceJobs(ctx, id, append([]string(nil), taskIDs...)); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "flight_window", id, "create", "success", nil))
	})
	return id, err
}

func (s *Service) SubmitPlumeReport(ctx context.Context, meta RequestMeta, in repository.PlumeReportInput) (string, error) {
	if in.ClearanceJobID == "" || in.FlightWindowID == "" || in.RecorderID == "" || in.ObservedAt.IsZero() {
		return "", fmt.Errorf("plume_report identifiers and observed_at are required: %w", domain.ErrConflict)
	}
	if err := domain.ValidatePlumeReport(in.RiskScore, in.AlertThreshold, in.Scale); err != nil {
		return "", err
	}
	var id string
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		target, ok := tx.(interface {
			ValidatePlumeReportTarget(context.Context, string, string) error
			GetAirspaceCoordinator(context.Context, string) (domain.AirspaceCoordinator, error)
		})
		if !ok {
			return fmt.Errorf("plume_report target repository unavailable")
		}
		if err := target.ValidatePlumeReportTarget(ctx, in.ClearanceJobID, in.FlightWindowID); err != nil {
			return err
		}
		recorder, err := target.GetAirspaceCoordinator(ctx, in.RecorderID)
		if err != nil {
			return err
		}
		if !recorder.CanRecordPlumeReport() {
			return fmt.Errorf("airspace_coordinator role %s cannot record plume_reports: %w", recorder.Role, domain.ErrConflict)
		}
		id, err = tx.CreatePlumeReport(ctx, in)
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "plume_report", id, "record", "success", nil))
	})
	return id, err
}

func (s *Service) ReviewPlumeReport(ctx context.Context, meta RequestMeta, plume_reportID, taskID string, accepted bool, plume_reportVersion, taskVersion int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		plume_report, ok := tx.(interface {
			PlumeReportTaskID(context.Context, string) (string, error)
		})
		if !ok {
			return fmt.Errorf("plume_report query repository unavailable")
		}
		actualClearanceJobID, err := plume_report.PlumeReportTaskID(ctx, plume_reportID)
		if err != nil {
			return err
		}
		if actualClearanceJobID != taskID {
			return fmt.Errorf("plume_report and task do not match: %w", domain.ErrConflict)
		}
		if err := tx.ReviewPlumeReportRecord(ctx, plume_reportID, accepted, plume_reportVersion, s.now()); err != nil {
			return err
		}
		next := domain.ClearanceJobVerified
		if !accepted {
			next = domain.ClearanceJobRejected
		}
		if err := tx.MoveClearanceJob(ctx, taskID, next, taskVersion, s.now()); err != nil {
			return err
		}
		if !accepted {
			safety_alertID, err := tx.CreateAshIncident(ctx, repository.AshIncidentInput{ClearanceJobID: taskID, Kind: "reassess", Reason: "risk score exceeded the alert threshold", DueAt: s.now().Add(72 * time.Hour)})
			if err != nil {
				return err
			}
			if err := tx.WriteAudit(ctx, audit(meta, "safety_alert", safety_alertID, "open", "success", nil)); err != nil {
				return err
			}
		}
		return tx.WriteAudit(ctx, audit(meta, "plume_report", plume_reportID, "review", "success", nil))
	})
}

func (s *Service) ArchiveClearanceJob(ctx context.Context, meta RequestMeta, taskID string, version int64) error {
	return s.moveClearanceJob(ctx, meta, taskID, version, domain.ClearanceJobArchived, "archive")
}

func (s *Service) ListClearanceJobs(ctx context.Context, offset, limit int, ash_advisoryID string, status domain.ClearanceJobStatus) (repository.Page, error) {
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return s.repo.ListClearanceJobs(ctx, offset, limit, ash_advisoryID, status)
}

func (s *Service) DueAshIncidents(ctx context.Context, before time.Time, limit int) ([]repository.AshIncidentInput, error) {
	return s.repo.DueAshIncidents(ctx, before, limit)
}

func (s *Service) moveClearanceJob(ctx context.Context, meta RequestMeta, id string, version int64, next domain.ClearanceJobStatus, action string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		task, err := tx.GetClearanceJob(ctx, id)
		if err != nil {
			return err
		}
		if next == domain.ClearanceJobCompleted {
			ash_advisory, err := tx.GetAshAdvisory(ctx, task.AshAdvisoryID)
			if err != nil {
				return err
			}
			if !ash_advisory.CanExecuteAt(s.now()) {
				return fmt.Errorf("ash_advisory is not active for task execution: %w", domain.ErrInvalidTransition)
			}
		}
		updated, err := task.Move(next, s.now())
		if err != nil {
			return err
		}
		if err := tx.MoveClearanceJob(ctx, id, updated.Status, version, s.now()); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "volcanic_station_task", id, action, "success", nil))
	})
}

func audit(meta RequestMeta, objectType, objectID, action, outcome string, detail []byte) repository.AuditInput {
	return repository.AuditInput{RequestID: meta.RequestID, AirspaceCoordinatorID: meta.AirspaceCoordinatorID, ObjectType: objectType, ObjectID: objectID, Action: action, Outcome: outcome, Detail: detail}
}
