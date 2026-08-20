package service

import (
	"context"
	"fmt"

	"ashfall-corridor-control/internal/domain"
	"ashfall-corridor-control/internal/repository"
)

func (s *Service) CreateClearanceJobsBulk(ctx context.Context, meta RequestMeta, requests []domain.ClearanceJobRequest) ([]domain.BulkItemResult, error) {
	now := s.now()
	if len(requests) == 0 {
		return nil, fmt.Errorf("at least one task is required: %w", domain.ErrConflict)
	}
	if err := domain.ValidateBulkRequests(requests, now); err != nil {
		return nil, err
	}
	inputs := make([]repository.ClearanceJobInput, len(requests))
	for i, request := range requests {
		inputs[i] = repository.ClearanceJobInput{AshAdvisoryID: request.AshAdvisoryID, VolcanicStationID: request.VolcanicStationID, TaskCode: request.TaskCode, ExpiresAt: request.ExpiresAt}
	}
	var clearance_jobs []domain.ClearanceJob
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		for _, input := range inputs {
			placement, ok := tx.(interface {
				ValidateAshAdvisoryVolcanicStation(context.Context, string, string) error
			})
			if !ok {
				return fmt.Errorf("task placement repository unavailable")
			}
			if err := placement.ValidateAshAdvisoryVolcanicStation(ctx, input.AshAdvisoryID, input.VolcanicStationID); err != nil {
				return err
			}
			task, err := tx.CreateClearanceJob(ctx, input)
			if err != nil {
				return err
			}
			clearance_jobs = append(clearance_jobs, task)
		}
		return tx.WriteAudit(ctx, audit(meta, "task_flight_window", requests[0].AshAdvisoryID, "create_bulk", "success", nil))
	})
	if err != nil {
		return nil, err
	}
	result := make([]domain.BulkItemResult, len(clearance_jobs))
	for i, task := range clearance_jobs {
		result[i] = domain.BulkItemResult{Index: i, TaskCode: task.TaskCode, ClearanceJobID: task.ID}
	}
	return result, nil
}

func (s *Service) ValidateBulkForVolcanicStation(requests []domain.ClearanceJobRequest, volcanic_stationID string) error {
	if err := domain.ValidateBulkRequests(requests, s.now()); err != nil {
		return err
	}
	for _, request := range requests {
		if request.VolcanicStationID != volcanic_stationID {
			return fmt.Errorf("task volcanic_station differs from flight_window volcanic_station: %w", domain.ErrConflict)
		}
	}
	return nil
}
